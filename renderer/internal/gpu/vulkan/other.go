//go:build !(amd64 || arm64) && (windows || (cgo && desktop && linux && !android))

package vulkan

import (
	"errors"

	"ella.to/microui/renderer/internal/gpu"
)

// Painter is not there on 32-bit processors.
type Painter struct{ gpu.Software }

// New returns an error.
func New() (*Painter, error) { return nil, errors.New("vulkan: needs a 64-bit processor") }

// Name returns nothing.
func (p *Painter) Name() string { return "" }
