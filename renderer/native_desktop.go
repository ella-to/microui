//go:build desktop && ((darwin && !ios) || (linux && !android) || windows)

package renderer

// NewNative returns a driver for a window. Run must then be called from the
// main goroutine, and returns when the user closes the window.
func NewNative() (*Native, error) { return NewWindow(Window{}) }

// NewWindow is NewNative, with a say in what the window is like.
func NewWindow(w Window) (*Native, error) {
	w.defaults()
	h, err := newDesktop(w)
	if err != nil {
		return nil, err
	}
	return newNative(h), nil
}

// New returns the driver for this platform: NewNative.
func New() (Driver, error) { return NewNative() }
