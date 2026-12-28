package desk

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"ella.to/microui/renderer/internal/gpu"
)

// The names of graphics APIs.
const (
	OpenGL   = "opengl"
	Vulkan   = "vulkan"
	Direct3D = "direct3d"
	Metal    = "metal"
	Software = "software"
)

// GraphicsVariable is the environment variable that chooses a graphics API
// for a program that does not say.
const GraphicsVariable = "MICROUI_GRAPHICS"

// Engine is what a platform draws with: one of several graphics APIs, which
// it can switch between while the window is open. A platform has only to say
// how to open each. It implements two methods of Platform.
type Engine struct {
	// Names are those there are, the preferred first. The last has to work
	// everywhere.
	Names []string
	// Open starts using one on the window.
	Open func(name string) (gpu.Backend, error)

	name  string
	cur   gpu.Backend
	fresh bool // it took the place of one that failed, and has not worked yet
}

// Start opens the one called want or, if that is empty, the one the
// environment asks for. If it does not work, others are tried.
func (g *Engine) Start(want string) error {
	if want == "" {
		want = strings.ToLower(os.Getenv(GraphicsVariable))
	}
	order := g.Names
	if want != "" {
		order = append([]string{want}, order...)
	}
	var errs []error
	for _, n := range order {
		err := g.SetGraphics(n)
		if err == nil {
			if len(errs) > 0 {
				fmt.Fprintf(os.Stderr, "microui: drawing with %s, as others do not work: %v\n", n, errors.Join(errs...))
			}
			return nil
		}
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// Graphics implements host.Switcher.
func (g *Engine) Graphics() (now string, all []string) { return g.name, slices.Clone(g.Names) }

// SetGraphics implements host.Switcher.
func (g *Engine) SetGraphics(name string) error {
	if !slices.Contains(g.Names, name) {
		return fmt.Errorf("there is no graphics API %q here, only %s", name, strings.Join(g.Names, ", "))
	}
	if g.name == name && g.cur != nil {
		return nil
	}
	b, err := g.Open(name)
	if err != nil {
		return err
	}
	if g.cur != nil {
		g.cur.Close()
	}
	g.cur, g.name = b, name
	return nil
}

// Draw draws f. If what draws has failed, as when a graphics card is
// unplugged or its driver updated, it is started anew, or if that does not
// help another takes its place.
func (g *Engine) Draw(f *gpu.Frame) {
	for g.cur != nil {
		err := g.cur.Draw(f)
		if err == nil {
			g.fresh = false
			return
		}
		fmt.Fprintf(os.Stderr, "microui: %s failed: %v\n", g.name, err)
		at := slices.Index(g.Names, g.name)
		if g.fresh {
			at++
		}
		g.cur.Close()
		g.cur, g.name, g.fresh = nil, "", true
		for _, n := range g.Names[at:] {
			if g.SetGraphics(n) == nil {
				break
			}
		}
	}
}

// Close ends using what is used.
func (g *Engine) Close() {
	if g.cur != nil {
		g.cur.Close()
		g.cur = nil
	}
}

// Shown makes a Backend of a Painter, by having show put its pictures on the
// window.
func Shown(p gpu.Painter, show func(*gpu.Pixels) error) gpu.Backend { return &shown{p, show} }

type shown struct {
	gpu.Painter
	show func(*gpu.Pixels) error
}

func (s *shown) Draw(f *gpu.Frame) error {
	pix, err := s.Render(f)
	if err != nil {
		return err
	}
	return s.show(pix)
}
