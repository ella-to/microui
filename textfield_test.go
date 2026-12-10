package microui

import (
	"strings"
	"testing"
)

// fieldFixture is a focused text field filling the width of a screen, at
// (0,0), with 10-unit-wide characters, 10-unit-tall lines and no padding.
type fieldFixture struct {
	c    *Context
	buf  string
	f    TextField
	h    int
	clip string // last text copied
	res  Result // of the last frame
	id   ID
}

func newField(t *testing.T, buf string, f TextField) *fieldFixture {
	t.Helper()
	x := &fieldFixture{c: layoutCtx(), buf: buf, f: f, h: 20}
	x.c.SetClipboard = func(s string) { x.clip = s }
	x.frame()
	x.c.SetFocus(x.id)
	x.frame()
	if x.c.Focus() != x.id {
		t.Fatal("the field did not take focus")
	}
	return x
}

func (x *fieldFixture) frame() Result {
	screen(x.c, func() {
		x.c.LayoutRow([]int{-1}, x.h)
		x.res = x.c.TextField(&x.buf, x.f)
		x.id = x.c.LastID()
	})
	return x.res
}

func (x *fieldFixture) key(keys ...Key) Result {
	for _, k := range keys {
		x.c.InputKeyDown(k)
	}
	res := x.frame()
	for _, k := range keys {
		x.c.InputKeyUp(k)
	}
	return res
}

func (x *fieldFixture) typed(s string) Result {
	x.c.InputText(s)
	return x.frame()
}

func TestCopyAndCut(t *testing.T) {
	x := newField(t, "hello 👋 world", TextField{})
	x.key(KeyCopy)
	if x.clip != "" {
		t.Fatalf("copied %q with nothing selected", x.clip)
	}
	if x.c.TextSelected() {
		t.Fatal("text selected before selecting any")
	}
	for range 7 { // " 👋 world" is 8 runes; take " world" and the wave
		x.key(KeyShift, KeyLeft)
	}
	if !x.c.TextSelected() {
		t.Fatal("no text selected after selecting some")
	}
	x.key(KeyCopy)
	if x.clip != "👋 world" || x.buf != "hello 👋 world" {
		t.Fatalf("copied %q leaving %q", x.clip, x.buf)
	}
	x.clip = ""
	if res := x.key(KeyCut); !res.Changed() {
		t.Error("cutting is not a change")
	}
	if x.clip != "👋 world" || x.buf != "hello " {
		t.Fatalf("cut %q leaving %q", x.clip, x.buf)
	}
	x.typed("there")
	if x.buf != "hello there" {
		t.Fatalf("typing after a cut gave %q", x.buf)
	}
	x.c.SetClipboard = nil
	x.key(KeySelectAll)
	x.key(KeyCopy) // nowhere to copy to
}

func TestPasswordIsNotCopied(t *testing.T) {
	x := newField(t, "secret", TextField{Opt: OptPassword})
	x.key(KeySelectAll)
	x.key(KeyCut)
	if x.clip != "" || x.buf != "secret" {
		t.Fatalf("cut %q from a password, leaving %q", x.clip, x.buf)
	}
}

func TestReadOnly(t *testing.T) {
	x := newField(t, "fixed", TextField{ReadOnly: true})
	x.typed("no")
	x.key(KeyBackspace)
	x.key(KeyDelete)
	x.key(KeySelectAll)
	x.key(KeyCut)
	if x.buf != "fixed" || x.res.Changed() {
		t.Fatalf("read-only value became %q", x.buf)
	}
	if x.clip != "fixed" {
		t.Fatalf("copied %q, want it all", x.clip)
	}
}

func TestMaxLen(t *testing.T) {
	x := newField(t, "", TextField{MaxLen: 5})
	x.typed("سلام دنیا") // multi-byte: the limit counts runes
	if x.buf != "سلام " {
		t.Fatalf("kept %q of a long paste, want 5 runes", x.buf)
	}
	if res := x.typed("x"); res.Changed() || x.buf != "سلام " {
		t.Fatalf("a full field took more: %q", x.buf)
	}
	x.key(KeySelectAll)
	x.typed("abcdefgh") // a selection makes room
	if x.buf != "abcde" {
		t.Fatalf("pasting over everything gave %q", x.buf)
	}
}

func TestSingleLineFlattensPastes(t *testing.T) {
	x := newField(t, "", TextField{})
	x.typed("a\nb\r\nc\rd")
	if x.buf != "a b c d" {
		t.Fatalf("pasted %q", x.buf)
	}
}

func TestSelectOnFocus(t *testing.T) {
	x := newField(t, "old", TextField{SelectOnFocus: true})
	x.typed("new")
	if x.buf != "new" {
		t.Fatalf("typing over a selected value gave %q", x.buf)
	}
}

func TestHint(t *testing.T) {
	x := newField(t, "", TextField{Hint: "Your name"})
	shown := func() bool { return strings.Contains(strings.Join(texts(x.c), "|"), "Your name") }
	if x.frame(); !shown() {
		t.Error("no hint in an empty, focused field")
	}
	x.c.SetFocus(0)
	if x.frame(); !shown() {
		t.Error("no hint in an empty field")
	}
	x.buf = "Ada"
	if x.frame(); shown() {
		t.Error("the hint shows beside a value")
	}
}

func TestTextFieldDoesNotAllocate(t *testing.T) {
	x := newField(t, "some text", TextField{Hint: "hint", MaxLen: 20})
	if n := testing.AllocsPerRun(100, func() { x.frame() }); n != 0 {
		t.Errorf("%v allocations per idle frame", n)
	}
}
