//go:build !ios && !android && !js && !(desktop && (darwin || linux || windows))

package renderer

import "errors"

// NewNative returns an error: this program was not built for native widgets.
func NewNative() (*Native, error) {
	return nil, errors.New("renderer: native widgets need GOOS=ios, android or js, or the tag desktop on macOS, Windows and Linux: go run -tags desktop .")
}

// NewWindow returns an error, as NewNative does.
func NewWindow(Window) (*Native, error) { return NewNative() }

// New returns the driver for this platform: NewTerminal.
func New() (Driver, error) { return NewTerminal() }
