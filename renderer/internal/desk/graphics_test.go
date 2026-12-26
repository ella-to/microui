package desk

import (
	"errors"
	"strings"
	"testing"

	"ella.to/microui/renderer/internal/gpu"
)

// fake is a graphics API that fails after some frames.
type fake struct {
	log  *[]string
	name string
	good int
}

func (f *fake) Draw(*gpu.Frame) error {
	if f.good--; f.good < 0 {
		return errors.New("lost")
	}
	*f.log = append(*f.log, "draw "+f.name)
	return nil
}
func (f *fake) Close() { *f.log = append(*f.log, "close "+f.name) }

func TestEngine(t *testing.T) {
	var log []string
	works := map[string]int{"a": 1, "b": 100, "c": 100}
	g := &Engine{Names: []string{"a", "b", "c"}}
	g.Open = func(name string) (gpu.Backend, error) {
		n, ok := works[name]
		if !ok {
			return nil, errors.New("no " + name)
		}
		log = append(log, "open "+name)
		return &fake{&log, name, n}, nil
	}
	is := func(want string) {
		t.Helper()
		if got := strings.Join(log, ", "); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
		log = nil
	}

	t.Setenv(GraphicsVariable, "C")
	if err := g.Start(""); err != nil {
		t.Fatal(err)
	}
	is("open c")
	if err := g.SetGraphics("a"); err != nil {
		t.Fatal(err)
	}
	is("open a, close c") // there never is none
	if g.SetGraphics("zzz") == nil {
		t.Error("there is no zzz")
	}
	g.Draw(nil)
	is("draw a")
	g.Draw(nil) // fails: it is started again, once
	is("close a, open a, draw a")
	works["a"] = 0
	g.Draw(nil) // now it does not work at all
	is("close a, open a, close a, open b, draw b")
	delete(works, "a")
	if g.SetGraphics("a") == nil {
		t.Error("a should not work")
	}
	if now, _ := g.Graphics(); now != "b" {
		t.Error("now it draws with", now)
	}
	is("")

	// One that does not work is not the end.
	g = &Engine{Names: []string{"a", "b"}, Open: g.Open}
	if err := g.Start("a"); err != nil {
		t.Fatal(err)
	}
	is("open b")
}
