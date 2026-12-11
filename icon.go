package microui

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// iconDef is how an icon looks, in a 24 by 24 box.
type iconDef struct {
	name  string
	glyph rune   // for text-only renderers
	path  string // see NewIcon
	solid bool   // filled, rather than drawn with lines 2 wide
}

var icons = struct {
	sync.RWMutex
	defs []iconDef
}{defs: []iconDef{
	IconClose:      {"Close", '×', "M7 7 L17 17 M17 7 L7 17", false},
	IconCheck:      {"Done", '✓', "M6 12.5 L10.5 17 L18 8", false},
	IconCollapsed:  {"Expand", '▸', "M9 6.5 L16 12 L9 17.5 Z", true},
	IconExpanded:   {"Collapse", '▾', "M6.5 9 L17.5 9 L12 16 Z", true},
	IconMenu:       {"Menu", '≡', "M4 7 L20 7 M4 12 L20 12 M4 17 L20 17", false},
	IconMore:       {"More", '…', "O 5 12 1.8 O 12 12 1.8 O 19 12 1.8", true},
	IconBack:       {"Back", '‹', "M15 5 L8 12 L15 19", false},
	IconForward:    {"Forward", '›', "M9 5 L16 12 L9 19", false},
	IconUp:         {"Up", '˄', "M5 15.5 L12 8.5 L19 15.5", false},
	IconDown:       {"Down", '˅', "M5 8.5 L12 15.5 L19 8.5", false},
	IconArrowLeft:  {"Left", '←', "M19 12 L5 12 M11 6 L5 12 L11 18", false},
	IconArrowRight: {"Right", '→', "M5 12 L19 12 M13 6 L19 12 L13 18", false},
	IconPlus:       {"Add", '+', "M12 5 L12 19 M5 12 L19 12", false},
	IconMinus:      {"Remove", '-', "M5 12 L19 12", false},
	IconSearch:     {"Search", '⌕', "O 11 11 6.5 M16 16 L20.5 20.5", false},
	IconHome:       {"Home", '⌂', "M4 11 L12 4 L20 11 M6 9.5 L6 20 L18 20 L18 9.5 M10 20 L10 14 L14 14 L14 20", false},
	IconUser:       {"Profile", '☺', "O 12 8 4 M4 20.5 C4 16.5 7.5 14.5 12 14.5 C16.5 14.5 20 16.5 20 20.5", false},
	IconSettings:   {"Settings", '*', "M4 7 L13 7 M17 7 L20 7 M4 17 L7 17 M11 17 L20 17 O 15 7 2 O 9 17 2", false},
	IconBell:       {"Notifications", '!', "M5.5 16.5 C6.5 15 6.5 13 6.5 10.5 C6.5 7 9 5 12 5 C15 5 17.5 7 17.5 10.5 C17.5 13 17.5 15 18.5 16.5 Z M10 19.5 C10.5 20.5 13.5 20.5 14 19.5 M12 5 L12 3.5", false},
	IconHeart:      {"Like", '♡', heart, false},
	IconHeartSolid: {"Liked", '♥', heart, true},
	IconStar:       {"Star", '☆', star, false},
	IconStarSolid:  {"Starred", '★', star, true},
	IconTrash:      {"Delete", 'x', "M4 7 L20 7 M9 7 L9 4 L15 4 L15 7 M6 7 L7 20 L17 20 L18 7 M10 11 L10 16 M14 11 L14 16", false},
	IconEdit:       {"Edit", '✎', "M4 20 L4 16 L15.5 4.5 L19.5 8.5 L8 20 Z M13 7 L17 11", false},
	IconCopy:       {"Copy", '⧉', "R 8 8 12 12 2 M16 8 L16 4 L4 4 L4 16 L8 16", false},
	IconShare:      {"Share", '↑', "M12 15 L12 3.5 M8 7 L12 3.5 L16 7 M5 12 L5 20 L19 20 L19 12", false},
	IconSend:       {"Send", '➤', "M20.5 3.5 L3.5 10.5 L10.5 13.5 L13.5 20.5 Z M20.5 3.5 L10.5 13.5", false},
	IconDownload:   {"Download", '↓', "M12 4 L12 15 M8 11 L12 15 L16 11 M5 19.5 L19 19.5", false},
	IconRefresh:    {"Refresh", '↻', "M19 12 C19 15.9 15.9 19 12 19 C8.1 19 5 15.9 5 12 C5 8.1 8.1 5 12 5 C14.5 5 16.7 6.3 18 8.3 M18.5 4 L18.5 8.5 L14 8.5", false},
	IconInfo:       {"Information", 'i', "O 12 12 9 M12 11 L12 16.5 M12 7.5 L12 7.6", false},
	IconWarning:    {"Warning", '!', "M12 4 L21 19.5 L3 19.5 Z M12 10 L12 14 M12 16.9 L12 17", false},
	IconImage:      {"Image", '▦', "R 3 5 18 14 2 O 8.5 10 1.5 M4 18 L10 13 L13 15.5 L16.5 12 L20.5 16", false},
	IconCamera:     {"Camera", 'o', "R 3 7 18 13 2 M8 7 L9.5 4.5 L14.5 4.5 L16 7 O 12 13.5 3.5", false},
	IconCalendar:   {"Calendar", '▤', "R 4 5 16 15 2 M4 10 L20 10 M8 3 L8 7 M16 3 L16 7", false},
	IconClock:      {"Clock", '◷', "O 12 12 9 M12 7 L12 12 L15.5 14", false},
	IconLock:       {"Lock", '#', "R 5 11 14 9 2 M8 11 L8 8 C8 5.8 9.8 4 12 4 C14.2 4 16 5.8 16 8 L16 11", false},
	IconEye:        {"Show", '◉', "M2.5 12 C5 7.5 8.5 5.5 12 5.5 C15.5 5.5 19 7.5 21.5 12 C19 16.5 15.5 18.5 12 18.5 C8.5 18.5 5 16.5 2.5 12 Z O 12 12 3", false},
	IconMail:       {"Mail", '✉', "R 3 5 18 14 2 M4 7 L12 13 L20 7", false},
	IconPhone:      {"Phone", '☏', "R 7 3 10 18 2 M11 18 L13 18", false},
	IconFolder:     {"Folder", '▭', "M3 19 L3 6 L9.5 6 L11.5 8.5 L21 8.5 L21 19 Z", false},
	IconFile:       {"File", '▯', "M6 3 L14 3 L19 8 L19 21 L6 21 Z M14 3 L14 8 L19 8", false},
	IconPlay:       {"Play", '▶', "M8 5 L19 12 L8 19 Z", true},
	IconPause:      {"Pause", '‖', "M8.5 5 L8.5 19 M15.5 5 L15.5 19", false},
	IconSun:        {"Light", '☼', "O 12 12 4 M12 2.5 L12 5 M12 19 L12 21.5 M2.5 12 L5 12 M19 12 L21.5 12 M5.3 5.3 L7 7 M17 17 L18.7 18.7 M5.3 18.7 L7 17 M17 7 L18.7 5.3", false},
	IconGrip:       {"Move", '≡', "M5 9 L19 9 M5 15 L19 15", false},
	IconMoon:       {"Dark", '☾', "M20 14 C18.8 14.5 17.6 14.7 16.3 14.5 C12.4 14 9.5 10.6 9.6 6.7 C9.6 5.6 9.8 4.6 10.2 3.7 C6.5 4.6 3.8 7.9 3.8 11.9 C3.8 16.6 7.6 20.3 12.2 20.3 C15.8 20.3 18.8 17.6 20 14 Z", false},
}}

const (
	heart = "M12 20 C5 15 3 11.5 3 8.5 C3 5.8 5.1 4 7.5 4 C9.4 4 11 5 12 6.7 C13 5 14.6 4 16.5 4 C18.9 4 21 5.8 21 8.5 C21 11.5 19 15 12 20 Z"
	star  = "M12 3 L14.8 8.9 L21 9.7 L16.4 14.1 L17.6 20.5 L12 17.4 L6.4 20.5 L7.6 14.1 L3 9.7 L9.2 8.9 Z"
)

// NewIcon defines an icon by a path in a 24 by 24 box, drawn with lines 2
// wide or, if solid, filled. The path is made of these commands:
//
//	M x y                  move
//	L x y                  line
//	C x1 y1 x2 y2 x y      cubic Bézier curve
//	Z                      close
//	O x y r                circle
//	R x y w h r            rectangle with rounded corners
//
// It is meant for variables set up once: each call makes another icon.
// name is what screen readers call it.
func NewIcon(name, path string, solid bool) Icon {
	icons.Lock()
	defer icons.Unlock()
	icons.defs = append(icons.defs, iconDef{name, '■', path, solid})
	return Icon(len(icons.defs) - 1)
}

func (i Icon) def() iconDef {
	icons.RLock()
	defer icons.RUnlock()
	if i <= 0 || int(i) >= len(icons.defs) {
		return iconDef{}
	}
	return icons.defs[i]
}

// Name returns what the icon is called, e.g. "Delete".
func (i Icon) Name() string { return i.def().name }

// Glyph returns a character resembling the icon, for renderers of text.
func (i Icon) Glyph() rune { return i.def().glyph }

// Path returns the icon's path in a 24 by 24 box, using only the commands M,
// L, C and Z, and whether to fill it.
func (i Icon) Path() (path string, solid bool) {
	d := i.def()
	return expandPath(d.path), d.solid
}

// expandPath rewrites a path's circles and rectangles as curves.
func expandPath(path string) string {
	if !strings.ContainsAny(path, "OR") {
		return path
	}
	// The distance of a curve's control points that makes it a quarter circle.
	const k = 0.5523
	f := strings.Fields(strings.NewReplacer("M", "M ", "L", "L ", "C", "C ", "Z", " Z").Replace(path))
	var b strings.Builder
	num := func(i int) float64 { v, _ := strconv.ParseFloat(f[i], 64); return v }
	for i := 0; i < len(f); {
		switch {
		case f[i] == "O" && i+3 < len(f):
			x, y, r := num(i+1), num(i+2), num(i+3)
			c := r * k
			fmt.Fprintf(&b, "M%g %g C%g %g %g %g %g %g C%g %g %g %g %g %g C%g %g %g %g %g %g C%g %g %g %g %g %g Z ",
				x+r, y,
				x+r, y+c, x+c, y+r, x, y+r,
				x-c, y+r, x-r, y+c, x-r, y,
				x-r, y-c, x-c, y-r, x, y-r,
				x+c, y-r, x+r, y-c, x+r, y)
			i += 4
		case f[i] == "R" && i+5 < len(f):
			x, y, w, h, r := num(i+1), num(i+2), num(i+3), num(i+4), num(i+5)
			c := r * (1 - k)
			fmt.Fprintf(&b, "M%g %g L%g %g C%g %g %g %g %g %g L%g %g C%g %g %g %g %g %g L%g %g C%g %g %g %g %g %g L%g %g C%g %g %g %g %g %g Z ",
				x+r, y, x+w-r, y, x+w-c, y, x+w, y+c, x+w, y+r,
				x+w, y+h-r, x+w, y+h-c, x+w-c, y+h, x+w-r, y+h,
				x+r, y+h, x+c, y+h, x, y+h-c, x, y+h-r,
				x, y+r, x, y+c, x+c, y, x+r, y)
			i += 6
		default:
			b.WriteString(f[i])
			if c := f[i]; c != "M" && c != "L" && c != "C" {
				b.WriteByte(' ')
			}
			i++
		}
	}
	return strings.TrimSpace(b.String())
}

// Icon draws an icon in the middle of the next layout cell.
func (c *Context) Icon(icon Icon) {
	c.DrawIcon(icon, c.iconRect(c.LayoutNext()), c.Style.Colors[ColorText])
}

// iconRect returns where an icon goes in r.
func (c *Context) iconRect(r Rect) Rect {
	s := c.Style.IconSize
	if s <= 0 || s > r.W || s > r.H {
		return r
	}
	return Rect{X: r.X + (r.W-s)/2, Y: r.Y + (r.H-s)/2, W: s, H: s}
}

// iconButton is a native button with an icon, and perhaps a label.
func (c *Context) iconButton(id ID, label string, icon Icon, r Rect, opt Option) Result {
	st := c.Style
	v := View{
		Radius:    st.Radius,
		Padding:   -1,
		Pressable: true,
		Label:     label,
		Role:      RoleButton,
	}
	if label == "" {
		v.Label = icon.Name()
	}
	if !opt.has(OptNoFrame) {
		v.Fill, v.Border = st.Colors[ColorButton], st.Colors[ColorBorder]
	}
	if opt.has(OptNoInteract) {
		v.Inert, v.Fade = true, 0.55
	}
	res := c.beginView(id, r, &v)
	c.drawIconLabel(label, icon, r, opt)
	c.placeView(r)
	c.lastID = id
	return res
}

// drawIconLabel draws an icon followed by a label, if any, in r.
func (c *Context) drawIconLabel(label string, icon Icon, r Rect, opt Option) {
	st := c.Style
	ink := st.Colors[ColorText]
	at := c.iconRect(r)
	if label != "" {
		font, th := st.Font, c.TextHeight(st.Font)
		if at == r { // of no particular size: as large as the text
			at = Rect{Y: r.Y + (r.H-th)/2, W: th, H: th}
		}
		gap := min(st.Spacing, th)
		total := at.W + gap + c.TextWidth(font, label)
		switch {
		case opt.has(OptAlignCenter):
			at.X = r.X + (r.W-total)/2
		case opt.has(OptAlignRight):
			at.X = r.X + r.W - st.Padding - total
		default:
			at.X = r.X + st.Padding
		}
		c.DrawText(font, label, Vec2{X: at.X + at.W + gap, Y: r.Y + (r.H-th)/2}, ink)
	}
	c.DrawIcon(icon, at, ink)
}
