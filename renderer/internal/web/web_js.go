package web

import (
	_ "embed"
	"errors"
	"sync"
	"syscall/js"

	"ella.to/microui/renderer/internal/host"
)

// back is host.js's BACK.
const back = 12

//go:embed host.js
var hostJS string

type webHost struct {
	js js.Value // the object host.js's start returned
	// Its functions called every frame, got once: calling a function is
	// quicker than calling a method by name. They do not use this.
	textWidth, apply js.Value
	buf              js.Value // Uint8Array that batches are copied through
	bufLen           int
	handler          host.Handler
	onFrame          js.Func
	onEvent          js.Func

	mu      sync.Mutex
	pending bool // a frame is requested
	stop    chan struct{}
	stopped sync.Once
}

// New creates the host, loading host.js if the page has not.
func New() (host.Host, error) {
	g := js.Global()
	doc := g.Get("document")
	if !doc.Truthy() {
		return nil, errors.New("renderer: no document (not running in a web page)")
	}
	if !g.Get("microuiHost").Truthy() {
		s := doc.Call("createElement", "script")
		s.Set("textContent", hostJS)
		doc.Get("head").Call("appendChild", s)
		s.Call("remove")
	}
	start := g.Get("microuiHost")
	if !start.Truthy() {
		return nil, errors.New("renderer: the page's Content-Security-Policy blocked host.js; load it with a <script> tag")
	}
	h := start.Invoke()
	return &webHost{js: h, textWidth: h.Get("textWidth"), apply: h.Get("apply"), stop: make(chan struct{})}, nil
}

func (w *webHost) DefineFont(id int32, f host.Font) float64 {
	return w.js.Call("defineFont", id, f.Size, f.Weight, f.Italic, f.Family).Float()
}

func (w *webHost) RegisterFont(family string, data []byte) {
	b := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(b, data)
	w.js.Call("registerFont", family, b)
}

func (w *webHost) TextWidth(font int32, s string) float64 {
	return w.textWidth.Invoke(font, s).Float()
}

func (w *webHost) Apply(ops []byte) {
	if len(ops) > w.bufLen {
		w.bufLen = max(len(ops)*2, 4096)
		w.buf = js.Global().Get("Uint8Array").New(w.bufLen)
	}
	js.CopyBytesToJS(w.buf, ops)
	w.apply.Invoke(w.buf, len(ops))
}

func (w *webHost) DefineImage(id int32, data []byte) {
	b := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(b, data)
	w.js.Call("defineImage", id, b)
}

func (w *webHost) DefineIcon(id int32, path string, solid bool) {
	w.js.Call("defineIcon", id, path, solid)
}

func (w *webHost) SetURL(path string, delta int) { w.js.Call("setURL", path, delta) }

func (w *webHost) SetClipboard(text string) { w.js.Call("setClipboard", text) }

func (w *webHost) RequestFrame() {
	w.mu.Lock()
	ask := !w.pending && w.handler != nil
	if ask {
		w.pending = true
	}
	w.mu.Unlock()
	if ask {
		js.Global().Call("requestAnimationFrame", w.onFrame)
	}
}

func (w *webHost) Run(h host.Handler) error {
	w.handler = h
	w.onFrame = js.FuncOf(func(js.Value, []js.Value) any {
		w.mu.Lock()
		w.pending = false
		w.mu.Unlock()
		h.Frame()
		return nil
	})
	w.onEvent = js.FuncOf(func(_ js.Value, a []js.Value) any {
		if a[0].Int() == back {
			h.Back()
			return nil
		}
		f := func(i int) float32 { return float32(a[i].Float()) }
		h.Event(host.Event{
			Kind: host.Kind(a[0].Int()), Slot: int32(a[1].Int()),
			A: f(2), B: f(3), C: f(4), D: f(5), E: f(6), F: f(7),
			Text: a[8].String(),
		})
		return nil
	})
	w.js.Call("listen", w.onEvent)
	<-w.stop
	w.js.Call("stop")
	return nil
}

func (w *webHost) Stop() { w.stopped.Do(func() { close(w.stop) }) }
