package win

import (
	"os"
	"path/filepath"
	"testing"

	"ella.to/microui/renderer/internal/desk/desktest"
)

// TestRegister registers Consolas under another name.
func TestRegister(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "Fonts", "consola.ttf"))
	if err != nil {
		t.Skip(err)
	}
	e, err := newTextEngine()
	if err != nil {
		t.Skip(err)
	}
	defer e.close()
	desktest.Fonts(t, &platform{text: e, dpi: 96}, data)
}
