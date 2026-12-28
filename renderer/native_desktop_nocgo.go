//go:build desktop && !cgo && ((darwin && !ios) || (linux && !android))

package renderer

import (
	"errors"

	"ella.to/microui/renderer/internal/host"
)

func newDesktop(Window) (host.Host, error) {
	return nil, errors.New("renderer: windows need cgo here: build with CGO_ENABLED=1 and a C compiler")
}
