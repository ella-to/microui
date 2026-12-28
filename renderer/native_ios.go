package renderer

import "ella.to/microui/renderer/internal/ios"

// NewNative returns a UIKit driver. Run must then be called from the main
// goroutine, and does not return: iOS apps do not quit themselves.
func NewNative() (*Native, error) { return newNative(ios.New()), nil }

// New returns the driver for this platform: NewNative.
func New() (Driver, error) { return NewNative() }

// NewWindow is NewNative: there is no window to configure.
func NewWindow(Window) (*Native, error) { return NewNative() }
