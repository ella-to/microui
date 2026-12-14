package scene

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"testing"
	"time"

	"ella.to/microui"
)

// view is a native view in a model of the native side.
type view struct {
	node
	parent    *view
	children  []*view
	forgotten bool
}

// model applies batches the way the native code does, and fails the test on
// anything native code could not do.
type model struct {
	t      *testing.T
	views  map[uint32]*view
	root   *view
	bg     uint32
	ops    map[uint32]int // how many of each operation
	exited []*view        // by the last batch
}

func newModel(t *testing.T) *model {
	root := &view{}
	return &model{t: t, root: root, views: map[uint32]*view{0: root}, ops: map[uint32]int{}}
}

func (m *model) get(slot uint32) *view {
	v := m.views[slot]
	if v == nil {
		m.t.Fatalf("no view in slot %d", slot)
	}
	return v
}

func (v *view) detach() {
	for i, c := range v.parent.children {
		if c == v {
			v.parent.children = append(v.parent.children[:i:i], v.parent.children[i+1:]...)
			return
		}
	}
}

func (m *model) apply(b []byte) {
	u32 := func() uint32 {
		v := binary.LittleEndian.Uint32(b)
		b = b[4:]
		return v
	}
	i := func() int { return int(int32(u32())) }
	col := func() microui.Color {
		c := u32()
		return microui.Color{A: uint8(c >> 24), R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c)}
	}
	str := func() string {
		n := i()
		s := string(b[:n])
		b = b[(n+3)&^3:]
		return s
	}
	clear(m.ops)
	m.exited = nil
	for len(b) > 0 {
		w := u32()
		slot := w >> 8
		m.ops[w&255]++
		switch w & 255 {
		case opCreate:
			k := u32()
			if m.views[slot] != nil {
				m.t.Fatalf("slot %d created twice", slot)
			}
			v := &view{parent: m.get(k >> 8)}
			v.kind = Kind(k & 255)
			if v.kind.hasExtra() {
				v.x = &extra{}
			}
			v.slot = int32(slot)
			v.parent.children = append(v.parent.children, v)
			m.views[slot] = v
		case opRemove:
			v := m.get(slot)
			if len(v.children) != 0 {
				m.t.Fatalf("slot %d removed before its children", slot)
			}
			v.detach()
			delete(m.views, slot)
		case opForget:
			m.get(slot).forgotten = true
			delete(m.views, slot)
		case opExit:
			v := m.get(slot)
			if ms := i(); ms <= 0 {
				m.t.Fatalf("slot %d exits in %d ms", slot, ms)
			}
			v.forgotten = true
			v.detach() // if into a fading ghost of itself
			delete(m.views, slot)
			m.exited = append(m.exited, v)
		case opMove:
			v, before := m.get(slot), u32()
			v.detach()
			at := len(v.parent.children)
			if before != 0 {
				b := m.get(before)
				if b.parent != v.parent {
					m.t.Fatal("moved before a view that is not a sibling")
				}
				for j, c := range v.parent.children {
					if c == b {
						at = j
					}
				}
			}
			s := append([]*view{}, v.parent.children[:at]...)
			v.parent.children = append(append(s, v), v.parent.children[at:]...)
		case opProps:
			v, mask := m.get(slot), u32()
			if mask&^kindProps[v.kind] != 0 {
				m.t.Fatalf("kind %d got properties %b", v.kind, mask)
			}
			if mask&propFrame != 0 {
				v.rect = microui.Rect{X: i(), Y: i(), W: i(), H: i()}
			}
			if mask&propClip != 0 {
				v.clip = edges{int32(i()), int32(i()), int32(i()), int32(i())}
			}
			if mask&propText != 0 {
				v.text = str()
			}
			if mask&propFont != 0 {
				v.font = int32(i())
			}
			if mask&propInk != 0 {
				v.ink = col()
			}
			if mask&propFill != 0 {
				v.x.fill = fill{col(), col(), col(), col()}
			}
			if mask&propRadius != 0 {
				v.radius = int32(i())
			}
			if mask&propState != 0 {
				v.state = u32()
			}
			if mask&propIcon != 0 {
				v.icon = int32(i())
			}
			if mask&propContent != 0 {
				v.x.content = microui.Vec2{X: i(), Y: i()}
			}
			if mask&propScroll != 0 {
				v.x.scroll = microui.Vec2{X: i(), Y: i()}
			}
			if mask&propPad != 0 {
				v.x.pad = int32(i())
			}
			if mask&propHint != 0 {
				v.x.hint = str()
			}
			if mask&propTraits != 0 {
				v.x.traits = u32()
			}
			if mask&propAccent != 0 {
				v.x.accent = accent{col(), col()}
			}
			f32 := func() float32 { return math.Float32frombits(u32()) }
			if mask&propShadow != 0 {
				v.x.shadow = int32(i())
			}
			if mask&propPose != 0 {
				v.x.pose = pose{fade: 1 - f32(), scale: f32(), turn: f32(), offset: microui.Vec2{X: i(), Y: i()}}
			}
			if mask&propMotion != 0 {
				w := u32()
				v.x.motion = motion{microui.Effect(w), microui.Effect(w >> 8), microui.Curve(w >> 16), w>>24 != 0, int32(u32())}
			}
			if mask&propImage != 0 {
				v.x.image = image{int32(i()), "", microui.Fit(u32())}
				v.x.image.url = str()
			}
			if mask&propValue != 0 {
				v.x.value = f32()
			}
			if mask&propTouch != 0 {
				v.x.touch = touch{int32(i()), int32(i()), int32(i())}
			}
		case opBackground:
			m.bg = u32()
		default:
			m.t.Fatalf("bad opcode %d", w&255)
		}
	}
}

// describe prints a tree for comparison.
func describe(n *node, depth int) string {
	c := *n
	c.slot, c.parent, c.id, c.x = 0, 0, 0, nil
	x := ""
	if n.x != nil {
		x = fmt.Sprintf(" %+v", *n.x)
	}
	return fmt.Sprintf("%*s%+v%s\n", depth*2, "", c, x)
}

func (m *model) String() string {
	s := ""
	var walk func(v *view, depth int)
	walk = func(v *view, depth int) {
		for _, c := range v.children {
			s += describe(&c.node, depth)
			walk(c, depth+1)
		}
	}
	walk(m.root, 0)
	return s
}

// wanted prints the frame a Differ last committed.
func wanted(d *Differ) string {
	s := ""
	depth := make([]int, len(d.prev))
	for i := range d.prev {
		n := &d.prev[i]
		if n.parent >= 0 {
			depth[i] = depth[n.parent] + 1
		}
		s += describe(n, depth[i])
	}
	return s
}

func commit(t *testing.T, d *Differ, m *model) {
	t.Helper()
	m.apply(d.Commit())
	// Everything forgotten must be going away, or it would be there forever.
	var check func(v *view, exiting bool)
	check = func(v *view, exiting bool) {
		if v.forgotten != exiting {
			t.Fatalf("slot %d: forgotten is %v, exiting is %v", v.slot, v.forgotten, exiting)
		}
		for _, c := range v.children {
			check(c, exiting)
		}
	}
	for _, c := range m.root.children {
		check(c, false)
	}
	for _, v := range m.exited {
		check(v, true)
	}
	if got, want := m.String(), wanted(d); got != want {
		t.Fatalf("native side has\n%s\nwant\n%s", got, want)
	}
}

func row(i int) microui.Rect { return microui.Rect{X: 5, Y: i * 20, W: 100, H: 16} }

var white = microui.Hex(0xffffff)

// TestRandomFrames checks that whatever a frame follows, applying its batch
// yields exactly that frame: same views, order, nesting and properties.
func TestRandomFrames(t *testing.T) {
	for seed := range uint64(300) {
		rng := rand.New(rand.NewPCG(seed, 1))
		var d Differ
		m := newModel(t)
		var build func(depth int)
		build = func(depth int) {
			for range rng.IntN(6) {
				r := microui.Rect{X: rng.IntN(50), Y: rng.IntN(50), W: 1 + rng.IntN(50), H: 1 + rng.IntN(50)}
				w := microui.Widget{ID: microui.ID(1 + rng.IntN(5)), Rect: r, Text: strconv.Itoa(rng.IntN(4))}
				if rng.IntN(5) == 0 {
					d.SetClip(microui.Rect{X: rng.IntN(60), Y: rng.IntN(60), W: rng.IntN(60), H: rng.IntN(60)})
				}
				switch k := rng.IntN(9); {
				case k < 3 && depth < 4:
					w.Kind = microui.WidgetKind(k) // group, clip, scroll
					if rng.IntN(2) == 0 {
						w.Kind = microui.WidgetView
						w.View.Scale = float32(rng.IntN(3)) / 2
						w.View.Offset.X = rng.IntN(2)
						w.View.Motion.Exit = microui.Effect(rng.IntN(2))
						w.View.Pressable = rng.IntN(2) == 0
						w.View.Reveal[rng.IntN(2)] = rng.IntN(2)
						w.View.DragHandle = rng.IntN(2)
						w.Shift.Y = rng.IntN(3)
					}
					w.Content = microui.Vec2{X: rng.IntN(3), Y: rng.IntN(3)}
					w.Scroll = microui.Vec2{X: rng.IntN(2), Y: rng.IntN(2)}
					d.Open(&w)
					build(depth + 1)
					d.Close()
				case k == 3:
					w.Loading = rng.IntN(2) == 0
					w.Kind = microui.WidgetButton
					d.Control(&w, int32(rng.IntN(2)))
				case k == 8:
					w.Image = microui.ImageURL([]string{"a", "bcd"}[rng.IntN(2)])
					w.Fit = microui.Fit(rng.IntN(2))
					w.Radius = rng.IntN(2)
					w.Zoom = rng.IntN(2) == 0
					d.Image(&w)
				case k == 7:
					w.Kind = []microui.WidgetKind{microui.WidgetTextbox, microui.WidgetTextarea, microui.WidgetSlider, microui.WidgetDate}[rng.IntN(4)]
					w.Value = float32(rng.IntN(3))
					w.Focused = rng.IntN(2) == 0
					w.Field.Hint = []string{"", "hint", "é"}[rng.IntN(3)]
					w.Field.Keyboard = microui.Keyboard(rng.IntN(3))
					w.Field.ReadOnly = rng.IntN(2) == 0
					w.Accent.R = uint8(rng.IntN(2))
					w.Padding = rng.IntN(2)
					d.Control(&w, int32(rng.IntN(2)))
				case k == 4:
					d.Box(r, microui.Color{A: uint8(rng.IntN(3))})
				case k == 5:
					d.Icon(microui.IconCheck, r, white)
				default:
					// Every length of padding, and multi-byte text.
					d.Text([]string{"a", "bc", "def", "ghij", "é…👋", ""}[rng.IntN(6)], 1, r, white)
				}
			}
		}
		for range 30 {
			d.Begin(microui.Color{A: uint8(rng.IntN(2))})
			build(0)
			commit(t, &d, m)
			if rng.IntN(10) == 0 { // the native side starts over
				d.Reset()
				m = newModel(t)
			}
		}
	}
}

func TestIdenticalFrameIsFree(t *testing.T) {
	var d Differ
	m := newModel(t)
	for i := range 3 {
		d.Begin(white)
		for j := range 10 {
			d.Text("row "+strconv.Itoa(j), 1, row(j), white)
		}
		if i == 0 {
			commit(t, &d, m)
		} else if ops := d.Commit(); ops != nil {
			t.Fatalf("frame %d sent %d bytes, want none", i, len(ops))
		}
	}
}

func TestOneChangeIsOneOperation(t *testing.T) {
	var d Differ
	m := newModel(t)
	for _, text := range []string{"clicks: 1", "clicks: 2"} {
		d.Begin(white)
		for j := range 10 {
			d.Text("row "+strconv.Itoa(j), 1, row(j), white)
		}
		d.Text(text, 1, row(11), white)
		commit(t, &d, m)
	}
	if len(m.ops) != 1 || m.ops[opProps] != 1 {
		t.Fatalf("operations %v, want a single opProps", m.ops)
	}
}

// TestScrolledRowsKeepTheirViews checks that rows scrolling by only touch the
// ones entering and leaving, even when as many leave as enter.
func TestScrolledRowsKeepTheirViews(t *testing.T) {
	var d Differ
	m := newModel(t)
	for first := range 3 {
		d.Begin(white)
		for j := first; j < first+30; j++ {
			d.Text("row "+strconv.Itoa(j), 1, row(j), white)
		}
		commit(t, &d, m)
	}
	if n := m.ops[opProps] + m.ops[opCreate] + m.ops[opRemove] + m.ops[opMove]; n > 4 {
		t.Fatalf("scrolling one row took operations %v", m.ops)
	}
}

func TestReorderMovesFewViews(t *testing.T) {
	var d Differ
	m := newModel(t)
	frame := func(ids ...int) {
		d.Begin(white)
		for _, id := range ids {
			d.Control(&microui.Widget{Kind: microui.WidgetButton, ID: microui.ID(id), Rect: row(id)}, 1)
		}
		commit(t, &d, m)
	}
	frame(1, 2, 3, 4, 5, 6)
	frame(2, 3, 4, 5, 6, 1)
	if m.ops[opMove] != 1 {
		t.Fatalf("first to last took %d moves, want 1", m.ops[opMove])
	}
	frame(1, 2, 3, 4, 5, 6)
	if m.ops[opMove] != 1 {
		t.Fatalf("last to first took %d moves, want 1", m.ops[opMove])
	}
	frame(1, 2, 3, 7, 4, 5, 6)
	if m.ops[opMove] != 1 || m.ops[opCreate] != 1 {
		t.Fatalf("inserting took %v, want one create and one move", m.ops)
	}
	frame(1, 3, 7, 4, 5, 6)
	if m.ops[opMove] != 0 {
		t.Fatalf("removing took %v, want no moves", m.ops)
	}
}

func TestEvents(t *testing.T) {
	var d Differ
	m := newModel(t)
	frame := func(scroll int, button bool) {
		d.Begin(white)
		d.Open(&microui.Widget{Kind: microui.WidgetScroll, ID: 7, Scroll: microui.Vec2{Y: scroll}})
		if button {
			d.Control(&microui.Widget{ID: 9}, 1)
		}
		d.Close()
		commit(t, &d, m)
	}
	frame(0, true)
	list, button := int32(1), int32(2)
	if id, ok := d.Lookup(button); !ok || id != 9 {
		t.Fatalf("Lookup(button) = %v, %v", id, ok)
	}
	// The user scrolls; the program adopts it: nothing to send back.
	d.NoteScroll(list, 0, 50)
	d.Begin(white)
	d.Open(&microui.Widget{Kind: microui.WidgetScroll, ID: 7, Scroll: microui.Vec2{Y: 50}})
	d.Control(&microui.Widget{ID: 9}, 1)
	d.Close()
	if ops := d.Commit(); ops != nil {
		t.Fatal("a user's scroll was sent back")
	}
	// The program scrolls.
	frame(10, true)
	if m.ops[opProps] != 1 {
		t.Fatalf("a program's scroll took %v", m.ops)
	}
	frame(10, false)
	if _, ok := d.Lookup(button); ok {
		t.Fatal("found a removed view")
	}
	for _, slot := range []int32{-1, 0, 99} {
		if _, ok := d.Lookup(slot); ok {
			t.Fatalf("found slot %d", slot)
		}
	}
}

func TestEditsAreNotEchoed(t *testing.T) {
	var d Differ
	m := newModel(t)
	frame := func(text string, focused bool) {
		d.Begin(white)
		d.Control(&microui.Widget{Kind: microui.WidgetTextbox, ID: 3, Text: text, Focused: focused}, 1)
		m.apply(d.Commit())
	}
	frame("", false)
	const field = int32(1)
	d.NoteFocus(field, true)
	d.NoteEdit(field, "a")
	if frame("a", true); len(m.ops) != 0 {
		t.Fatalf("what the user did was sent back: %v", m.ops)
	}
	// The program refuses an edit, then empties the field and takes focus.
	d.NoteEdit(field, "ab")
	if frame("a", true); m.ops[opProps] != 1 || m.views[uint32(field)].text != "a" {
		t.Fatalf("a refused edit was not undone: %v", m.ops)
	}
	if frame("", false); m.ops[opProps] != 1 || m.views[uint32(field)].state != 0 {
		t.Fatalf("clearing and leaving took %v", m.ops)
	}
}

// TestExit checks what goes with a view that exits, and what does not.
func TestExit(t *testing.T) {
	var d Differ
	m := newModel(t)
	leaving := microui.View{Motion: microui.Motion{Exit: microui.Fade, Duration: 100 * time.Millisecond}}
	frame := func(root, view, inner bool) {
		d.Begin(white)
		if root {
			d.Open(&microui.Widget{Kind: microui.WidgetGroup, ID: 1})
			if view {
				d.Open(&microui.Widget{Kind: microui.WidgetView, ID: 2, View: leaving})
				d.Text("in the view", 1, row(0), white)
				if inner {
					d.Open(&microui.Widget{Kind: microui.WidgetView, ID: 3, View: leaving})
					d.Text("further in", 1, row(0), white)
					d.Close()
				}
				d.Close()
			}
			d.Text("beside it", 1, row(1), white)
			d.Close()
		}
		commit(t, &d, m)
	}
	ops := func(exit, forget, remove int) {
		t.Helper()
		if m.ops[opExit] != exit || m.ops[opForget] != forget || m.ops[opRemove] != remove {
			t.Fatalf("%d exits, %d forgotten, %d removed; want %d, %d, %d",
				m.ops[opExit], m.ops[opForget], m.ops[opRemove], exit, forget, remove)
		}
	}
	frame(true, true, true)
	frame(true, false, false) // both views, and both texts in them
	ops(2, 2, 0)
	frame(true, true, true)
	frame(true, true, false)
	ops(1, 1, 0)
	frame(false, false, false) // the window goes too, but waits for the view in it
	ops(2, 2, 0)
	frame(true, false, false)
	frame(false, false, false)
	ops(0, 0, 2) // with nothing to wait for, it goes at once

	// A page that goes does not wait for a card somewhere in it.
	page := func(on bool) {
		d.Begin(white)
		d.Open(&microui.Widget{Kind: microui.WidgetGroup, ID: 1})
		if on {
			d.Open(&microui.Widget{Kind: microui.WidgetScroll, ID: 2})
			d.Open(&microui.Widget{Kind: microui.WidgetView, ID: 3, View: leaving})
			d.Text("card", 1, row(0), white)
			d.Close()
			d.Close()
		}
		d.Close()
		commit(t, &d, m)
	}
	page(true)
	page(false)
	ops(0, 0, 3)
}

func TestClip(t *testing.T) {
	var d Differ
	d.Begin(white)
	d.SetClip(microui.Rect{X: 10, Y: 10, W: 50, H: 50})
	d.Text("partly", 1, microui.Rect{X: 5, Y: 5, W: 100, H: 10}, white)
	d.Text("outside", 1, microui.Rect{X: 100, Y: 100, W: 10, H: 10}, white)
	d.SetClip(microui.Rect{W: 1 << 24, H: 1 << 24})
	d.Text("whole", 1, microui.Rect{X: 5, Y: 5, W: 100, H: 10}, white)
	d.Commit()
	if len(d.prev) != 2 {
		t.Fatalf("%d nodes, want 2", len(d.prev))
	}
	if got, want := d.prev[0].clip, (edges{5, 5, 45, 0}); got != want {
		t.Fatalf("clip %v, want %v", got, want)
	}
	if got := d.prev[1].clip; got != (edges{}) {
		t.Fatalf("clip %v, want none", got)
	}
}

// benchFrame builds a screenful: 100 rows of a label and a button.
func benchFrame(d *Differ, labels []string, first int) {
	d.Begin(white)
	d.Open(&microui.Widget{Kind: microui.WidgetScroll, ID: 1, Rect: microui.Rect{W: 400, H: 800}})
	for i := first; i < first+100; i++ {
		d.Text(labels[i], 1, row(i), white)
		d.Control(&microui.Widget{Kind: microui.WidgetButton, ID: microui.ID(i + 2), Text: "Open", Rect: row(i)}, 1)
	}
	d.Close()
}

func benchLabels() []string {
	s := make([]string, 1000)
	for i := range s {
		s[i] = "row " + strconv.Itoa(i)
	}
	return s
}

func BenchmarkIdle(b *testing.B) {
	var d Differ
	labels := benchLabels()
	b.ReportAllocs()
	for b.Loop() {
		benchFrame(&d, labels, 0)
		d.Commit()
	}
}

func BenchmarkScroll(b *testing.B) {
	var d Differ
	labels := benchLabels()
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		benchFrame(&d, labels, i%800)
		d.Commit()
		i++
	}
}

// BenchmarkAppear is a screenful to which something is added at the end
// every other frame, as a toast comes and goes.
func BenchmarkAppear(b *testing.B) {
	var d Differ
	labels := benchLabels()
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		benchFrame(&d, labels, 0)
		if i%2 == 0 {
			d.Text("Saved", 1, microui.Rect{X: 5, Y: 700, W: 100, H: 16}, white)
		}
		d.Commit()
		i++
	}
}

// BenchmarkViews is a screenful of 100 views, each with a line of text in it,
// nothing changing.
func BenchmarkViews(b *testing.B) {
	var d Differ
	labels := benchLabels()
	b.ReportAllocs()
	for b.Loop() {
		d.Begin(white)
		d.Open(&microui.Widget{Kind: microui.WidgetScroll, ID: 1, Rect: microui.Rect{W: 400, H: 800}})
		for i := range 100 {
			d.Open(&microui.Widget{Kind: microui.WidgetView, ID: microui.ID(i + 2), Rect: row(i),
				View: microui.View{Fill: white, Radius: 8, Pressable: true, Motion: microui.Motion{Change: true}}})
			d.Text(labels[i], 1, row(i), white)
			d.Close()
		}
		d.Close()
		d.Commit()
	}
}
