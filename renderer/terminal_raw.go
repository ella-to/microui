package renderer

import (
	"bytes"
	"io"
	"time"

	"ella.to/microui"
)

// This file implements raw keyboard passthrough: while a UI hosts something
// that wants the terminal's own byte stream (an embedded shell, an editor),
// keyboard input skips microui and goes to a sink unchanged, while mouse
// reports keep driving the UI so the user can still click and scroll.

// Kitty keyboard protocol stack entries for raw mode. The renderer pushes
// "disambiguate" on entry; raw mode pushes the legacy encoding on top, which
// is what programs reading a terminal expect, and pops it again afterwards.
const (
	seqRawOn  = "\x1b[>0u"
	seqRawOff = "\x1b[<u"
)

var mouseIntro = []byte("\x1b[<")

// SetRawInput routes keyboard input to fn as raw terminal bytes, bypassing
// microui, until it is called again with nil. Control keys are passed through
// too: Ctrl-C, Ctrl-Z and Ctrl-L reach fn instead of quitting, suspending or
// redrawing. Bracketed pastes arrive with their "\x1b[200~"/"\x1b[201~"
// markers. Mouse reports are still decoded and fed to the context, so the UI
// stays clickable and can call SetRawInput(nil) to take the keyboard back.
//
// While raw input is on, the terminal is asked to use the legacy key
// encoding (the kitty keyboard protocol is suspended), so the bytes are what
// a program running directly in the terminal would read.
//
// fn runs on the goroutine calling Poll (Run's frame loop) and must not keep
// the slice. Call SetRawInput from that same goroutine, e.g. inside the UI
// builder.
func (t *Terminal) SetRawInput(fn func([]byte)) {
	was := t.raw != nil
	t.raw = fn
	if !t.interactive || was == (fn != nil) {
		return
	}
	if fn != nil {
		io.WriteString(t.out, seqRawOn)
	} else {
		io.WriteString(t.out, seqRawOff)
	}
}

// RawInput reports whether keyboard input is being routed raw (see
// SetRawInput).
func (t *Terminal) RawInput() bool { return t.raw != nil }

// parseRaw is parse for raw mode: it hands everything but SGR mouse reports to
// sink as raw bytes and feeds the mouse reports to ctx, one frame's batch at a
// time. A trailing sequence that may still become a mouse report waits for
// more bytes, up to escTimeout.
func (p *inputParser) parseRaw(ctx *microui.Context, buf []byte, now time.Time, sink func([]byte)) parseResult {
	var res parseResult
	var b batch
	start, i := 0, 0
	flush := func(end int) {
		if end > start {
			sink(buf[start:end])
		}
		start = end
	}
	for i < len(buf) {
		if buf[i] != 0x1b {
			i++
			continue
		}
		rest := buf[i:]
		if len(rest) < len(mouseIntro) || !bytes.HasPrefix(rest, mouseIntro) {
			if !bytes.HasPrefix(mouseIntro, rest) {
				i++ // some other escape sequence: pass it through
				continue
			}
			// "\x1b" or "\x1b[" at the very end: maybe a mouse report's start
			if p.waitRaw(now) {
				flush(i)
				res.n, res.escWait = i, true
				return res
			}
			i = len(buf)
			break
		}
		k := len(mouseIntro)
		for k < len(rest) && rest[k] != 'M' && rest[k] != 'm' && k < 32 {
			k++
		}
		if k >= len(rest) {
			if p.waitRaw(now) {
				flush(i)
				res.n, res.escWait = i, true
				return res
			}
			i = len(buf)
			break
		}
		if rest[k] != 'M' && rest[k] != 'm' {
			i++ // runaway: not a mouse report after all
			continue
		}
		tok := mouse(rest[len(mouseIntro):k], rest[k] == 'M')
		if b.conflicts(tok.kind) {
			flush(i)
			res.n, res.split = i, true
			return res
		}
		flush(i)
		b.add(tok.kind)
		res.heldMods |= apply(ctx, tok)
		i += k + 1
		start = i
	}
	p.escSince = time.Time{}
	flush(len(buf))
	res.n = len(buf)
	return res
}

// waitRaw reports whether an incomplete trailing sequence should keep waiting
// for bytes, starting its timeout on first call.
func (p *inputParser) waitRaw(now time.Time) bool {
	if p.escSince.IsZero() {
		p.escSince = now
	}
	if now.Sub(p.escSince) < escTimeout {
		return true
	}
	p.escSince = time.Time{}
	return false
}
