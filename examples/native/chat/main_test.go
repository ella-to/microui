package main

import (
	"strings"
	"testing"
	"time"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

// testChat returns a chat, and a function running a frame of it on a
// headless terminal that returns what it shows.
func testChat() (*app, *microui.Context, func() string) {
	a := newApp(func() {})
	term := renderer.NewHeadless(60, 40)
	ctx := microui.New()
	renderer.Connect(ctx, term)
	st := term.Style()
	ctx.Style = &st
	return a, ctx, func() string {
		ctx.InputViewport(60, 40, microui.Insets{})
		ctx.Begin()
		a.ui(ctx)
		ctx.End()
		renderer.Draw(term, ctx, term.Background())
		return term.Text()
	}
}

func TestChat(t *testing.T) {
	a, ctx, frame := testChat()
	a.replyTime = time.Hour
	for range 3 {
		frame()
	}
	a.draft = "hello there"
	a.send()
	frame()
	frame()
	if s := frame(); !strings.Contains(s, "hello there") {
		t.Fatalf("what was sent is not in view:\n%s", s)
	}
	a.replies <- "a reply"
	frame()
	frame()
	if s := frame(); !strings.Contains(s, "a reply") || a.typing {
		t.Fatalf("the reply is not in view:\n%s", s)
	}
	// A keyboard takes half the screen: the end stays in view.
	ctx.InputKeyboard(20)
	frame()
	frame()
	if s := frame(); !strings.Contains(s, "a reply") {
		t.Fatalf("the keyboard hides the last message:\n%s", s)
	}
}

// BenchmarkChat is a frame of a chat of 1000 messages, all of which have to be
// measured to know where the ones in view are. It is drawn, but not turned
// into text.
func BenchmarkChat(b *testing.B) {
	a := newApp(func() {})
	term := renderer.NewHeadless(60, 40)
	ctx := microui.New()
	renderer.Connect(ctx, term)
	st := term.Style()
	ctx.Style = &st
	for len(a.messages) < 1000 {
		a.messages = append(a.messages, a.messages...)
	}
	a.messages = a.messages[:1000]
	frame := func() {
		ctx.InputViewport(60, 40, microui.Insets{})
		ctx.Begin()
		a.ui(ctx)
		ctx.End()
		renderer.Draw(term, ctx, term.Background())
	}
	frame()
	b.ReportAllocs()
	for b.Loop() {
		frame()
	}
}
