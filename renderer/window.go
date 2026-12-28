package renderer

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"ella.to/microui/renderer/internal/host"
)

// Window configures the window of a program on macOS, Windows or Linux:
//
//	d, err := renderer.NewWindow(renderer.Window{Title: "Shopping", Width: 420, Height: 760})
//
// Programs have one when they are built with the tag "desktop":
//
//	go run -tags desktop .
//
// Without it, New is a terminal there, and needs nothing but Go. With it,
// Linux needs GTK 4 and macOS Xcode's command line tools to build; Windows
// still needs nothing but Go. Elsewhere, there is no window to configure and
// NewWindow is NewNative.
type Window struct {
	Title         string // "" is the program's name
	Width, Height int    // of its content; 0 is 960 by 720

	// MinWidth and MinHeight are how small the user can make it.
	MinWidth, MinHeight int

	// Graphics is what to draw with. If it does not work, another is used.
	Graphics Graphics
}

func (w *Window) defaults() {
	if w.Title == "" {
		w.Title = strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
	}
	if w.Width <= 0 {
		w.Width = 960
	}
	if w.Height <= 0 {
		w.Height = 720
	}
}

// Graphics is a graphics API to draw a window with. They all draw the same.
type Graphics string

const (
	// GraphicsAuto is the platform's own: Metal on macOS, Direct3D on Windows
	// and OpenGL on Linux; or what the environment variable MICROUI_GRAPHICS
	// says, such as "vulkan".
	GraphicsAuto Graphics = ""

	OpenGL   Graphics = "opengl"
	Vulkan   Graphics = "vulkan"   // Windows and Linux
	Direct3D Graphics = "direct3d" // Windows
	Metal    Graphics = "metal"    // macOS
	Software Graphics = "software" // none: the processor draws
)

// String returns the API's name as people write it.
func (g Graphics) String() string {
	switch g {
	case GraphicsAuto:
		return "Automatic"
	case OpenGL:
		return "OpenGL"
	case Vulkan:
		return "Vulkan"
	case Direct3D:
		return "Direct3D"
	case Metal:
		return "Metal"
	case Software:
		return "Software"
	}
	return string(g)
}

// Graphics returns what the window is drawn with, or "" where that is not
// for the program to know.
func (n *Native) Graphics() Graphics {
	if s, ok := n.host.(host.Switcher); ok {
		now, _ := s.Graphics()
		return Graphics(now)
	}
	return ""
}

// GraphicsChoices returns what SetGraphics can switch to on this platform.
// Not every machine has a driver for each.
func (n *Native) GraphicsChoices() []Graphics {
	s, ok := n.host.(host.Switcher)
	if !ok {
		return nil
	}
	_, all := s.Graphics()
	out := make([]Graphics, len(all))
	for i, g := range all {
		out[i] = Graphics(g)
	}
	return out
}

// SetGraphics has the window drawn with something else from now on. Call it
// from the UI. If it returns an error, nothing has changed.
func (n *Native) SetGraphics(g Graphics) error {
	s, ok := n.host.(host.Switcher)
	if !ok {
		return errors.New("renderer: there is no choice of graphics here")
	}
	if g == GraphicsAuto {
		_, all := s.Graphics()
		g = Graphics(slices.Clone(all)[0])
	}
	return s.SetGraphics(string(g))
}
