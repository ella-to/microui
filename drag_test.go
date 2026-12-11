package microui

import (
	"slices"
	"strings"
	"testing"
)

func TestDragAndDrop(t *testing.T) {
	c := overlayCtx()
	var id ID
	var res Result
	var dropped []string
	over := false
	from, to := Rect{X: 0, Y: 100, W: 50, H: 50}, Rect{X: 200, Y: 100, W: 100, H: 100}
	show := true
	frame := func() {
		screen(c, func() {
			over = c.DragOver(to) // the target comes before what is dropped on it
			if data, ok := c.DropOn(to); ok {
				dropped = append(dropped, data.(string))
			}
			if _, ok := c.DropOn(to); ok {
				t.Error("one drop happened twice in a frame")
			}
			if show {
				c.LayoutSetNext(from, false)
				res = c.BeginView("card", View{Drag: DragHold, DragData: "ace"})
				c.EndView()
				id = c.LastID()
			}
		})
	}
	frame()
	if _, ok := c.Dragging(); ok || res.Dragged() {
		t.Fatal("dragging from the start")
	}
	drag := func(p DragPhase, x, y int) {
		c.InputDrag(id, p, x, y)
		frame()
	}
	drag(DragStart, 20, 120)
	if data, ok := c.Dragging(); !ok || data != "ace" || !res.Dragged() || over {
		t.Fatalf("picked up %v, %v", data, ok)
	}
	drag(DragMove, 250, 150)
	if !over {
		t.Fatal("not over the target")
	}
	drag(DragEnd, 251, 151)
	if !slices.Equal(dropped, []string{"ace"}) {
		t.Fatalf("dropped %q", dropped)
	}
	frame()
	if _, ok := c.Dragging(); ok || len(dropped) != 1 || over {
		t.Fatal("the drag did not end")
	}

	drag(DragStart, 20, 120) // dropped elsewhere
	drag(DragEnd, 20, 400)
	drag(DragStart, 20, 120) // interrupted
	drag(DragMove, 250, 150)
	drag(DragCancel, 250, 150)
	drag(DragStart, 20, 120) // gone while being dragged
	drag(DragMove, 250, 150)
	show = false
	frame()
	if _, ok := c.Dragging(); ok || len(dropped) != 1 {
		t.Fatalf("dropped %q; still dragging: %v", dropped, ok)
	}
	c.InputDrag(id, DragEnd, 250, 150) // late news
	frame()
	if len(dropped) != 1 {
		t.Fatal("something that is gone was dropped")
	}
}

type todoList struct {
	items   []string
	changes int
	at      map[string]Rect
	ids     map[string]ID
}

func (x *todoList) ui(c *Context) {
	x.at, x.ids = map[string]Rect{}, map[string]ID{}
	if c.Reorder(&x.items, 40, func(s *string) string { return *s }, func(i int, s *string) {
		if x.items[i] != *s {
			panic("wrong item")
		}
		x.at[*s] = c.LayoutNext()
		x.ids[*s] = c.idStack[len(c.idStack)-1]
	}).Changed() {
		x.changes++
	}
}

func (x *todoList) String() string { return strings.Join(x.items, "") }

func TestReorder(t *testing.T) {
	c := overlayCtx() // rows are 50 apart, from 60 down
	x := &todoList{items: strings.Split("abcdef", "")}
	frame := func() { screen(c, func() { x.ui(c) }) }
	frame()
	if r := x.at["b"]; r.Y != 110 || r.H != 40 {
		t.Fatalf("the second row is at %v", r)
	}
	id := x.ids["b"]
	drag := func(p DragPhase, y int, want string, changes int) {
		t.Helper()
		c.InputDrag(id, p, 100, y)
		frame()
		if x.String() != want || x.changes != changes {
			t.Fatalf("dragged to %d: %s with %d changes; want %s, %d", y, x, x.changes, want, changes)
		}
	}
	drag(DragStart, 120, "abcdef", 0)
	drag(DragMove, 170, "acbdef", 0)
	drag(DragMove, 340, "acdefb", 0)
	if x.ids["b"] != id {
		t.Fatal("a row's identity changed as it moved")
	}
	drag(DragMove, 5000, "acdefb", 0)
	drag(DragMove, -50, "bacdef", 0)
	drag(DragEnd, 70, "bacdef", 1)
	frame()
	drag(DragStart, 70, "bacdef", 1)
	drag(DragEnd, 70, "bacdef", 1) // put back where it was: no change
	frame()

	// The list can change meanwhile.
	drag(DragStart, 70, "bacdef", 1)
	x.items = []string{"z"}
	frame()
	drag(DragMove, 200, "z", 1)
	x.items = nil
	frame()
}

func TestReorderDrawn(t *testing.T) {
	c := layoutCtx()
	x := &todoList{items: strings.Split("abc", "")}
	frame := func() { screen(c, func() { x.ui(c) }) }
	frame()
	mouse := func(y int) {
		c.InputMouseMove(20, y)
		frame()
		frame()
	}
	mouse(20)
	c.InputMouseDown(20, 20, MouseLeft)
	frame()
	mouse(70)
	mouse(120)
	c.InputMouseUp(20, 120, MouseLeft)
	frame()
	if x.String() != "bca" || x.changes != 1 {
		t.Fatalf("dragging with a mouse gave %s, %d changes", x, x.changes)
	}
	// A click is no drag.
	c.InputMouseDown(20, 120, MouseLeft)
	frame()
	c.InputMouseUp(20, 120, MouseLeft)
	frame()
	if x.changes != 1 {
		t.Fatal("a click rearranged the list")
	}
}

func TestReorderScrollsAtTheEdge(t *testing.T) {
	c := overlayCtx()
	x := &todoList{}
	for i := range 100 {
		x.items = append(x.items, string(rune('A'+i)))
	}
	var cnt *Container
	frame := func() {
		screen(c, func() {
			cnt = c.GetCurrentContainer()
			x.ui(c)
		})
	}
	frame()
	frame()
	id := x.ids["C"]
	c.InputDrag(id, DragStart, 100, 180)
	frame()
	if cnt.Scroll.Y != 0 {
		t.Fatal("scrolled for no reason")
	}
	c.InputDrag(id, DragMove, 100, 760)
	for range 20 {
		frame()
	}
	if cnt.Scroll.Y < 100 || !c.FrameRequested() {
		t.Fatalf("held at the bottom edge it scrolled by %d", cnt.Scroll.Y)
	}
	if i := slices.Index(x.items, "C"); i < 13 {
		t.Fatalf("the row is only at %d", i)
	}
	c.InputDrag(id, DragMove, 100, 55)
	for range 100 {
		frame()
	}
	if cnt.Scroll.Y != 0 || slices.Index(x.items, "C") != 0 {
		t.Fatalf("held at the top edge it is at %d, the row at %d", cnt.Scroll.Y, slices.Index(x.items, "C"))
	}
}

// mails is a list of rows that can be swiped.
type mails struct {
	names   []string
	chosen  []string
	pressed []string
}

func (x *mails) ui(c *Context) {
	c.LayoutRow([]int{-1}, 60)
	for _, n := range x.names {
		res, action := c.BeginSwipeRow(n,
			[]SwipeAction{{Label: "Read"}},
			[]SwipeAction{{Label: "Delete", Icon: IconTrash}, {Label: "Archive"}})
		c.Label(n)
		c.EndSwipeRow()
		if action != "" {
			x.chosen = append(x.chosen, action+" "+n)
		}
		if res.Submitted() {
			x.pressed = append(x.pressed, n)
		}
	}
}

// fronts returns the parts of the rows that move.
func fronts(c *Context) (got []*Widget) {
	for cmd := range c.Commands() {
		if w := c.WidgetOf(cmd); w != nil && cmd.Type == CommandWidgetBegin && w.View.Reveal != [2]int{} {
			got = append(got, w)
		}
	}
	return got
}

func TestSwipeRow(t *testing.T) {
	c := overlayCtx() // actions are 75 wide
	x := &mails{names: []string{"one", "two"}}
	frame := func() { screen(c, func() { x.ui(c) }) }
	frame()
	f := fronts(c)
	if len(f) != 2 || f[0].View.Reveal != [2]int{75, 150} || f[0].View.Swipe != SwipeLeft|SwipeRight {
		t.Fatalf("rows are %+v", f[0].View)
	}
	one, two := f[0].ID, f[1].ID
	shown := func(label string) bool { return slices.Contains(texts(c), label) }
	if shown("Delete") {
		t.Fatal("what is behind a row costs something when it is not seen")
	}

	// Swiped left a little, it stays aside.
	c.InputPull(one, PullLeft)
	frame()
	if !shown("Delete") || !shown("Archive") || shown("Read") {
		t.Fatalf("swiping left shows %q", texts(c))
	}
	c.InputPull(one, PullOpen)
	frame()
	if f := fronts(c); f[0].View.Offset.X != -150 || f[1].View.Offset.X != 0 {
		t.Fatalf("the rows are at %v and %v", f[0].View.Offset, f[1].View.Offset)
	}
	// Its actions work, and put it back.
	c.InputAction(labelledID(t, c, "Archive"))
	frame()
	frame()
	if !slices.Equal(x.chosen, []string{"Archive one"}) || fronts(c)[0].View.Offset.X != 0 {
		t.Fatalf("chose %q", x.chosen)
	}

	// Another row's being swiped puts it back; so does pressing any.
	c.InputPull(one, PullRight)
	c.InputPull(one, PullOpen)
	frame()
	if !shown("Read") || fronts(c)[0].View.Offset.X != 75 {
		t.Fatal("swiping right does not show the leading action")
	}
	c.InputPull(two, PullLeft)
	frame()
	if fronts(c)[0].View.Offset.X != 0 {
		t.Fatal("two rows are aside at once")
	}
	c.InputPull(two, PullOpen)
	frame()
	c.InputAction(one)
	frame()
	frame()
	if len(x.pressed) != 0 || fronts(c)[1].View.Offset.X != 0 {
		t.Fatalf("pressed %q rather than put the other row back", x.pressed)
	}
	c.InputAction(one)
	frame()
	if !slices.Equal(x.pressed, []string{"one"}) {
		t.Fatalf("pressed %q", x.pressed)
	}

	// All the way does the first action.
	x.chosen = nil
	c.InputPull(two, PullLeft)
	c.InputPull(two, PullArm)
	frame()
	c.InputGesture(two, ResSwipe(SwipeLeft))
	frame()
	if !slices.Equal(x.chosen, []string{"Delete two"}) {
		t.Fatalf("swiping all the way chose %q", x.chosen)
	}
	c.InputPull(two, PullRight)
	c.InputGesture(two, ResSwipe(SwipeRight))
	frame()
	if x.chosen[1] != "Read two" {
		t.Fatalf("and the other way %q", x.chosen)
	}

	// Scrolling puts a row back.
	c.InputPull(one, PullLeft)
	c.InputPull(one, PullOpen)
	frame()
	c.InputWidgetScroll(c.rootList[0].idForTest(c), 0, 5)
	frame()
	if fronts(c)[0].View.Offset.X != 0 {
		t.Fatal("scrolling left a row aside")
	}
}

func TestSwipeRowDrawn(t *testing.T) {
	c := layoutCtx()
	x := &mails{names: []string{"one"}}
	frame := func() { screen(c, func() { x.ui(c) }) }
	frame()
	if got := strings.Join(texts(c), " "); !strings.Contains(got, "Delete") || !strings.Contains(got, "Read") {
		t.Fatalf("without swiping there is no way to the actions: %q", got)
	}
}

func TestRowsOfListsDoNotAllocate(t *testing.T) {
	c := overlayCtx()
	x := &mails{names: []string{"one", "two", "three"}}
	frame := func() { screen(c, func() { x.ui(c) }) }
	frame()
	if n := testing.AllocsPerRun(50, frame); n != 0 {
		t.Errorf("%v allocations per frame of swiped rows", n)
	}
}
