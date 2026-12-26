//go:build cgo && desktop && !android

package gtk

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"ella.to/microui/renderer/internal/desk/desktest"
)

func TestText(t *testing.T) { desktest.Text(t, &platform{}) }

func TestRegister(t *testing.T) {
	out, err := exec.Command("fc-match", "-f", "%{file}", "monospace").Output()
	if err != nil {
		t.Skip(err)
	}
	data, err := os.ReadFile(strings.TrimSpace(string(out)))
	if err != nil {
		t.Skip(err)
	}
	p := &platform{}
	desktest.Fonts(t, p, data)
	for _, f := range p.files {
		os.Remove(f)
	}
}
