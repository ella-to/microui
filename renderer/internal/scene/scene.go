// Package scene turns a sequence of immediate-mode frames into the smallest
// set of changes to a retained tree of native views.
//
// Each frame the renderer rebuilds the whole list of nodes with a Differ's
// builder methods, then Commit compares it with the previous frame's and
// encodes the difference as a compact binary batch for the native side. An
// unchanged frame encodes to nothing, so it costs no native call at all.
//
// The package is platform-neutral and does not allocate once warmed up.
package scene

import (
	"encoding/binary"
	"hash/maphash"
	"math"
	"slices"

	"ella.to/microui"
)

// Kind is a node's type. The values are part of the wire format.
type Kind uint8

const (
	Group  Kind = iota + 1 // container
	Clip                   // clipping container
	Scroll                 // clipping, scrolling container
	Button
	Box  // filled rectangle
	Text // one line of text
	Icon
	Textbox
	Textarea
	View // container with an appearance, gestures and animations
	Image
	Slider
	Date
	Zoom // an image to look at closer
)

func (k Kind) container() bool { return k <= Scroll || k == View }

// node is one view. Two nodes that are equal (ignoring the bookkeeping at the
// top) look the same.
type node struct {
	kind   Kind
	parent int32 // index in the frame's node list, or -1 for the surface
	slot   int32 // the native view, once matched or created
	id     microui.ID

	rect   microui.Rect // relative to the parent
	clip   edges        // how much of each edge is cut off
	text   string
	font   int32
	ink    microui.Color
	radius int32
	state  uint32
	icon   int32
	x      *extra // what only some kinds have (see hasExtra), or nil
}

// extra is what only some kinds of node have. Kept apart, it leaves the
// usual node, of text, small.
type extra struct {
	fill    fill
	content microui.Vec2
	scroll  microui.Vec2
	pad     int32
	hint    string
	traits  uint32
	accent  accent
	shadow  int32
	pose    pose
	motion  motion
	image   image
	value   float32
	touch   touch
}

// hasExtra reports whether nodes of kind k have an extra.
func (k Kind) hasExtra() bool {
	return kindProps[k]&^(propFrame|propClip|propText|propFont|propInk|propRadius|propState|propIcon) != 0
}

// sameNode reports whether a and b, of the same kind, look the same.
func sameNode(a, b *node) bool {
	if a.x == nil {
		return *a == *b
	}
	if *a.x != *b.x {
		return false
	}
	c := *a
	c.x = b.x
	return c == *b
}

// extras holds a frame's extras in blocks that do not move, so that nodes
// can point at them.
type extras struct {
	blocks []*[64]extra
	n      int
}

// alloc returns an empty extra.
func (e *extras) alloc() *extra {
	if e.n == len(e.blocks)*64 {
		e.blocks = append(e.blocks, new([64]extra))
	}
	x := &e.blocks[e.n/64][e.n%64]
	*x = extra{}
	e.n++
	return x
}

type edges struct{ l, t, r, b int32 }

// pose is how a view is transformed.
type pose struct {
	fade, scale, turn float32
	offset            microui.Vec2
}

// touch is how a view responds to being dragged.
type touch struct{ revealRight, revealLeft, handle int32 }

// image is what an image view shows.
type image struct {
	id  int32 // of one defined beforehand, or 0
	url string
	fit microui.Fit
}

// motion is how a view animates.
type motion struct {
	enter, exit microui.Effect
	curve       microui.Curve
	change      bool
	ms          int32
}

type accent struct{ caret, selection microui.Color }

type fill struct{ rest, hover, press, border microui.Color }

// Operation codes and property bits of the wire format. A batch is a sequence
// of little-endian 32-bit words. Each operation starts with opcode|slot<<8;
// slot 0 is the surface. Text is a byte count then UTF-8 padded to a word.
// Colors are 0xAARRGGBB.
const (
	opCreate     = 1 // kind|parentSlot<<8: append a new view to its parent
	opRemove     = 2 // descendants are removed explicitly, children first
	opMove       = 3 // slot to insert before, or 0 for last
	opProps      = 4 // property mask, then each property in bit order
	opBackground = 5 // color
	opForget     = 6 // the slot is free, but its view stays in its exiting parent
	opExit       = 7 // milliseconds: play the exit animation, then remove; likewise free
)

const (
	propFrame   = 1 << iota // x y w h
	propClip                // left top right bottom
	propText                // text
	propFont                // font id
	propInk                 // color
	propFill                // rest hover press border
	propRadius              // radius
	propState               // state bits
	propIcon                // microui.Icon
	propContent             // w h
	propScroll              // x y
	propPad                 // padding
	propHint                // text
	propTraits              // trait bits
	propAccent              // caret selection
	propShadow              // size
	propPose                // opacity scale degrees (floats), x y
	propMotion              // enter|exit<<8|curve<<16|change<<24, milliseconds
	propImage               // image id, fit, text (URL)
	propValue               // float
	propTouch               // how far it reveals when swiped right and left, width of handle
)

// Bits of propState.
const (
	StateLoading = 1 << iota
	StateDisabled
	StatePlatformLook
	StateAlignCenter
	StateAlignRight
	StateFocused // text fields: has the keyboard
	StateInert
	StatePressable
	StateLongPress
	StateClip
	StateSelected
	StateDrag

	StateSwipeShift = 16 // microui.Swipe goes here
)

// propTraits packs a text field's configuration: four bits each of
// microui.Keyboard, ReturnKey, Caps and Autofill, then these.
const (
	TraitNoCorrect = 1 << (16 + iota)
	TraitPassword
	TraitReadOnly
	TraitSelectOnFocus
)

// kindProps is which properties each kind of view has.
var kindProps = [...]uint32{
	Group:  propFrame | propState,
	Clip:   propFrame,
	Scroll: propFrame | propContent | propScroll,
	Button: propFrame | propText | propFont | propInk | propFill | propRadius | propState | propPad,
	Box:    propFrame | propInk,
	Text:   propFrame | propClip | propText | propFont | propInk,
	Icon:   propFrame | propClip | propInk | propIcon,

	Textbox:  fieldProps,
	Textarea: fieldProps,

	Slider: propFrame | propFill | propState | propAccent | propValue,
	Date:   propFrame | propText | propFont | propInk | propFill | propRadius | propState | propPad | propAccent,

	Image: propFrame | propRadius | propHint | propImage,
	Zoom:  propFrame | propRadius | propHint | propImage,

	View: propFrame | propFill | propRadius | propState | propHint | propTraits | propShadow | propPose | propMotion | propTouch,
}

const fieldProps = propFrame | propText | propFont | propInk | propFill | propRadius | propState |
	propPad | propHint | propTraits | propAccent

// Differ accumulates a frame and diffs it against the previous one. The zero
// value is ready to use.
type Differ struct {
	prev, cur   []node
	prevX, curX extras // what their nodes' x point at
	bg          microui.Color
	prevBG      microui.Color
	hasBG       bool // prevBG is what the native side shows

	// builder state
	open    []int32 // indices of the open containers
	origin  []microui.Vec2
	clip    microui.Rect
	clipped bool

	// slots: free ones to reuse, and what each holds
	free  []int32
	slots []int32 // slot -> index in prev, or -1

	out []byte

	// scratch for rematch
	byKey   keyTable
	chain   []int32 // next prev node with the same key, or -1
	claimed []bool
	linger  []int32 // how long what is gone stays on screen
	order   orderScratch
}

// ---- building a frame ---------------------------------------------------------

// Begin starts a frame on a surface of color bg.
func (d *Differ) Begin(bg microui.Color) {
	d.cur = d.cur[:0]
	d.curX.n = 0
	d.open = d.open[:0]
	d.origin = d.origin[:0]
	d.clipped = false
	d.bg = bg
}

// SetClip clips following text and icons to r.
func (d *Differ) SetClip(r microui.Rect) { d.clip, d.clipped = r, true }

// add appends a node at surface-space rect r.
func (d *Differ) add(n node, r microui.Rect) *node {
	n.parent = -1
	if i := len(d.open) - 1; i >= 0 {
		n.parent = d.open[i]
		r.X -= d.origin[i].X
		r.Y -= d.origin[i].Y
	}
	n.rect = r
	d.cur = append(d.cur, n)
	return &d.cur[len(d.cur)-1]
}

// Open starts a container; nodes until the matching Close are inside it.
func (d *Differ) Open(w *microui.Widget) {
	k := Group
	switch w.Kind {
	case microui.WidgetClip:
		k = Clip
	case microui.WidgetScroll:
		k = Scroll
	case microui.WidgetView:
		k = View
	}
	n := node{kind: k, id: w.ID}
	if k.hasExtra() {
		n.x = d.curX.alloc()
	}
	switch k {
	case Group:
		if w.Inert {
			n.state = StateInert
		}
	case Scroll:
		n.x.content, n.x.scroll = w.Content, w.Scroll
	case View:
		n.setView(&w.View)
		if w.Inert {
			n.state |= StateInert
		}
	}
	d.add(n, w.Rect)
	d.open = append(d.open, int32(len(d.cur)-1))
	d.origin = append(d.origin, microui.Vec2{X: w.Rect.X - w.Shift.X, Y: w.Rect.Y - w.Shift.Y})
	d.clipped = false
}

// setView sets n's properties to those of v.
func (n *node) setView(v *microui.View) {
	n.x.fill = fill{rest: v.Fill, border: v.Border}
	n.radius = int32(v.Radius)
	n.x.hint = v.Label
	n.x.traits = uint32(v.Role)
	n.x.shadow = int32(v.Shadow)
	set := func(on bool, bit uint32) {
		if on {
			n.state |= bit
		}
	}
	set(v.Inert, StateInert)
	set(v.Pressable, StatePressable)
	set(v.LongPress, StateLongPress)
	set(v.Clip, StateClip)
	set(v.Selected, StateSelected)
	set(v.Drag != microui.DragNone, StateDrag)
	n.state |= uint32(v.Swipe) << StateSwipeShift
	n.x.touch = touch{int32(v.Reveal[0]), int32(v.Reveal[1]), int32(v.DragHandle)}

	n.x.pose = pose{fade: v.Fade, scale: v.Scale, turn: v.Turn, offset: v.Offset}
	if v.Scale == 0 {
		n.x.pose.scale = 1
	}
	m := &v.Motion
	if m.Enter != 0 || m.Exit != 0 || m.Change {
		d := m.Duration
		if d <= 0 {
			d = microui.DefaultDuration
		}
		n.x.motion = motion{m.Enter, m.Exit, m.Curve, m.Change, int32(d.Milliseconds())}
	}
}

// Close ends the innermost container.
func (d *Differ) Close() {
	d.open = d.open[:len(d.open)-1]
	d.origin = d.origin[:len(d.origin)-1]
	d.clipped = false
}

// Control adds a button or text field.
func (d *Differ) Control(w *microui.Widget, font int32) {
	x := d.curX.alloc()
	x.pad, x.fill = int32(w.Padding), fill{w.Fill, w.Hover, w.Press, w.Border}
	n := node{kind: Button, id: w.ID, text: w.Text, font: font, ink: w.Ink, radius: int32(w.Radius), x: x}
	set := func(on bool, bit uint32) {
		if on {
			n.state |= bit
		}
	}
	set(w.Loading, StateLoading)
	set(w.Disabled, StateDisabled)
	set(w.Look == microui.LookPlatform, StatePlatformLook)
	set(w.Align&microui.OptAlignCenter != 0, StateAlignCenter)
	set(w.Align&microui.OptAlignRight != 0, StateAlignRight)
	set(w.Focused, StateFocused)
	switch w.Kind {
	case microui.WidgetSlider:
		*x = extra{fill: x.fill, value: w.Value, accent: accent{w.Accent, w.Select}}
		n = node{kind: Slider, id: w.ID, state: n.state, x: x}
	case microui.WidgetDate:
		n.kind, n.x.accent = Date, accent{w.Accent, w.Select}
	}
	if w.Kind == microui.WidgetTextbox || w.Kind == microui.WidgetTextarea {
		n.kind = Textbox
		if w.Kind == microui.WidgetTextarea {
			n.kind = Textarea
		}
		f := &w.Field
		n.x.hint = f.Hint
		n.x.accent = accent{w.Accent, w.Select}
		n.x.traits = uint32(f.Keyboard)&15 | uint32(f.Return)&15<<4 | uint32(f.Caps)&15<<8 | uint32(f.Autofill)&15<<12
		trait := func(on bool, bit uint32) {
			if on {
				n.x.traits |= bit
			}
		}
		trait(f.NoCorrect, TraitNoCorrect)
		trait(f.Opt&microui.OptPassword != 0, TraitPassword)
		trait(f.ReadOnly, TraitReadOnly)
		trait(f.SelectOnFocus, TraitSelectOnFocus)
	}
	d.add(n, w.Rect)
}

// Image adds an image. If it has no URL, its data has been defined.
func (d *Differ) Image(w *microui.Widget) {
	m := image{id: w.Image.ID(), fit: w.Fit}
	if u := w.Image.URL(); u != "" {
		m = image{url: u, fit: w.Fit}
	}
	x := d.curX.alloc()
	x.hint, x.image = w.Text, m
	kind := Image
	if w.Zoom {
		kind = Zoom
	}
	d.add(node{kind: kind, id: w.ID, radius: int32(w.Radius), x: x}, w.Rect)
}

// Box adds a filled rectangle.
func (d *Differ) Box(r microui.Rect, c microui.Color) {
	d.add(node{kind: Box, ink: c}, r)
}

// Text adds a line of text measuring r.
func (d *Differ) Text(s string, font int32, r microui.Rect, c microui.Color) {
	if e, ok := d.visible(r); ok && s != "" {
		d.add(node{kind: Text, text: s, font: font, ink: c, clip: e}, r)
	}
}

// Icon adds a built-in icon.
func (d *Differ) Icon(id microui.Icon, r microui.Rect, c microui.Color) {
	if e, ok := d.visible(r); ok {
		d.add(node{kind: Icon, icon: int32(id), ink: c, clip: e}, r)
	}
}

// visible returns how much of r the clip rectangle cuts off each edge, and
// whether anything is left.
func (d *Differ) visible(r microui.Rect) (edges, bool) {
	if r.Empty() {
		return edges{}, false
	}
	if !d.clipped {
		return edges{}, true
	}
	in := r.Intersect(d.clip)
	if in.Empty() {
		return edges{}, false
	}
	return edges{
		l: int32(in.X - r.X),
		t: int32(in.Y - r.Y),
		r: int32(r.X + r.W - in.X - in.W),
		b: int32(r.Y + r.H - in.Y - in.H),
	}, true
}

// ---- events ---------------------------------------------------------------------

// Lookup returns the control a native view stands for, or false if the view
// is gone (its event was already in flight).
func (d *Differ) Lookup(slot int32) (microui.ID, bool) {
	if slot <= 0 || int(slot) >= len(d.slots) || d.slots[slot] < 0 {
		return 0, false
	}
	return d.prev[d.slots[slot]].id, true
}

// NoteScroll records that the user scrolled a view, so that the next Commit
// does not mistake the offset for one the program has yet to apply.
func (d *Differ) NoteScroll(slot int32, x, y int) {
	if _, ok := d.Lookup(slot); ok {
		d.prev[d.slots[slot]].x.scroll = microui.Vec2{X: x, Y: y}
	}
}

// NoteEdit records that the user edited a text field, as NoteScroll does.
func (d *Differ) NoteEdit(slot int32, text string) {
	if _, ok := d.Lookup(slot); ok {
		d.prev[d.slots[slot]].text = text
	}
}

// NoteSlide records that the user moved a slider, likewise.
func (d *Differ) NoteSlide(slot int32, value float32) {
	if _, ok := d.Lookup(slot); ok {
		d.prev[d.slots[slot]].x.value = value
	}
}

// NoteFocus records that a text field gained or lost focus, likewise.
func (d *Differ) NoteFocus(slot int32, focused bool) {
	if _, ok := d.Lookup(slot); ok {
		n := &d.prev[d.slots[slot]]
		n.state &^= StateFocused
		if focused {
			n.state |= StateFocused
		}
	}
}

// Reset forgets the native side: the next Commit recreates everything.
func (d *Differ) Reset() {
	d.prev = d.prev[:0]
	d.free = d.free[:0]
	d.slots = d.slots[:0]
	d.hasBG = false
}

// ---- diffing ----------------------------------------------------------------------

// Commit ends the frame and returns the batch that brings the native side up
// to date, or nil if it already is. The batch is valid until the next Commit.
func (d *Differ) Commit() []byte {
	if len(d.open) != 0 {
		panic("scene: unclosed container")
	}
	if len(d.slots) == 0 {
		d.slots = append(d.slots, -1) // slot 0 is the surface
	}
	d.out = d.out[:0]
	if !d.hasBG || d.bg != d.prevBG {
		d.word(opBackground)
		d.color(d.bg)
		d.prevBG, d.hasBG = d.bg, true
	}
	if d.sameShape() {
		// The usual frame: the same views, perhaps with different properties.
		for i := range d.cur {
			d.cur[i].slot = d.prev[i].slot
			d.update(&d.prev[i], &d.cur[i])
		}
	} else {
		d.rematch()
	}
	d.prev, d.cur = d.cur, d.prev
	d.prevX, d.curX = d.curX, d.prevX
	for i := range d.prev {
		d.slots[d.prev[i].slot] = int32(i)
	}
	if len(d.out) == 0 {
		return nil
	}
	return d.out
}

// sameShape reports whether the frame has the previous one's nodes in the same
// order. If much of the text differs it says no even so: rows probably
// scrolled by, and rematch will find the text's old views instead of
// rewriting each one.
func (d *Differ) sameShape() bool {
	if len(d.prev) != len(d.cur) {
		return false
	}
	moved := 0
	for i := range d.cur {
		a, b := &d.prev[i], &d.cur[i]
		if a.kind != b.kind || a.parent != b.parent || a.id != b.id {
			return false
		}
		if a.kind == Text && a.text != b.text {
			moved++
		}
	}
	return moved <= 4 || moved <= len(d.cur)/8
}

// matchKey is what makes a node in one frame the same view in the next.
type matchKey struct {
	parent int32 // slot
	kind   Kind
	id     microui.ID
	text   string // only for exact matches of text
}

// rematch diffs frames whose structure differs.
func (d *Differ) rematch() {
	d.claimed = append(d.claimed[:0], make([]bool, len(d.prev))...)

	// Pass 1: controls and containers match by identity, text by content. A
	// node's parent precedes it, so its slot is already known.
	const unmatched = 0
	prevKey := func(n *node, exact bool) matchKey {
		k := matchKey{parent: slotOf(d.prev, n.parent), kind: n.kind, id: n.id}
		if exact && n.kind == Text {
			k.text = n.text
		}
		return k
	}
	curKey := func(n *node, exact bool) matchKey {
		k := matchKey{parent: slotOf(d.cur, n.parent), kind: n.kind, id: n.id}
		if exact && n.kind == Text {
			k.text = n.text
		}
		return k
	}
	// What has not changed at the start is matched as it is. The table would
	// match it the same way: each node is the first unclaimed one with its key.
	same := 0
	for same < len(d.cur) && same < len(d.prev) {
		n, o := &d.cur[same], &d.prev[same]
		if n.kind != o.kind || n.id != o.id || n.parent != o.parent || n.kind == Text && n.text != o.text {
			break
		}
		n.slot = o.slot
		d.claimed[same] = true
		same++
	}
	d.index(func(n *node) (matchKey, bool) { return prevKey(n, true), true })
	for i := same; i < len(d.cur); i++ {
		n := &d.cur[i]
		n.slot = unmatched
		if n.parent >= 0 && d.cur[n.parent].slot == unmatched {
			continue // inside a new container: new itself
		}
		if j, ok := d.claim(curKey(n, true)); ok {
			n.slot = d.prev[j].slot
		}
	}
	// Pass 2: leftover drawing is recycled in order, whatever it shows.
	d.index(func(n *node) (matchKey, bool) {
		return prevKey(n, false), n.id == 0 && !n.kind.container()
	})
	for i := range d.cur {
		n := &d.cur[i]
		if n.slot != unmatched || n.id != 0 || n.kind.container() ||
			(n.parent >= 0 && d.cur[n.parent].slot == unmatched) {
			continue
		}
		if j, ok := d.claim(curKey(n, false)); ok {
			n.slot = d.prev[j].slot
		}
	}

	// Remove what is gone, children before parents, then create and update in
	// order, parents before children.
	//
	// A view that has an exit animation lingers on screen while that plays,
	// along with what is in it, and with the window it is in if that goes too.
	// But when some other container goes, what is in it just goes with it. The
	// slots are free at once: from here on only the native side knows of them.
	d.linger = append(d.linger[:0], make([]int32, len(d.prev))...)
	gone := func(i int32) bool { return i >= 0 && !d.claimed[i] }
	for i := len(d.prev) - 1; i >= 0; i-- {
		n := &d.prev[i]
		if d.claimed[i] {
			continue
		}
		if n.x != nil && n.x.motion.exit != 0 {
			d.linger[i] = max(d.linger[i], n.x.motion.ms)
		}
		if gone(n.parent) && d.prev[n.parent].kind == Group {
			d.linger[n.parent] = max(d.linger[n.parent], d.linger[i])
		}
	}
	for i := range d.prev {
		if p := d.prev[i].parent; gone(int32(i)) && gone(p) && d.linger[p] == 0 {
			d.linger[i] = 0
		}
	}
	for i := len(d.prev) - 1; i >= 0; i-- {
		if d.claimed[i] {
			continue
		}
		s, p := d.prev[i].slot, d.prev[i].parent
		switch {
		case d.linger[i] > 0:
			d.word(opExit | uint32(s)<<8)
			d.word(uint32(d.linger[i]))
		case gone(p) && d.linger[p] > 0:
			d.word(opForget | uint32(s)<<8)
		default:
			d.word(opRemove | uint32(s)<<8)
		}
		d.free = append(d.free, s)
		d.slots[s] = -1
	}
	for i := range d.cur {
		n := &d.cur[i]
		if n.slot != unmatched {
			d.update(&d.prev[d.slots[n.slot]], n)
			continue
		}
		n.slot = d.alloc()
		d.word(opCreate | uint32(n.slot)<<8)
		d.word(uint32(n.kind) | uint32(slotOf(d.cur, n.parent))<<8)
		d.props(n, kindProps[n.kind])
	}
	d.reorder()
	d.byKey.forget() // do not keep last frame's strings alive
}

// slotOf returns the slot of node i of nodes, or 0 (the surface) for -1.
func slotOf(nodes []node, i int32) int32 {
	if i < 0 {
		return 0
	}
	return nodes[i].slot
}

// index fills byKey with the unclaimed previous nodes that key accepts. Nodes
// with equal keys are chained in order.
func (d *Differ) index(key func(*node) (matchKey, bool)) {
	t := &d.byKey
	t.reset(len(d.prev))
	d.chain = append(d.chain[:0], make([]int32, len(d.prev))...)
	for i := len(d.prev) - 1; i >= 0; i-- {
		if d.claimed[i] {
			continue
		}
		k, ok := key(&d.prev[i])
		if !ok {
			continue
		}
		e := t.find(k, true)
		d.chain[i] = e.head // -1 if it is new
		e.head = int32(i)
	}
}

// claim takes the first unclaimed previous node with key k.
func (d *Differ) claim(k matchKey) (int32, bool) {
	e := d.byKey.find(k, false)
	if e == nil || e.head < 0 {
		return 0, false
	}
	i := e.head
	d.claimed[i] = true
	e.head = d.chain[i]
	return i, true
}

// keyTable is a hash table from matchKeys to the first of a chain of nodes,
// kept in slices that are reused from frame to frame. Each key is hashed
// once per lookup, and its text, if any, only then.
type keyTable struct {
	entries []keyEntry // a power of two of them
	seed    maphash.Seed
	seeded  bool
}

type keyEntry struct {
	key  matchKey
	hash uint64
	head int32 // the first unclaimed node with the key, or -1 if none is left
	used bool
}

// reset empties the table, making room for n keys.
func (t *keyTable) reset(n int) {
	if !t.seeded {
		t.seed, t.seeded = maphash.MakeSeed(), true
	}
	size := 16
	for size < n*2 {
		size *= 2
	}
	if len(t.entries) < size {
		t.entries = make([]keyEntry, size)
		return
	}
	clear(t.entries)
}

// forget lets go of the keys' strings.
func (t *keyTable) forget() { clear(t.entries) }

// find returns k's entry, adding it with no nodes if add is set, or nil.
func (t *keyTable) find(k matchKey, add bool) *keyEntry {
	h := uint64(uint32(k.parent))<<32 | uint64(k.id)
	h ^= uint64(k.kind) << 59
	if k.text != "" {
		h ^= maphash.String(t.seed, k.text)
	}
	h *= 0x9e3779b97f4a7c15
	h ^= h >> 29
	mask := len(t.entries) - 1
	for i := int(h) & mask; ; i = (i + 1) & mask {
		e := &t.entries[i]
		if !e.used {
			if !add {
				return nil
			}
			*e = keyEntry{key: k, hash: h, head: -1, used: true}
			return e
		}
		if e.hash == h && e.key == k {
			return e
		}
	}
}

// alloc returns an unused slot.
func (d *Differ) alloc() int32 {
	if n := len(d.free); n > 0 {
		s := d.free[n-1]
		d.free = d.free[:n-1]
		return s
	}
	d.slots = append(d.slots, -1)
	return int32(len(d.slots) - 1)
}

// update encodes the properties in which n differs from old.
func (d *Differ) update(old, n *node) {
	if sameNode(old, n) {
		return // the usual case, found faster by comparing all at once
	}
	var m uint32
	if old.rect != n.rect {
		m |= propFrame
	}
	if old.clip != n.clip {
		m |= propClip
	}
	if old.text != n.text {
		m |= propText
	}
	if old.font != n.font {
		m |= propFont
	}
	if old.ink != n.ink {
		m |= propInk
	}
	if old.radius != n.radius {
		m |= propRadius
	}
	if old.state != n.state {
		m |= propState
	}
	if old.icon != n.icon {
		m |= propIcon
	}
	if old.x != nil {
		if old.x.fill != n.x.fill {
			m |= propFill
		}
		if old.x.content != n.x.content {
			m |= propContent
		}
		if old.x.scroll != n.x.scroll {
			m |= propScroll
		}
		if old.x.pad != n.x.pad {
			m |= propPad
		}
		if old.x.hint != n.x.hint {
			m |= propHint
		}
		if old.x.traits != n.x.traits {
			m |= propTraits
		}
		if old.x.accent != n.x.accent {
			m |= propAccent
		}
		if old.x.shadow != n.x.shadow {
			m |= propShadow
		}
		if old.x.pose != n.x.pose {
			m |= propPose
		}
		if old.x.touch != n.x.touch {
			m |= propTouch
		}
		if old.x.value != n.x.value {
			m |= propValue
		}
		if old.x.image != n.x.image {
			m |= propImage
		}
		if old.x.motion != n.x.motion {
			m |= propMotion
		}
	}
	if m != 0 {
		d.props(n, m)
	}
}

// ---- encoding -----------------------------------------------------------------------

func (d *Differ) word(v uint32) { d.out = binary.LittleEndian.AppendUint32(d.out, v) }

func (d *Differ) color(c microui.Color) {
	d.word(uint32(c.A)<<24 | uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B))
}

func (d *Differ) float(f float32) { d.word(math.Float32bits(f)) }

func (d *Differ) str(s string) {
	d.word(uint32(len(s)))
	d.out = append(d.out, s...)
	for len(d.out)%4 != 0 {
		d.out = append(d.out, 0)
	}
}

func (d *Differ) vec(v microui.Vec2) {
	d.word(uint32(int32(v.X)))
	d.word(uint32(int32(v.Y)))
}

// props encodes the properties of n in mask m.
func (d *Differ) props(n *node, m uint32) {
	d.word(opProps | uint32(n.slot)<<8)
	d.word(m)
	if m&propFrame != 0 {
		d.vec(microui.Vec2{X: n.rect.X, Y: n.rect.Y})
		d.vec(microui.Vec2{X: n.rect.W, Y: n.rect.H})
	}
	if m&propClip != 0 {
		d.word(uint32(n.clip.l))
		d.word(uint32(n.clip.t))
		d.word(uint32(n.clip.r))
		d.word(uint32(n.clip.b))
	}
	if m&propText != 0 {
		d.str(n.text)
	}
	if m&propFont != 0 {
		d.word(uint32(n.font))
	}
	if m&propInk != 0 {
		d.color(n.ink)
	}
	if m&propFill != 0 {
		d.color(n.x.fill.rest)
		d.color(n.x.fill.hover)
		d.color(n.x.fill.press)
		d.color(n.x.fill.border)
	}
	if m&propRadius != 0 {
		d.word(uint32(n.radius))
	}
	if m&propState != 0 {
		d.word(n.state)
	}
	if m&propIcon != 0 {
		d.word(uint32(n.icon))
	}
	if m&propContent != 0 {
		d.vec(n.x.content)
	}
	if m&propScroll != 0 {
		d.vec(n.x.scroll)
	}
	if m&propPad != 0 {
		d.word(uint32(n.x.pad))
	}
	if m&propHint != 0 {
		d.str(n.x.hint)
	}
	if m&propTraits != 0 {
		d.word(n.x.traits)
	}
	if m&propAccent != 0 {
		d.color(n.x.accent.caret)
		d.color(n.x.accent.selection)
	}
	if m&propShadow != 0 {
		d.word(uint32(n.x.shadow))
	}
	if m&propPose != 0 {
		d.float(1 - n.x.pose.fade)
		d.float(n.x.pose.scale)
		d.float(n.x.pose.turn)
		d.vec(n.x.pose.offset)
	}
	if m&propMotion != 0 {
		w := uint32(n.x.motion.enter) | uint32(n.x.motion.exit)<<8 | uint32(n.x.motion.curve)<<16
		if n.x.motion.change {
			w |= 1 << 24
		}
		d.word(w)
		d.word(uint32(n.x.motion.ms))
	}
	if m&propImage != 0 {
		d.word(uint32(n.x.image.id))
		d.word(uint32(n.x.image.fit))
		d.str(n.x.image.url)
	}
	if m&propValue != 0 {
		d.float(n.x.value)
	}
	if m&propTouch != 0 {
		d.word(uint32(n.x.touch.revealRight))
		d.word(uint32(n.x.touch.revealLeft))
		d.word(uint32(n.x.touch.handle))
	}
}

// ---- sibling order ------------------------------------------------------------------

// orderScratch is reorder's working memory.
type orderScratch struct {
	items []orderItem
	tails []int32 // tails[k] ends the best increasing run of length k+1
	back  []int32 // predecessor in its run
	keep  []bool
}

// orderItem is a node, where its native view now sits among its siblings, and
// where it should.
type orderItem struct {
	parent int32 // slot
	want   int32 // index in cur
	have   int64
}

// reorder encodes the moves that put every sibling list in order, touching as
// few views as possible: those on a longest increasing run stay put.
func (d *Differ) reorder() {
	s := &d.order
	s.items = s.items[:0]
	for i := range d.cur {
		n := &d.cur[i]
		// Surviving views kept their order; created ones were appended in order.
		have := int64(len(d.prev)) + int64(i)
		if j := d.slots[n.slot]; j >= 0 {
			have = int64(j)
		}
		s.items = append(s.items, orderItem{slotOf(d.cur, n.parent), int32(i), have})
	}
	slices.SortFunc(s.items, func(a, b orderItem) int {
		if a.parent != b.parent {
			return int(a.parent - b.parent)
		}
		return int(a.want - b.want)
	})
	for lo := 0; lo < len(s.items); {
		hi := lo + 1
		sorted := true
		for hi < len(s.items) && s.items[hi].parent == s.items[lo].parent {
			sorted = sorted && s.items[hi].have > s.items[hi-1].have
			hi++
		}
		if !sorted {
			d.reorderSiblings(s.items[lo:hi])
		}
		lo = hi
	}
}

func (d *Differ) reorderSiblings(items []orderItem) {
	s := &d.order
	s.tails = s.tails[:0]
	s.back = append(s.back[:0], make([]int32, len(items))...)
	s.keep = append(s.keep[:0], make([]bool, len(items))...)
	for i := range items {
		k, _ := slices.BinarySearchFunc(s.tails, items[i].have, func(t int32, have int64) int {
			return int(items[t].have - have)
		})
		s.back[i] = -1
		if k > 0 {
			s.back[i] = s.tails[k-1]
		}
		if k == len(s.tails) {
			s.tails = append(s.tails, int32(i))
		} else {
			s.tails[k] = int32(i)
		}
	}
	for i := s.tails[len(s.tails)-1]; i >= 0; i = s.back[i] {
		s.keep[i] = true
	}
	// Back to front, so the sibling each view goes before is already in place.
	before := uint32(0)
	for i := len(items) - 1; i >= 0; i-- {
		slot := uint32(d.cur[items[i].want].slot)
		if !s.keep[i] {
			d.word(opMove | slot<<8)
			d.word(before)
		}
		before = slot
	}
}
