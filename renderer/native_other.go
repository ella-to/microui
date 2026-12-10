//go:build !ios && !android && !js

package renderer

import "errors"

// NewNative returns an error: this platform has no native driver.
func NewNative() (*Native, error) {
	return nil, errors.New("renderer: native widgets need GOOS=ios, android or js")
}

// New returns the driver for this platform: NewTerminal.
func New() (Driver, error) { return NewTerminal() }
