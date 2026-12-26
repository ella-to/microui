//go:build desktop

package renderer

import (
	"ella.to/microui/renderer/internal/host"
	"ella.to/microui/renderer/internal/win"
)

func newDesktop(w Window) (host.Host, error) {
	h, err := win.New(win.Window{
		Title: w.Title, Width: w.Width, Height: w.Height, MinWidth: w.MinWidth, MinHeight: w.MinHeight, Graphics: string(w.Graphics),
	})
	if err != nil {
		return nil, err // rather than a host that is nil, but not a nil Host
	}
	return h, nil
}
