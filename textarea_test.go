package microui

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

// area returns a focused text area fitting cols characters by rows lines.
func area(t *testing.T, buf string, cols, rows int) *fieldFixture {
	t.Helper()
	x := &fieldFixture{c: layoutCtx(), buf: buf, f: TextField{Multiline: true}, h: rows * 10}
	x.c.InputViewport(cols*10+1, 500, Insets{})
	x.c.SetClipboard = func(s string) { x.clip = s }
	x.frame()
	x.c.SetFocus(x.id)
	x.frame()
	return x
}

func wrapped(c *Context, s string, cols int) []string {
	var out []string
	for _, l := range c.wrapText(nil, s, cols*10) {
		out = append(out, s[l.start:l.end])
	}
	return out
}

func TestWrapText(t *testing.T) {
	c := layoutCtx()
	for _, tt := range []struct {
		s    string
		want string // lines joined by |
	}{
		{"", ""},
		{"abc", "abc"},
		{"hello world", "hello |world"},
		{"aa bb cc dd", "aa bb |cc dd"},
		{"abcdefgh", "abcde|fgh"},
		{"ab cdefghij k", "ab |cdefg|hij k"},
		{"a\nb", "a|b"},
		{"a\n", "a|"},
		{"\n\n", "||"},
		{"abcde\nf", "abcde|f"},
		{"abcde     f", "abcde     |f"}, // spaces overhang
		{"  x", "  x"},
	} {
		if got := strings.Join(wrapped(c, tt.s, 5), "|"); got != tt.want {
			t.Errorf("%q wraps to %q, want %q", tt.s, got, tt.want)
		}
	}
}

// TestWrapTextLosesNothing checks lines against their definition: together
// with newlines they are the text, and none but its trailing spaces is wide.
func TestWrapTextLosesNothing(t *testing.T) {
	c := layoutCtx()
	c.TextWidth = func(_ Font, s string) int { return 10 * utf8.RuneCountInString(s) }
	s := "The quick  brown föx\n\njumps-over-the-lazy-dog 你好世界你好世界 x \n end"
	for cols := 1; cols < 30; cols++ {
		joined := ""
		lines := c.wrapText(nil, s, cols*10)
		for i, l := range lines {
			joined += s[l.start:l.end]
			if !l.soft && i < len(lines)-1 {
				joined += "\n"
			}
			if w := c.TextWidth(nil, strings.TrimRight(s[l.start:l.end], " ")); w > cols*10 {
				t.Errorf("at %d columns line %q is %d wide", cols, s[l.start:l.end], w)
			}
		}
		if joined != s {
			t.Errorf("at %d columns the lines join to %q", cols, joined)
		}
	}
}

func TestTextareaTyping(t *testing.T) {
	x := area(t, "", 10, 4)
	x.typed("one")
	if res := x.key(KeyReturn); !res.Changed() || res.Submitted() {
		t.Fatalf("Return is %v, want a change", res)
	}
	x.typed("two\nthree") // a pasted newline
	if x.buf != "one\ntwo\nthree" {
		t.Fatalf("value is %q", x.buf)
	}
	if x.c.Focus() != x.id {
		t.Fatal("Return left the field")
	}
	for range 6 { // over "three" and the newline
		x.key(KeyBackspace)
	}
	if x.buf != "one\ntwo" {
		t.Fatalf("backspacing over a newline gave %q", x.buf)
	}
	if res := x.key(KeyCtrl, KeyReturn); !res.Submitted() || x.buf != "one\ntwo" {
		t.Fatalf("Ctrl-Return is %v leaving %q", res, x.buf)
	}
}

func TestTextareaVerticalMovement(t *testing.T) {
	x := area(t, "abcdef\nxy\nghijkl", 10, 5)
	at := func(want int) {
		t.Helper()
		if got := x.c.textEdit.cursor; got != want {
			t.Fatalf("caret at %d, want %d", got, want)
		}
	}
	at(16) // the end
	x.key(KeyLeft)
	at(15) // column 5
	x.key(KeyUp)
	at(9) // the end of the short line
	x.key(KeyUp)
	at(5) // back in column 5
	x.key(KeyUp)
	at(0) // above the first line is the start
	x.key(KeyDown)
	x.key(KeyEnd)
	at(9)
	x.key(KeyHome)
	at(7)
	x.key(KeyCtrl, KeyEnd)
	at(16)
	x.key(KeyDown)
	at(16)
	x.key(KeyCtrl, KeyHome)
	at(0)
}

func TestTextareaSelectsAcrossLines(t *testing.T) {
	x := area(t, "first\nsecond\nthird", 10, 5)
	x.key(KeyCtrl, KeyHome)
	x.key(KeyRight)
	x.key(KeyShift, KeyDown)
	x.key(KeyCopy)
	if x.clip != "irst\ns" {
		t.Fatalf("copied %q", x.clip)
	}
	x.typed("_")
	if x.buf != "f_econd\nthird" {
		t.Fatalf("typing over it gave %q", x.buf)
	}
}

func TestTextareaMouse(t *testing.T) {
	x := area(t, "hello\nworld\nagain", 10, 5)
	move := func(px, py int) { x.c.InputMouseMove(px, py); x.frame(); x.frame() }
	move(21, 15)
	x.c.InputMouseDown(21, 15, MouseLeft)
	x.frame()
	if got := x.c.textEdit.cursor; got != 8 {
		t.Fatalf("a click on line 2, column 2 put the caret at %d, want 8", got)
	}
	x.c.InputMouseMove(31, 25) // drag down a line
	x.frame()
	x.c.InputMouseUp(31, 25, MouseLeft)
	x.frame()
	x.key(KeyCopy)
	if x.clip != "rld\naga" {
		t.Fatalf("dragging selected %q", x.clip)
	}
	x.c.InputMouseMove(500, 400) // a drag that ended does not go on
	x.frame()
	if got := x.c.textEdit.cursor; got != 15 {
		t.Fatalf("caret followed the mouse to %d after release", got)
	}
}

func TestTextareaScrollsToCaret(t *testing.T) {
	var b strings.Builder
	for i := range 50 {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	x := area(t, strings.TrimSpace(b.String()), 10, 3)
	first := func() string { x.frame(); return texts(x.c)[0] }
	if got := first(); got != "line 47" {
		t.Fatalf("with the caret at the end, %q is on top", got)
	}
	x.key(KeyUp)
	x.key(KeyUp)
	x.key(KeyUp)
	if got := first(); got != "line 46" {
		t.Fatalf("with the caret on line 46, %q is on top", got)
	}
	x.key(KeyPageUp)
	if got := first(); got != "line 44" {
		t.Fatalf("after Page Up, %q is on top", got)
	}
	// The wheel scrolls without moving the caret, and not past the end.
	x.c.InputMouseMove(5, 5)
	x.frame()
	x.frame()
	x.c.InputScroll(0, -100)
	x.frame()
	if got := first(); got != "line 34" {
		t.Fatalf("after scrolling up 10 lines, %q is on top", got)
	}
	x.c.InputScroll(0, 1<<20)
	x.frame()
	if got := first(); got != "line 47" {
		t.Fatalf("at the bottom, %q is on top", got)
	}
}

func TestTextareaDoesNotAllocate(t *testing.T) {
	x := area(t, "The quick brown fox\njumps over the lazy dog", 10, 5)
	if n := testing.AllocsPerRun(100, func() { x.frame() }); n != 0 {
		t.Errorf("%v allocations per idle frame", n)
	}
}

// FuzzTextarea presses random keys; nothing may panic or lose
// the caret.
func FuzzTextarea(f *testing.F) {
	f.Add("hello\nworld", []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14})
	keys := []Key{KeyLeft, KeyRight, KeyUp, KeyDown, KeyHome, KeyEnd, KeyPageUp, KeyPageDown,
		KeyBackspace, KeyDelete, KeyReturn, KeySelectAll, KeyCopy, KeyCut}
	f.Fuzz(func(t *testing.T, s string, presses []byte) {
		if len(s) > 200 || len(presses) > 60 {
			return
		}
		x := area(t, s, 7, 3)
		for _, p := range presses {
			k := keys[int(p)%len(keys)]
			switch {
			case p >= 240:
				x.typed(string(rune(p)) + " \n")
			case p >= 120:
				x.key(KeyShift, k)
			default:
				x.key(k)
			}
			if n, ed := utf8.RuneCountInString(x.buf), x.c.textEdit; x.c.focus == x.id &&
				(ed.cursor < 0 || ed.cursor > n || ed.anchor < 0 || ed.anchor > n) {
				t.Fatalf("caret %d..%d in %d runes", ed.cursor, ed.anchor, n)
			}
		}
	})
}
