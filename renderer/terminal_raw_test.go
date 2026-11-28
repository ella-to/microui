package renderer

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"ella.to/microui"
)

func newRawCtx() *microui.Context {
	ctx := microui.New()
	ctx.TextWidth = func(microui.Font, string) int { return 0 }
	ctx.TextHeight = func(microui.Font) int { return 1 }
	return ctx
}

func TestParseRawPassesKeyboardThrough(t *testing.T) {
	var p inputParser
	var got []byte
	in := "ls\r\x03\x1a\x0c\x1b[A\x1b[200~a\nb\x1b[201~\x1bx"
	res := p.parseRaw(newRawCtx(), []byte(in), time.Now(), func(b []byte) { got = append(got, b...) })
	if res.quit || res.suspend || res.redraw {
		t.Fatalf("control keys acted on instead of passed through: %+v", res)
	}
	if res.n != len(in) || string(got) != in {
		t.Fatalf("n=%d got %q, want all of %q", res.n, got, in)
	}
}

func TestParseRawRoutesMouseToUI(t *testing.T) {
	var p inputParser
	ctx := newRawCtx()
	var got []byte
	in := "a\x1b[<0;5;3Mb"
	res := p.parseRaw(ctx, []byte(in), time.Now(), func(b []byte) { got = append(got, b...) })
	if string(got) != "ab" || res.n != len(in) {
		t.Fatalf("got %q n=%d", got, res.n)
	}
	ctx.Begin()
	if ctx.MousePressed() != microui.MouseLeft || ctx.MousePos() != (microui.Vec2{X: 4, Y: 2}) {
		t.Fatalf("mouse not fed to the UI: %v at %v", ctx.MousePressed(), ctx.MousePos())
	}
	ctx.End()
}

func TestParseRawSplitsConflictingClicks(t *testing.T) {
	var p inputParser
	var got []byte
	in := "\x1b[<0;1;1Mx\x1b[<0;1;1my"
	sink := func(b []byte) { got = append(got, b...) }
	res := p.parseRaw(newRawCtx(), []byte(in), time.Now(), sink)
	if !res.split || string(got) != "x" {
		t.Fatalf("first frame: %+v got %q", res, got)
	}
	res2 := p.parseRaw(newRawCtx(), []byte(in[res.n:]), time.Now(), sink)
	if res2.split || string(got) != "xy" || res.n+res2.n != len(in) {
		t.Fatalf("second frame: %+v got %q", res2, got)
	}
}

func TestParseRawWaitsForSplitMouseReport(t *testing.T) {
	var p inputParser
	ctx := newRawCtx()
	var got []byte
	sink := func(b []byte) { got = append(got, b...) }
	now := time.Now()
	res := p.parseRaw(ctx, []byte("q\x1b[<0;5"), now, sink)
	if !res.escWait || res.n != 1 || string(got) != "q" {
		t.Fatalf("partial report: %+v got %q", res, got)
	}
	res = p.parseRaw(ctx, []byte("\x1b[<0;5;3M"), now, sink)
	if res.n != 9 || string(got) != "q" {
		t.Fatalf("completed report leaked to the sink: %+v got %q", res, got)
	}
}

func TestParseRawLoneEscapeTimesOut(t *testing.T) {
	var p inputParser
	var got []byte
	sink := func(b []byte) { got = append(got, b...) }
	now := time.Now()
	if res := p.parseRaw(newRawCtx(), []byte("\x1b"), now, sink); !res.escWait || len(got) != 0 {
		t.Fatalf("lone ESC sent before the timeout: %+v got %q", res, got)
	}
	res := p.parseRaw(newRawCtx(), []byte("\x1b"), now.Add(escTimeout), sink)
	if res.escWait || res.n != 1 || string(got) != "\x1b" {
		t.Fatalf("lone ESC after the timeout: %+v got %q", res, got)
	}
}

func TestSetRawInputTogglesKeyboardProtocol(t *testing.T) {
	var out bytes.Buffer
	term := NewHeadless(10, 2)
	term.interactive, term.out = true, &out
	term.SetRawInput(func([]byte) {})
	term.SetRawInput(func([]byte) {}) // already on: no second push
	if out.String() != seqRawOn || !term.RawInput() {
		t.Fatalf("on: wrote %q", out.String())
	}
	out.Reset()
	term.leaveModes()
	if !strings.HasPrefix(out.String(), seqRawOff) {
		t.Fatalf("leaving the terminal in raw mode must pop its entry: %q", out.String())
	}
	out.Reset()
	term.SetRawInput(nil)
	if out.String() != seqRawOff || term.RawInput() {
		t.Fatalf("off: wrote %q", out.String())
	}
}
