// Command lists shows lists that respond to more than a tap:
//
//   - Tasks can be rearranged: hold one, or grab its handle, and move it.
//   - Mail can be swiped: a little to the left or right for more to do with
//     it, and all the way to the left to delete it.
//
// Run it with:
//
//	go run ./cmd/microui run ios     ./examples/native/lists
//	go run ./cmd/microui run android ./examples/native/lists
//	go run ./cmd/microui run web     ./examples/native/lists
package main

import (
	"log"
	"strconv"

	"ella.to/microui"
	"ella.to/microui/renderer"
)

type task struct {
	id    string
	title string
	done  bool
}

type mail struct {
	id            string
	from, subject string
	unread, star  bool
}

type app struct {
	nav   microui.Router
	tab   int
	tasks []task
	mails []mail
}

func newApp() *app {
	a := &app{}
	for i, t := range []string{
		"Water the plants", "Call Grandma", "Fix the bike", "Buy saffron", "Book the train",
		"Return the library books", "Learn to juggle", "Write to the landlord", "Paint the fence",
		"Sort the photos", "Bake bread", "Plan the weekend", "Clean the windows", "Mend the kite",
	} {
		a.tasks = append(a.tasks, task{id: strconv.Itoa(i), title: t})
	}
	a.refill()
	return a
}

// refill puts the mail back as it was.
func (a *app) refill() {
	a.mails = nil
	from := []string{"Ada Lovelace", "Alan Turing", "Grace Hopper", "Edsger Dijkstra", "Barbara Liskov"}
	subjects := []string{"Notes on the engine", "Can machines think?", "A bug, literally", "Go to considered harmful", "On substitution"}
	for i := range 20 {
		a.mails = append(a.mails, mail{
			id: strconv.Itoa(i), from: from[i%5], subject: subjects[i%5], unread: i%3 == 0,
		})
	}
}

func (a *app) ui(ctx *microui.Context) {
	ctx.Route(&a.nav, func(string) {
		title := []string{"Tasks", "Mail"}[a.tab]
		if ctx.NavBar(title, nil, microui.IconRefresh) != 0 {
			*a = *newApp()
		}
		ctx.BeginBody(title, ctx.TabBarHeight())
		if a.tab == 0 {
			a.taskList(ctx)
		} else {
			a.mailList(ctx)
		}
		ctx.EndBody()
		ctx.TabBar(&a.tab,
			microui.Tab{Label: "Tasks", Icon: microui.IconCheck},
			microui.Tab{Label: "Mail", Icon: microui.IconMail})
	})
}

func (a *app) taskList(ctx *microui.Context) {
	key := func(t *task) string { return t.id }
	moved := ctx.Reorder(&a.tasks, 0, key, func(_ int, t *task) {
		ctx.Checkbox(t.title, &t.done)
	})
	if moved.Changed() {
		ctx.Toast("Rearranged")
	}
}

var (
	red    = microui.Hex(0xe5484d)
	green  = microui.Hex(0x30a46c)
	orange = microui.Hex(0xf2994a)
)

func (a *app) mailList(ctx *microui.Context) {
	line := ctx.TextHeight(ctx.Style.Font)
	height := 2*line + 3*ctx.Style.Padding
	for i := 0; i < len(a.mails); i++ {
		m := &a.mails[i]
		read := "Unread"
		if m.unread {
			read = "Read"
		}
		ctx.LayoutRow([]int{-1}, height)
		res, action := ctx.BeginSwipeRow(m.id,
			[]microui.SwipeAction{{Label: read, Icon: microui.IconMail, Fill: green}},
			[]microui.SwipeAction{
				{Label: "Delete", Icon: microui.IconTrash, Fill: red},
				{Label: "Star", Icon: microui.IconStar, Fill: orange},
			})

		// Who it is from, and below what about.
		dot := max(ctx.Style.IconSize, 1)
		ctx.LayoutRow([]int{dot, microui.Fr(1), dot}, line+ctx.Style.Padding*2)
		mark := ctx.LayoutNext()
		if m.unread {
			ctx.DrawIcon(microui.IconMail, mark, ctx.Style.Colors[microui.ColorButtonHover])
		}
		ctx.Label(m.from)
		if m.star {
			ctx.Icon(microui.IconStarSolid)
		} else {
			ctx.LayoutNext()
		}
		ctx.LayoutSetNext(microui.Rect{X: mark.X + mark.W + ctx.Style.Spacing, Y: mark.Y + mark.H - ctx.Style.Padding/2, W: ctx.LastRect.X - mark.X - mark.W, H: line}, false)
		ctx.Label(m.subject)
		ctx.EndSwipeRow()

		switch {
		case action == "Delete":
			ctx.Toast("Deleted mail from " + m.from)
			a.mails = append(a.mails[:i:i], a.mails[i+1:]...)
			i--
		case action == "Star":
			m.star = !m.star
		case action != "", res.Submitted():
			m.unread = !m.unread
		}
	}
	if len(a.mails) == 0 {
		ctx.LayoutRow([]int{-1}, 0)
		ctx.LabelEx("All done!", microui.OptAlignCenter)
	}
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
