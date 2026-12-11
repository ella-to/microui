package android

/*
#cgo LDFLAGS: -llog
#include <stdbool.h>
#include <stdlib.h>
#include "jni_android.h"
*/
import "C"

import (
	"bytes"
	"errors"
	"log"
	"sync"
	"unicode/utf16"
	"unsafe"

	"ella.to/microui/renderer/internal/host"
)

// In a shared library Go does not run main by itself; the activity asks for it
// through nativeStart once it exists.
//
//go:linkname mainMain main.main
func mainMain()

func init() {
	// Android discards stderr. Send the log where logcat finds it.
	log.SetFlags(0)
	log.SetOutput(logcat{})
}

type logcat struct{}

func (logcat) Write(p []byte) (int, error) {
	s := C.CString(string(bytes.ReplaceAll(p, []byte{0}, nil)))
	C.muiLog(s)
	C.free(unsafe.Pointer(s))
	return len(p), nil
}

// app is shared between main's goroutine, in Run, and the UI thread.
var app struct {
	sync.Mutex
	running bool         // main is
	handler host.Handler // set during Run
	stop    chan struct{}
	// the latest of each, until a handler has seen it
	viewport, appearance, corners *host.Event
}

type androidHost struct{}

// New returns the host.
func New() host.Host { return androidHost{} }

// chars returns s as Java's UTF-16, for C to read during a call.
func chars(s string) (*C.uint16_t, C.int) {
	// Straight from the string, without first making a slice of runes.
	u := make([]uint16, 0, max(len(s), 1))
	for _, r := range s {
		u = utf16.AppendRune(u, r)
	}
	if len(u) == 0 {
		return (*C.uint16_t)(unsafe.Pointer(&u[:1][0])), 0
	}
	return (*C.uint16_t)(unsafe.Pointer(&u[0])), C.int(len(u))
}

func (androidHost) DefineFont(id int32, f host.Font) float64 {
	p, n := chars(f.Family)
	return float64(C.muiDefineFont(C.int32_t(id), C.double(f.Size), C.int(f.Weight), C.bool(f.Italic), p, n))
}

func (androidHost) RegisterFont(family string, data []byte) {
	p, n := chars(family)
	C.muiRegisterFont(p, n, unsafe.Pointer(unsafe.SliceData(data)), C.int(len(data)))
}

func (androidHost) TextWidth(font int32, s string) float64 {
	p, n := chars(s)
	return float64(C.muiTextWidth(C.int32_t(font), p, n))
}

func (androidHost) Apply(ops []byte) {
	C.muiApply(unsafe.Pointer(unsafe.SliceData(ops)), C.int(len(ops)))
}

func (androidHost) DefineImage(id int32, data []byte) {
	C.muiDefineImage(C.int32_t(id), unsafe.Pointer(unsafe.SliceData(data)), C.int(len(data)))
}

func (androidHost) DefineIcon(id int32, path string, solid bool) {
	p, n := chars(path)
	C.muiDefineIcon(C.int32_t(id), p, n, C.bool(solid))
}

func (androidHost) SetURL(string, int) {}

func (androidHost) SetClipboard(text string) {
	p, n := chars(text)
	C.muiSetClipboard(p, n)
}

func (androidHost) RequestFrame() { C.muiRequestFrame() }

func (androidHost) Run(h host.Handler) error {
	app.Lock()
	if app.handler != nil {
		app.Unlock()
		return errors.New("renderer: Run called twice")
	}
	app.handler = h
	app.stop = make(chan struct{})
	stop := app.stop
	app.Unlock()

	C.muiRequestFrame()
	<-stop // the UI thread does the rest

	app.Lock()
	app.handler = nil
	app.Unlock()
	return nil
}

func (androidHost) Stop() {
	app.Lock()
	if app.stop != nil {
		close(app.stop)
		app.stop = nil
	}
	app.Unlock()
	C.muiStop()
}

// current returns the handler, or nil outside Run.
func current() host.Handler {
	app.Lock()
	defer app.Unlock()
	return app.handler
}

// muiGoStart runs main, unless it already is: the process can outlive an
// activity and be given a new one.
//
//export muiGoStart
func muiGoStart(zone *C.uint16_t, n, east C.int) {
	app.Lock()
	defer app.Unlock()
	if app.running {
		return
	}
	host.SetTimeZone(string(utf16.Decode(unsafe.Slice((*uint16)(unsafe.Pointer(zone)), int(n)))), int(east))
	app.running = true
	go func() {
		main := mainMain // the linker only knows its address later
		main()
		app.Lock()
		app.running = false
		app.Unlock()
	}()
}

//export muiGoEvent
func muiGoEvent(kind, slot C.int32_t, a, b, c, d, e, f C.float) {
	ev := host.Event{
		Kind: host.Kind(kind), Slot: int32(slot),
		A: float32(a), B: float32(b), C: float32(c), D: float32(d), E: float32(e), F: float32(f),
	}
	app.Lock()
	h := app.handler
	switch ev.Kind { // kept even once delivered, for a main that calls Run again
	case host.Viewport:
		app.viewport = &ev
	case host.Appearance:
		app.appearance = &ev
	case host.Corners:
		app.corners = &ev
	}
	app.Unlock()
	if h != nil {
		h.Event(ev)
	}
}

//export muiGoBack
func muiGoBack() C.bool {
	h := current()
	return C.bool(h != nil && h.Back())
}

//export muiGoEdit
func muiGoEdit(slot C.int32_t, s *C.uint16_t, n C.int) {
	text := string(utf16.Decode(unsafe.Slice((*uint16)(unsafe.Pointer(s)), int(n))))
	if h := current(); h != nil {
		h.Event(host.Event{Kind: host.Edit, Slot: int32(slot), Text: text})
	}
}

// seen is the handler that already knows the viewport. UI thread only.
var seen host.Handler

//export muiGoFrame
func muiGoFrame() {
	h := current()
	if h == nil {
		return
	}
	if seen != h {
		seen = h
		app.Lock()
		known := []*host.Event{app.appearance, app.corners, app.viewport}
		app.Unlock()
		h.Event(host.Event{Kind: host.Attach})
		for _, e := range known {
			if e != nil {
				h.Event(*e)
			}
		}
	}
	h.Frame()
}
