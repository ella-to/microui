// Command board shows drag and drop: cards to be moved between the columns of
// a board, or onto a bin.
//
//	go run ./cmd/microui run ios     ./examples/native/board
//	go run ./cmd/microui run android ./examples/native/board
//	go run ./cmd/microui run web     ./examples/native/board
package main

import (
	"log"
	"slices"
	"strconv"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type card struct {
	id    string
	title string
	fill  microui.Color
}

type column struct {
	title string
	cards []*card
}

type app struct {
	nav     microui.Router
	columns []column
}

func newApp() *app {
	fills := []microui.Color{microui.Hex(0x3e63dd), microui.Hex(0x30a46c), microui.Hex(0xd6409f), microui.Hex(0xb5651d)}
	a := &app{}
	n := 0
	for _, c := range []struct {
		title string
		cards []string
	}{
		{"To do", []string{"Design", "Sketch", "Survey", "Budget"}},
		{"Doing", []string{"Build", "Test"}},
		{"Done", []string{"Plan"}},
	} {
		col := column{title: c.title}
		for _, t := range c.cards {
			col.cards = append(col.cards, &card{id: strconv.Itoa(n), title: t, fill: fills[n%len(fills)]})
			n++
		}
		a.columns = append(a.columns, col)
	}
	return a
}

func (a *app) ui(ctx *microui.Context) {
	ctx.Route(&a.nav, func(string) {
		if ctx.NavBar("Board", nil, microui.IconRefresh) != 0 {
			*a = *newApp()
		}
		st := ctx.Style
		bin := st.Size.Y + 2*st.Padding
		ctx.LayoutRow([]int{-1}, -1-bin-st.Spacing)
		a.board(ctx, ctx.LayoutNext())
		ctx.LayoutRow([]int{-1}, bin)
		a.bin(ctx)
	})
}

// board draws the columns, side by side in r, and the cards on them.
//
// The cards are all drawn together, over the columns, rather than in them: so
// one that goes from one column to another is the same view as before, and can
// be seen to move there.
func (a *app) board(ctx *microui.Context, r microui.Rect) {
	st := ctx.Style
	gap := st.Spacing
	head := st.Size.Y + 2*st.Padding
	tall := st.Size.Y + 2*st.Padding
	width := (r.W - gap*(len(a.columns)+1)) / len(a.columns)
	place := func(i int) microui.Rect {
		return microui.Rect{X: r.X + gap + i*(width+gap), Y: r.Y, W: width, H: r.H}
	}

	// Were the card being dragged to be dropped now, this is how it would be.
	dragged, _ := ctx.Dragging()
	after := make([][]*card, len(a.columns))
	for i, c := range a.columns {
		after[i] = c.cards
	}
	for i := range a.columns {
		if moving, ok := dragged.(*card); ok && ctx.DragOver(place(i)) {
			for j := range after {
				after[j] = slices.DeleteFunc(slices.Clone(after[j]), func(c *card) bool { return c == moving })
			}
			at := (ctx.DragPos().Y - r.Y - head) / (tall + gap)
			at = min(max(at, 0), len(after[i]))
			after[i] = slices.Insert(after[i], at, moving)
		}
	}

	for i, c := range a.columns {
		at := place(i)
		fill := st.Colors[microui.ColorPanelBG]
		if ctx.DragOver(at) {
			fill = st.Colors[microui.ColorBaseFocus]
		}
		if _, ok := ctx.DropOn(at); ok {
			for j := range a.columns {
				a.columns[j].cards = after[j]
			}
		}
		ctx.LayoutSetNext(at, false)
		ctx.BeginView(c.title, microui.View{Fill: fill, Radius: st.Radius, Padding: -1, Motion: microui.Motion{Change: true}})
		ctx.LayoutRow([]int{-1}, head)
		ctx.LabelEx(c.title+" "+strconv.Itoa(len(after[i])), microui.OptAlignCenter)
		ctx.EndView()
	}

	// In an order of their own, so that views stay as they are.
	type placed struct {
		*card
		at microui.Rect
	}
	var cards []placed
	for i := range after {
		at := place(i)
		for j, c := range after[i] {
			cards = append(cards, placed{c, microui.Rect{
				X: at.X + gap/2, Y: at.Y + head + j*(tall+gap), W: at.W - gap, H: tall,
			}})
		}
	}
	slices.SortFunc(cards, func(a, b placed) int { return len(a.id)*10 + int(a.id[0]) - len(b.id)*10 - int(b.id[0]) })
	for _, c := range cards {
		ctx.LayoutSetNext(c.at, false)
		ctx.BeginView("card"+c.id, microui.View{
			Fill:     c.fill,
			Radius:   st.Radius,
			Padding:  -1,
			Label:    c.title,
			Drag:     microui.DragHold,
			DragData: c.card,
			Motion:   microui.Motion{Change: true, Enter: microui.Fade, Exit: microui.Fade | microui.Zoom},
		})
		ctx.LayoutRow([]int{-1}, -1)
		ctx.LabelEx(c.title, microui.OptAlignCenter)
		ctx.EndView()
	}
}

// bin draws what cards are dropped on to be rid of them.
func (a *app) bin(ctx *microui.Context) {
	st := ctx.Style
	at := ctx.LayoutNext()
	fill := st.Colors[microui.ColorTitleBG]
	if ctx.DragOver(at) {
		fill = microui.Hex(0xe5484d)
	}
	if c, ok := ctx.DropOn(at); ok {
		for i := range a.columns {
			a.columns[i].cards = slices.DeleteFunc(a.columns[i].cards, func(x *card) bool { return x == c })
		}
		ctx.Toast("Deleted")
	}
	ctx.LayoutSetNext(at, false)
	ctx.BeginView("bin", microui.View{Fill: fill, Padding: -1, Inert: true, Motion: microui.Motion{Change: true}})
	ctx.LayoutRow([]int{-1}, -1)
	ctx.LabelEx("Hold a card, and drop it here to delete it", microui.OptAlignCenter)
	ctx.EndView()
}

func main() {
	d, err := renderer.New()
	if err != nil {
		log.Fatal(err)
	}
	if err := renderer.Run(d, newApp().ui); err != nil {
		log.Fatal(err)
	}
}
