package renderer

import "ella.to/microui/renderer/internal/android"

// NewNative returns an Android views driver. The program must be built as a
// shared library hosted by MicrouiActivity; see cmd/microui.
func NewNative() (*Native, error) { return newNative(android.New()), nil }

// New returns the driver for this platform: NewNative.
func New() (Driver, error) { return NewNative() }

// NewWindow is NewNative: there is no window to configure.
func NewWindow(Window) (*Native, error) { return NewNative() }
