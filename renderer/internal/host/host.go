// Package host is the contract between the native renderer and a platform.
//
// The renderer decides what the screen holds and encodes changes to it (see
// package scene); a Host owns the platform's views, applies those changes and
// reports events. There is one per platform: internal/ios, internal/android
// and internal/web. Desktops share one, internal/desk.
package host

import "ella.to/microui/renderer/internal/gpu"

// Host is a platform's native UI.
//
// Every method but RequestFrame and Stop is called on the platform's UI
// thread, from inside a Handler call or before Run.
type Host interface {
	// DefineFont makes a font available as id and returns its line height.
	DefineFont(id int32, f Font) (lineHeight float64)
	// RegisterFont makes the font in a TTF or OTF file available as family.
	// data is only valid during the call.
	RegisterFont(family string, data []byte)
	// TextWidth measures s in a defined font.
	TextWidth(font int32, s string) float64
	// DefineImage makes the image in a PNG, JPEG or GIF file available as id.
	// data is only valid during the call.
	DefineImage(id int32, data []byte)
	// DefineIcon makes an icon available as id: see microui.Icon.Path.
	DefineIcon(id int32, path string, solid bool)
	// Apply executes a scene.Differ batch. ops is only valid during the call.
	Apply(ops []byte)
	// SetClipboard puts text on the system clipboard.
	SetClipboard(text string)
	// SetURL shows path as the browser's address, delta screens further on in
	// its history. Hosts that are not browsers do nothing.
	SetURL(path string, delta int)
	// RequestFrame asks for a Handler.Frame call at the next display refresh.
	// Repeated requests before it coalesce. Safe from any goroutine.
	RequestFrame()
	// Run delivers events and frames to h until Stop, or forever on platforms
	// whose apps do not exit.
	Run(h Handler) error
	// Stop ends Run. Safe from any goroutine.
	Stop()
}

// Surfacer is a Host that can show 3D models where there is an image.
type Surfacer interface {
	// SetSurface sets what is shown in place of the image id.
	SetSurface(id int32, s Surface)
}

// Surface is 3D models, as seen by a camera.
type Surface struct {
	Background  [4]float32 // premultiplied
	Eye, Target [3]float32
	FOV         float32     // from bottom to top, in degrees
	Models      []gpu.Model // only Mesh and World are set
}

// Switcher is a Host that can draw with one of several graphics APIs.
type Switcher interface {
	// Graphics returns the name of the one in use, and those of all.
	Graphics() (now string, all []string)
	// SetGraphics switches to another. If that fails, nothing changes.
	SetGraphics(name string) error
}

// Handler receives a Host's callbacks, always on the UI thread.
type Handler interface {
	Event(Event)
	Frame()
	// Back is called when the user asks to go back, and reports whether there
	// was anything to go back from.
	Back() bool
}

// Font describes a typeface in layout units.
type Font struct {
	Family string // "" is the system font
	Size   float64
	Weight int // 100 to 900
	Italic bool
}

// Kind identifies an Event. The values are shared with the native code.
type Kind int32

const (
	// Attach: a fresh, empty surface replaced the previous one, if any.
	Attach Kind = iota + 1
	// Viewport: the surface is A by B, with insets C, D, E, F (top, right,
	// bottom, left).
	Viewport
	// Action: the widget in Slot was activated at (A, B).
	Action
	// Scroll: the scroll container in Slot moved to offset (A, B).
	Scroll
	// Move, Down, Up: the pointer, at (A, B). C is 1 for touch, which unlike
	// a mouse does not hover. D is the microui.MouseButton, or 0 for the left
	// one.
	Move
	Down
	Up
	// Scrollbar: scrollbars take A from the containers they appear in. Only
	// sent by platforms whose scrollbars do not float over content.
	Scrollbar
	// Edit: the text field in Slot now holds Text.
	Edit
	// Focus: the text field in Slot gained (A is 1) or lost (0) focus.
	Focus
	// Gesture: the view in Slot was held (bit 0 of A) or swiped (the bits of
	// microui.Swipe, from bit 1).
	Gesture
	_ // for the web host's use
	// URL: the address is now Text.
	URL
	// Slide: the slider in Slot moved to A, from 0 to 1.
	Slide
	// Keyboard: the on-screen keyboard covers A of the bottom of the surface.
	// It is reported at every step of its coming and going, and the frame
	// shown before the report returns.
	Keyboard
	// Corners: the surface's corners are round, with radius A.
	Corners
	// Appearance: the user has chosen dark colors if A is 1, and text B times
	// as large as usual. Also sent when fonts change for another reason, such
	// as one having been loaded.
	Appearance
	// Drag: the view in Slot is being dragged, at (A, B). C is the
	// microui.DragPhase.
	Drag
	// Pull: the view in Slot is being swiped to reveal what is behind it. A is
	// the microui.Pull.
	Pull
	// Dismiss: the user tapped where there is nothing.
	Dismiss
	// Key: the microui.Key A went down if B is 1, and otherwise up. Only sent
	// by platforms with a keyboard, while no text field has the focus.
	Key
	// Type: Text was typed, likewise.
	Type
)

// Event is something that happened on the platform, in layout units.
type Event struct {
	Kind             Kind
	Slot             int32
	A, B, C, D, E, F float32
	Text             string
}
