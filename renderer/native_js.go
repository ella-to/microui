package renderer

import "ella.to/microui/renderer/internal/web"

// NewNative returns a DOM driver. It renders into the element with id
// "microui", or over the whole page if there is none.
func NewNative() (*Native, error) {
	h, err := web.New()
	if err != nil {
		return nil, err
	}
	return newNative(h), nil
}

// New returns the driver for this platform: NewNative.
func New() (Driver, error) { return NewNative() }

// NewWindow is NewNative: there is no window to configure.
func NewWindow(Window) (*Native, error) { return NewNative() }
