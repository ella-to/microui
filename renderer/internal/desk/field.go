package desk

import (
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"ella.to/microui"
	"ella.to/microui/renderer/internal/host"
)

// field is a text field: what is in it, and the editing of that. Positions
// are in bytes of text, always between two characters.
type field struct {
	v             *view
	text          string
	caret, anchor int // the selection is between them
	scrollX       float64
	scrollY       float64
	goal          float64 // the column vertical movement keeps to, or -1
	blink         time.Time
	selecting     bool // with the mouse
	by            int  // whole words (2) or lines (3) if it began with that many clicks
	from          [2]int
	follow        bool // the caret moved: scroll to it

	// What an input method is composing at the caret.
	pre   string
	preAt int

	past, future []version
	last         editKind
	lastAt       time.Time

	lines   []line
	linesOf linesKey
}

// version is a state to go back to.
type version struct {
	text          string
	caret, anchor int
}

// editKind is what an edit was. Several of the same are undone together.
type editKind int

const (
	editOther editKind = iota
	editType
	editDelete
)

// Command is something to do in a text field.
type Command int

const (
	MoveLeft Command = iota
	MoveRight
	MoveWordLeft
	MoveWordRight
	MoveLineStart
	MoveLineEnd
	MoveUp
	MoveDown
	MovePageUp
	MovePageDown
	MoveStart
	MoveEnd
	DeleteBack
	DeleteForward
	DeleteWordBack
	DeleteWordForward
	DeleteLineBack
	DeleteLineForward
	SelectAll
	Cut
	Copy
	Paste
	Undo
	Redo
	Newline
	Submit
)

func (f *field) multi() bool    { return f.v.kind == kindArea }
func (f *field) readOnly() bool { return f.v.traits&traitReadOnly != 0 }
func (f *field) password() bool { return f.v.traits&traitPassword != 0 }

func (f *field) selection() (int, int) { return min(f.caret, f.anchor), max(f.caret, f.anchor) }

// set replaces the text, as the program wants it, leaving the caret where it
// was as well as that can be.
func (f *field) set(s string) {
	if s == f.text {
		return
	}
	runes := func(at int) int { return utf8.RuneCountInString(f.text[:at]) }
	c, a := runes(f.caret), runes(f.anchor)
	atEnd := f.caret == len(f.text)
	f.text = s
	f.caret, f.anchor = byteOf(s, c), byteOf(s, a)
	if atEnd && f.anchor == f.caret {
		f.caret, f.anchor = len(s), len(s)
	}
	f.past, f.future = nil, nil
	f.pre = ""
	f.follow = true
}

// byteOf returns where the nth rune of s is.
func byteOf(s string, n int) int {
	for i := range s {
		if n == 0 {
			return i
		}
		n--
	}
	return len(s)
}

func (f *field) gain(h *Host) {
	f.blink, f.follow, f.goal = h.now(), true, -1
	if f.v.traits&traitSelectOnFocus != 0 {
		f.anchor, f.caret = 0, len(f.text)
	}
}

func (f *field) blur() {
	f.pre, f.selecting = "", false
	f.scrollX = 0
	f.last = editOther
}

// ---- changing the text -----------------------------------------------------------------

// save remembers the text for Undo, unless this is more of the same edit.
func (f *field) save(kind editKind, now time.Time) {
	if kind == editOther || kind != f.last || now.Sub(f.lastAt) > time.Second {
		f.past = append(f.past, version{f.text, f.caret, f.anchor})
		if len(f.past) > 200 {
			f.past = f.past[1:]
		}
	}
	f.future = nil
	f.last, f.lastAt = kind, now
}

// changed tells the program about an edit.
func (f *field) changed(h *Host) {
	f.moved(h)
	h.send(host.Event{Kind: host.Edit, Slot: f.v.slot, Text: f.text})
}

func (f *field) moved(h *Host) { f.blink, f.follow, f.goal = h.now(), true, -1 }

// insert types s in place of the selection.
func (f *field) insert(h *Host, s string, kind editKind) {
	if f.readOnly() || f.v.state&stateDisabled != 0 {
		return
	}
	s = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(s)
	if !f.multi() {
		s = strings.ReplaceAll(s, "\n", " ")
	}
	s = strings.Map(func(r rune) rune {
		if r < ' ' && r != '\n' && r != '\t' || r == 0x7f || r >= 0xF700 && r <= 0xF8FF { // the last are a Mac's keys
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, ""))
	from, to := f.selection()
	if s == "" && from == to {
		return
	}
	if from != to || strings.ContainsAny(s, " \n") {
		kind = min(kind, editType)
		f.last = editOther // a new word can be undone by itself
	}
	f.save(kind, h.now())
	f.text = f.text[:from] + s + f.text[to:]
	f.caret = from + len(s)
	f.anchor = f.caret
	f.changed(h)
}

// remove deletes what is between two positions.
func (f *field) remove(h *Host, from, to int, kind editKind) {
	if f.readOnly() || from >= to {
		return
	}
	f.save(kind, h.now())
	f.text = f.text[:from] + f.text[to:]
	f.caret, f.anchor = from, from
	f.changed(h)
}

func (f *field) travel(h *Host, from, to *[]version) {
	if len(*from) == 0 || f.readOnly() {
		return
	}
	v := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	*to = append(*to, version{f.text, f.caret, f.anchor})
	f.text, f.caret, f.anchor = v.text, v.caret, v.anchor
	f.last = editOther
	f.changed(h)
}

func (f *field) compose(h *Host, s string, caret int) {
	if f.readOnly() {
		return
	}
	if from, to := f.selection(); s != "" && f.pre == "" && from != to {
		f.remove(h, from, to, editOther) // it takes the selection's place
	}
	f.pre, f.preAt = clean(s), min(max(caret, 0), len(s))
	f.blink, f.follow = h.now(), true
}

// ---- moving about ------------------------------------------------------------------------

func isWord(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '_' || r == '\''
}

// wordLeft returns where the word before at begins.
func (f *field) wordLeft(at int) int {
	if f.password() {
		return 0
	}
	in := false
	for at > 0 {
		r, n := utf8.DecodeLastRuneInString(f.text[:at])
		if isWord(r) {
			in = true
		} else if in {
			break
		}
		at -= n
	}
	return at
}

// wordRight returns where the word after at ends.
func (f *field) wordRight(at int) int {
	if f.password() {
		return len(f.text)
	}
	in := false
	for at < len(f.text) {
		r, n := utf8.DecodeRuneInString(f.text[at:])
		if isWord(r) {
			in = true
		} else if in {
			break
		}
		at += n
	}
	return at
}

// step returns the position one character before or after at.
func (f *field) step(h *Host, at, by int) int {
	if by < 0 && at == 0 || by > 0 && at == len(f.text) {
		return at
	}
	if f.password() {
		if by < 0 {
			_, n := utf8.DecodeLastRuneInString(f.text[:at])
			return at - n
		}
		_, n := utf8.DecodeRuneInString(f.text[at:])
		return at + n
	}
	// The paragraph it is in: characters do not go beyond.
	start := strings.LastIndexByte(f.text[:at], '\n') + 1
	end := len(f.text)
	if i := strings.IndexByte(f.text[at:], '\n'); i >= 0 {
		end = at + i
	}
	if by < 0 && at == start {
		return at - 1
	}
	if by > 0 && at == end {
		return at + 1
	}
	stops := h.p.Clusters(f.v.font, plain(f.text[start:end]))
	to := start
	for _, c := range stops {
		if by < 0 && start+c.Start < at {
			to = start + c.Start
		}
		if by > 0 && start+c.End > at {
			return start + c.End
		}
	}
	if by > 0 {
		return end
	}
	return to
}

// do does c. extend keeps the other end of the selection where it is.
func (f *field) do(h *Host, c Command, extend bool) {
	from, to := f.selection()
	lines := f.layout(h)
	n := f.lineOf(lines, f.shown(f.caret))
	move := func(at int) {
		f.caret = at
		if !extend {
			f.anchor = at
		}
		f.last = editOther
		f.moved(h)
	}
	switch c {
	case MoveLeft, MoveRight:
		by := 1
		if c == MoveLeft {
			by = -1
		}
		if f.rtl(h) {
			by = -by
		}
		switch {
		case from != to && !extend && by < 0:
			move(from)
		case from != to && !extend:
			move(to)
		default:
			move(f.step(h, f.caret, by))
		}
	case MoveWordLeft, MoveWordRight:
		if (c == MoveWordLeft) != f.rtl(h) {
			move(f.wordLeft(f.caret))
		} else {
			move(f.wordRight(f.caret))
		}
	case MoveLineStart:
		move(f.real(lines[n].start))
	case MoveLineEnd:
		end := lines[n].end
		if lines[n].soft && end > lines[n].start {
			// The very end is the start of the next line.
			move(f.step(h, f.real(end), -1))
		} else {
			move(f.real(end))
		}
	case MoveUp, MoveDown, MovePageUp, MovePageDown:
		by := map[Command]int{MoveUp: -1, MoveDown: 1}[c]
		if by == 0 {
			by = max(int((f.v.h-2*f.v.pad)/f.leading(h))-1, 1)
			if c == MovePageUp {
				by = -by
			}
		}
		goal := f.goal
		if goal < 0 {
			goal = f.caretX(h, lines[n], f.shown(f.caret))
		}
		switch {
		case by < 0 && n == 0:
			move(0)
		case by > 0 && (!f.multi() || n == len(lines)-1):
			move(len(f.text))
		default:
			move(f.real(f.at(h, lines[min(max(n+by, 0), len(lines)-1)], goal)))
		}
		f.goal = goal
	case MoveStart:
		move(0)
	case MoveEnd:
		move(len(f.text))
	case DeleteBack, DeleteForward, DeleteWordBack, DeleteWordForward, DeleteLineBack, DeleteLineForward:
		if from != to {
			f.remove(h, from, to, editOther)
			return
		}
		switch c {
		case DeleteBack:
			f.remove(h, f.step(h, from, -1), from, editDelete)
		case DeleteForward:
			f.remove(h, from, f.step(h, from, 1), editDelete)
		case DeleteWordBack:
			f.remove(h, f.wordLeft(from), from, editOther)
		case DeleteWordForward:
			f.remove(h, from, f.wordRight(from), editOther)
		case DeleteLineBack:
			f.remove(h, f.real(lines[n].start), from, editOther)
		case DeleteLineForward:
			f.remove(h, from, f.real(lines[n].end), editOther)
		}
	case SelectAll:
		f.anchor, f.caret = 0, len(f.text)
		f.blink = h.now()
	case Copy, Cut:
		if from == to || f.password() {
			return
		}
		h.p.SetClipboard(f.text[from:to])
		if c == Cut {
			f.remove(h, from, to, editOther)
		}
	case Paste:
		if !f.readOnly() {
			h.pasteInto = f.v
			h.p.ReadClipboard()
		}
	case Undo:
		f.travel(h, &f.past, &f.future)
	case Redo:
		f.travel(h, &f.future, &f.past)
	case Newline:
		if f.multi() {
			f.insert(h, "\n", editOther)
			return
		}
		f.do(h, Submit, false)
	case Submit:
		r := h.bounds(f.v)
		h.sendAt(host.Action, f.v.slot, r.X+r.W/2, r.Y+r.H/2, false)
	}
}

// key handles a key, and reports whether it did something.
func (f *field) key(h *Host, k Key, m Mods) bool {
	extend := m&Shift != 0
	m &^= Shift
	word, line := Ctrl, Mods(0)
	if h.sys == Mac {
		word, line = Alt, Super
	}
	do := func(c Command) bool { f.do(h, c, extend); return true }
	switch {
	case k == KeyEnter && m == h.primary():
		return do(Submit)
	case k == KeyEnter && m == 0:
		return do(Newline)
	case m == h.primary() && k == 'a':
		return do(SelectAll)
	case m == h.primary() && k == 'c', h.sys != Mac && m == Ctrl && k == KeyInsert:
		return do(Copy)
	case m == h.primary() && k == 'x', h.sys != Mac && m == 0 && extend && k == KeyDelete:
		return do(Cut)
	case m == h.primary() && k == 'v', h.sys != Mac && m == 0 && extend && k == KeyInsert:
		return do(Paste)
	case m == h.primary() && k == 'z' && extend, h.sys != Mac && m == Ctrl && k == 'y':
		return do(Redo)
	case m == h.primary() && k == 'z':
		return do(Undo)
	}
	at := func(plain, word_, line_ Command) bool {
		switch {
		case m == 0:
			return do(plain)
		case m == word:
			return do(word_)
		case line != 0 && m == line:
			return do(line_)
		}
		return false
	}
	switch k {
	case KeyLeft:
		return at(MoveLeft, MoveWordLeft, MoveLineStart)
	case KeyRight:
		return at(MoveRight, MoveWordRight, MoveLineEnd)
	case KeyUp:
		return at(MoveUp, MoveUp, MoveStart)
	case KeyDown:
		return at(MoveDown, MoveDown, MoveEnd)
	case KeyHome:
		return at(MoveLineStart, MoveStart, MoveStart)
	case KeyEnd:
		return at(MoveLineEnd, MoveEnd, MoveEnd)
	case KeyPageUp:
		return at(MovePageUp, MovePageUp, MovePageUp)
	case KeyPageDown:
		return at(MovePageDown, MovePageDown, MovePageDown)
	case KeyBackspace:
		return at(DeleteBack, DeleteWordBack, DeleteLineBack)
	case KeyDelete:
		return at(DeleteForward, DeleteWordForward, DeleteLineForward)
	}
	return false
}

// ---- what is shown -------------------------------------------------------------------------

// line is a line as shown: display()[start:end]. A soft one ends because the
// text wrapped there.
type line struct {
	start, end int
	soft       bool
	width      float64
	clusters   []Cluster
	ready      bool // the last two are known
}

const bullet = "•"

// display returns the text as shown: with what is being composed, and
// bullets for a password.
func (f *field) display() string {
	s := f.text
	if f.pre != "" {
		s = s[:f.caret] + f.pre + s[f.caret:]
	}
	if f.password() {
		return strings.Repeat(bullet, utf8.RuneCountInString(s))
	}
	return s
}

// shown returns where in display() a position is.
func (f *field) shown(at int) int {
	if f.password() {
		n := utf8.RuneCountInString(f.text[:at])
		if f.pre != "" && at > f.caret {
			n += utf8.RuneCountInString(f.pre)
		}
		return n * len(bullet)
	}
	if f.pre != "" && at > f.caret {
		at += len(f.pre)
	}
	return at
}

// real returns which position is at one of display().
func (f *field) real(at int) int {
	if f.password() {
		n := at / len(bullet)
		if f.pre != "" {
			before, pre := utf8.RuneCountInString(f.text[:f.caret]), utf8.RuneCountInString(f.pre)
			if n > before {
				n = max(before, n-pre)
			}
		}
		return byteOf(f.text, n)
	}
	if f.pre != "" && at > f.caret {
		at = max(f.caret, at-len(f.pre))
	}
	return min(at, len(f.text))
}

// plain returns s with tabs, which fonts do not know, as spaces. It is as
// long as s.
func plain(s string) string { return strings.ReplaceAll(s, "\t", " ") }

type linesKey struct {
	s     string
	width int
	font  int32
	spec  host.Font
	multi bool
}

// layout breaks the text into lines.
func (f *field) layout(h *Host) []line {
	s := f.display()
	k := linesKey{s: s, width: int(f.v.w - 2*f.v.pad), font: h.style(f.v).font, multi: f.multi()}
	if d := h.fonts[k.font]; d != nil {
		k.spec = d.spec
	}
	if k == f.linesOf && f.lines != nil {
		return f.lines
	}
	f.linesOf = k
	if !k.multi {
		f.lines = append(f.lines[:0], line{end: len(s)})
		return f.lines
	}
	// As Context.MeasureText does it, so that an area made as tall as it says
	// is as tall as its text.
	width := func(s string) int { return int(math.Ceil(h.p.TextWidth(k.font, plain(s)))) }
	lines := f.lines[:0]
	start, x := 0, 0
	for p := 0; p < len(s); {
		if s[p] == '\n' {
			lines = append(lines, line{start: start, end: p})
			p++
			start, x = p, 0
			continue
		}
		q := p
		for q < len(s) && s[q] != ' ' && s[q] != '\n' {
			q++
		}
		w := width(s[p:q])
		if x > 0 && x+w > k.width {
			lines = append(lines, line{start: start, end: p, soft: true})
			start, x = p, 0
		}
		if w > k.width { // a word wider than the line breaks anywhere
			for p < q {
				_, n := utf8.DecodeRuneInString(s[p:])
				rw := width(s[p : p+n])
				if x > 0 && x+rw > k.width {
					lines = append(lines, line{start: start, end: p, soft: true})
					start, x = p, 0
				}
				x += rw
				p += n
			}
		} else {
			x += w
			p = q
		}
		for q < len(s) && s[q] == ' ' {
			x += width(" ")
			q++
		}
		p = q
	}
	f.lines = append(lines, line{start: start, end: len(s)})
	return f.lines
}

// measure finds out where the characters of a line are.
func (f *field) measure(h *Host, l *line) {
	if l.ready {
		return
	}
	l.ready = true
	s := plain(f.linesOf.s[l.start:l.end])
	if s == "" {
		return
	}
	l.clusters = h.p.Clusters(f.linesOf.font, s)
	for _, c := range l.clusters {
		l.width = max(l.width, c.Right)
	}
}

// lineOf returns which line a position of display() is on. Where text wraps
// belongs to the line after.
func (f *field) lineOf(lines []line, at int) int {
	for i := len(lines) - 1; i > 0; i-- {
		if lines[i].start <= at {
			return i
		}
	}
	return 0
}

// caretX returns how far into a line a position is.
func (f *field) caretX(h *Host, l line, at int) float64 {
	f.measure(h, &l)
	at -= l.start
	for _, c := range l.clusters {
		if at <= c.Start {
			if c.RTL {
				return c.Right
			}
			return c.Left
		}
		if at < c.End { // inside a character
			return c.Left
		}
	}
	if n := len(l.clusters); n > 0 {
		c := l.clusters[n-1]
		if c.RTL {
			return c.Left
		}
		return c.Right
	}
	return 0
}

// at returns the position on a line that is nearest to x.
func (f *field) at(h *Host, l line, x float64) int {
	f.measure(h, &l)
	best, near := l.end, math.Inf(1)
	try := func(at int, d float64) {
		if d = math.Abs(d); d < near {
			best, near = at, d
		}
	}
	for i, c := range l.clusters {
		lead, trail := c.Left, c.Right
		if c.RTL {
			lead, trail = trail, lead
		}
		try(l.start+c.Start, x-lead)
		if i < len(l.clusters)-1 || !l.soft { // where it wraps is on the next line
			try(l.start+c.End, x-trail)
		}
	}
	return best
}

// rtl reports whether the text goes from right to left.
func (f *field) rtl(h *Host) bool {
	s := f.text
	if s == "" {
		s = f.v.hint
	}
	return !f.password() && RightToLeft(s)
}

// RightToLeft reports whether a text goes from right to left: whether its
// first letter does.
func RightToLeft(s string) bool {
	for _, r := range s {
		switch {
		case r >= 0x590 && r <= 0x8FF, r >= 0xFB1D && r <= 0xFDFF, r >= 0xFE70 && r <= 0xFEFF, r >= 0x10800 && r <= 0x10FFF, r >= 0x1E800 && r <= 0x1EFFF:
			return true
		case unicode.IsLetter(r):
			return false
		}
	}
	return false
}

// leading returns the distance between lines.
func (f *field) leading(h *Host) float64 {
	d := h.fonts[h.style(f.v).font]
	if d == nil {
		return 20
	}
	if f.multi() {
		return d.spec.Size * 1.375
	}
	return d.height
}

// inner returns where in the view the text goes.
func (f *field) inner(h *Host) Rect {
	v := f.v
	r := Rect{v.pad, 0, max(v.w-2*v.pad, 0), v.h}
	if f.multi() {
		r.Y, r.H = v.pad, max(v.h-2*v.pad, 0)
	}
	return r
}

// lineX returns where a line so wide begins, in inner.
func (f *field) lineX(h *Host, width, room float64) float64 {
	st := f.v.state
	switch {
	case st&stateCenter != 0:
		return max((room-width)/2, 0) - f.scrollX
	case st&stateRight != 0, f.rtl(h):
		// Scrolled, it is its end that is out of sight.
		return room - width + f.scrollX
	}
	return -f.scrollX
}

// top returns where the first line begins, in inner.
func (f *field) top(h *Host, room float64) float64 {
	if f.multi() {
		return -f.scrollY
	}
	return (room - f.leading(h)) / 2
}

// caretRect returns where the caret is on the window.
func (f *field) caretRect(h *Host) Rect { return h.placeOf(f.v).box(f.caretIn(h)) }

// caretIn returns where it is in the view.
func (f *field) caretIn(h *Host) Rect {
	in, lines := f.inner(h), f.layout(h)
	at := f.shown(f.caret)
	if f.pre != "" {
		if f.password() {
			at += utf8.RuneCountInString(f.pre) * len(bullet)
		} else {
			at += f.preAt
		}
	}
	n := f.lineOf(lines, at)
	l := &lines[n]
	f.measure(h, l)
	lead := f.leading(h)
	x := f.lineX(h, l.width, in.W) + f.caretX(h, *l, at)
	return Rect{in.X + min(x, in.W-1.5), in.Y + f.top(h, in.H) + float64(n)*lead, 1.5, lead}
}

// scroll brings the caret into sight, if it moved, and keeps within bounds.
func (f *field) scroll(h *Host) {
	in, lines := f.inner(h), f.layout(h)
	lead := f.leading(h)
	if f.multi() {
		tall := float64(len(lines)) * lead
		if f.follow && h.focus == f.v {
			y := float64(f.lineOf(lines, f.shown(f.caret))) * lead
			f.scrollY = min(max(f.scrollY, y+lead-in.H), y)
		}
		f.scrollY = min(max(f.scrollY, 0), max(tall-in.H, 0))
	} else {
		l := &lines[0]
		f.measure(h, l)
		most := max(l.width+2-in.W, 0)
		if f.follow && h.focus == f.v {
			x := f.caretX(h, *l, f.shown(f.caret))
			if f.pre != "" {
				x = f.caretX(h, *l, f.shown(f.caret)+f.preAt)
			}
			if f.v.state&stateCenter == 0 && (f.v.state&stateRight != 0 || f.rtl(h)) {
				x = l.width - x
			}
			f.scrollX = min(max(f.scrollX, x+2-in.W), x)
		}
		f.scrollX = min(max(f.scrollX, 0), most)
	}
	f.follow = false
}

// position returns the position in the text nearest to a point of the
// window.
func (f *field) position(h *Host, x, y float64) int {
	x, y = h.into(f.v, x, y)
	in, lines := f.inner(h), f.layout(h)
	n := min(max(int(math.Floor((y-in.Y-f.top(h, in.H))/f.leading(h))), 0), len(lines)-1)
	l := &lines[n]
	f.measure(h, l)
	return f.real(f.at(h, *l, x-in.X-f.lineX(h, l.width, in.W)))
}

// ---- the mouse -------------------------------------------------------------------------------

func (f *field) press(h *Host, x, y float64, clicks int, extend bool) {
	at := f.position(h, x, y)
	if f.pre != "" {
		f.pre = ""
	}
	f.selecting, f.by = true, min(clicks, 3)
	if extend {
		f.caret, f.by = at, 1
	} else {
		from, to := f.around(at)
		f.anchor, f.caret = from, to
		f.from = [2]int{from, to}
	}
	f.last = editOther
	f.moved(h)
}

// around returns the word or paragraph at a position, if it was clicked that
// often.
func (f *field) around(at int) (int, int) {
	switch {
	case f.by == 2 && !f.password():
		from, to := at, at
		same := func(a, b rune) bool { return isWord(a) == isWord(b) && unicode.IsSpace(a) == unicode.IsSpace(b) }
		r, _ := utf8.DecodeRuneInString(f.text[at:])
		if at == len(f.text) || r == '\n' {
			r, _ = utf8.DecodeLastRuneInString(f.text[:at])
		}
		for to < len(f.text) {
			c, n := utf8.DecodeRuneInString(f.text[to:])
			if !same(c, r) || c == '\n' {
				break
			}
			to += n
		}
		for from > 0 {
			c, n := utf8.DecodeLastRuneInString(f.text[:from])
			if !same(c, r) || c == '\n' {
				break
			}
			from -= n
		}
		return from, to
	case f.by >= 2:
		from := strings.LastIndexByte(f.text[:at], '\n') + 1
		to := len(f.text)
		if i := strings.IndexByte(f.text[at:], '\n'); i >= 0 {
			to = at + i
		}
		return from, to
	}
	return at, at
}

func (f *field) drag(h *Host, x, y float64) {
	if !f.selecting {
		return
	}
	at := f.position(h, x, y)
	if f.by <= 1 {
		f.caret = at
	} else {
		from, to := f.around(at)
		if from < f.from[0] {
			f.anchor, f.caret = f.from[1], from
		} else {
			f.anchor, f.caret = f.from[0], max(to, f.from[1])
		}
	}
	f.moved(h)
}

// selected reports whether a point is on the selection.
func (f *field) selected(h *Host, x, y float64) bool {
	from, to := f.selection()
	at := f.position(h, x, y)
	return from != to && at >= from && at <= to
}

// wheel scrolls a text area, and reports whether there is something to
// scroll.
func (f *field) wheel(h *Host, dy float64) bool {
	in := f.inner(h)
	most := float64(len(f.layout(h)))*f.leading(h) - in.H
	if most <= 0 || dy == 0 {
		return false
	}
	f.scrollY = min(max(f.scrollY+dy, 0), most)
	return true
}

// fieldMenu shows what can be done with a field.
func (h *Host) fieldMenu(v *view, x, y float64) {
	f := v.field
	from, to := f.selection()
	some, edit := from != to && !f.password(), !f.readOnly()
	do := func(c Command) func() {
		return func() {
			if v.slot >= 0 {
				h.setFocus(v, false)
				f.do(h, c, false)
			}
		}
	}
	h.openMenu(v, x, y, []item{
		{"Undo", edit && len(f.past) > 0, do(Undo)},
		{"Cut", some && edit, do(Cut)},
		{"Copy", some, do(Copy)},
		{"Paste", edit, do(Paste)},
		{"Select All", f.text != "", do(SelectAll)},
	})
}

// ---- drawing ------------------------------------------------------------------------------------

const (
	blinkTime = 530 * time.Millisecond
	blinkStop = 12 * time.Second // then it just shows, and the window rests
)

func (p *painter) field(v *view, box Rect) {
	h, f := p.h, v.field
	s := h.style(v)
	focused := h.focus == v
	fill := s.fill[0]
	switch {
	case v.state&stateDisabled != 0:
	case focused:
		fill = s.fill[2]
	case h.pointers.over == v:
		fill = s.fill[1]
	}
	c, moving := v.tint.at(p.now, fill, quick)
	h.animating = h.animating || moving
	p.fill(box, s.radius, c)
	p.line(box, s.radius, 1, s.fill[3])
	if focused {
		p.line(box, s.radius, 1.5, s.accent)
	}

	d := h.fonts[s.font]
	if d == nil {
		return
	}
	f.scroll(h)
	in, lines := f.inner(h), f.layout(h)
	lead := f.leading(h)
	show := in
	if !f.multi() {
		show = Rect{in.X - 1, 0, in.W + 2, box.H}
	} else {
		pad := min(v.pad, 4)
		show = Rect{in.X - 1, in.Y - pad, in.W + 2, in.H + 2*pad}
	}
	p.within(show, func() {
		x0, y0 := in.X, in.Y+f.top(h, in.H)
		if f.text == "" && f.pre == "" && v.hint != "" {
			hint := s.ink
			hint.A = uint8(float64(hint.A) * 0.45)
			for i, l := range f.hintLines(h, s.font, v.hint, in.W) {
				x := f.lineX(h, h.p.TextWidth(s.font, l), in.W)
				p.text(s.font, l, x0+x, y0+float64(i)*lead+d.baseline(lead), hint)
			}
		}
		from, to := f.selection()
		from, to = f.shown(from), f.shown(to)
		text := f.linesOf.s
		first := max(int(-f.top(h, in.H)/lead)-1, 0)
		for i := first; i < len(lines); i++ {
			y := y0 + float64(i)*lead
			if y > in.Y+in.H+lead {
				break
			}
			l := &lines[i]
			f.measure(h, l)
			x := x0 + f.lineX(h, l.width, in.W)
			if from < to && focused && from <= l.end && to >= l.start {
				for _, r := range spans(l, from-l.start, to-l.start) {
					p.fill(Rect{x + r[0], y, r[1] - r[0], lead}, 0, s.selection)
				}
				if to > l.end && !l.soft { // show that the end of the line is
					end := f.caretX(h, *l, l.end)
					p.fill(Rect{x + end, y, d.spec.Size * 0.3, lead}, 0, s.selection)
				}
			}
			p.text(s.font, plain(text[l.start:l.end]), x, y+d.baseline(lead), s.ink)
			if f.pre != "" {
				a := f.shown(f.caret)
				n := len(f.pre)
				if f.password() {
					n = utf8.RuneCountInString(f.pre) * len(bullet)
				}
				for _, r := range spans(l, a-l.start, a+n-l.start) {
					p.fill(Rect{x + r[0], y + d.baseline(lead) + 2, r[1] - r[0], 1}, 0, s.ink)
				}
			}
		}
		if focused && h.active && !f.readOnly() && (from == to || f.pre != "") {
			since := p.now.Sub(f.blink)
			on := since >= blinkStop || since/blinkTime%2 == 0
			if since < blinkStop {
				h.wake(f.blink.Add((since/blinkTime + 1) * blinkTime))
			}
			if on {
				p.fill(f.caretIn(h), 0, s.accent)
			}
		}
	})
	if f.multi() {
		if tall := float64(len(lines)) * lead; tall > in.H+0.5 && in.H > 20 {
			n := max(in.H*in.H/tall, 20)
			p.fill(Rect{box.W - barWidth, in.Y + (in.H-n)*f.scrollY/(tall-in.H), barWidth - barInset, n}, 2, microui.Color{R: 0x88, G: 0x88, B: 0x88, A: 0x88})
		}
	}
}

// hintLines wraps a text area's hint.
func (f *field) hintLines(h *Host, font int32, s string, width float64) (lines []string) {
	if !f.multi() {
		return []string{clean(s)}
	}
	for _, par := range strings.Split(s, "\n") {
		cur := ""
		for _, w := range strings.Fields(par) {
			if cur != "" && h.p.TextWidth(font, cur+" "+w) > width {
				lines = append(lines, cur)
				cur = ""
			}
			if cur != "" {
				cur += " "
			}
			cur += w
		}
		lines = append(lines, cur)
	}
	return lines
}

// spans returns which parts of a line, across, are between two positions. In
// text of mixed direction that can be several.
func spans(l *line, from, to int) (out [][2]float64) {
	for _, c := range l.clusters {
		if c.Start >= to || c.End <= from {
			continue
		}
		if n := len(out) - 1; n >= 0 && math.Abs(out[n][1]-c.Left) < 0.01 {
			out[n][1] = c.Right
		} else if n >= 0 && math.Abs(out[n][0]-c.Right) < 0.01 {
			out[n][0] = c.Left
		} else {
			out = append(out, [2]float64{c.Left, c.Right})
		}
	}
	return out
}
