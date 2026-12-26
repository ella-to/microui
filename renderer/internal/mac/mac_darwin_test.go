//go:build cgo && desktop && !ios

package mac

import (
	"os"
	"testing"

	"ella.to/microui/renderer/internal/desk"
	"ella.to/microui/renderer/internal/desk/desktest"
	"ella.to/microui/renderer/internal/gpu"
	"ella.to/microui/renderer/internal/gpu/gputest"
)

func TestMetal(t *testing.T) {
	m, err := newMetal(nil)
	if err != nil {
		t.Skip(err) // a virtual machine without a graphics card
	}
	defer m.Close()
	to := m.target(gputest.W, gputest.H)
	defer freeObject(to)
	f := gputest.Frame()
	for range 3 { // the second time, everything is there already
		if err := m.draw(f, to); err != nil {
			t.Fatal(err)
		}
	}
	want, _ := new(gpu.Software).Render(f)
	gputest.Compare(t, "metal", m.read(to, gputest.W, gputest.H), want)
}

func engine() *platform { return &platform{fonts: map[int32]desk.Metrics{}} }

func TestText(t *testing.T) { desktest.Text(t, engine()) }

func TestRegister(t *testing.T) {
	for _, path := range []string{"/System/Library/Fonts/Supplemental/Courier New.ttf", "/Library/Fonts/Courier New.ttf"} {
		if data, err := os.ReadFile(path); err == nil {
			desktest.Fonts(t, engine(), data)
			return
		}
	}
	t.Skip("no font to register")
}
