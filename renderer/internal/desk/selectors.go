package desk

import "strings"

// selectors are what a Mac calls the things to do in a text field. Which keys
// do them is up to the user, there. Those not here are for the UI.
var selectors = map[string]Command{
	"moveLeft:": MoveLeft, "moveRight:": MoveRight, "moveBackward:": MoveLeft, "moveForward:": MoveRight,
	"moveUp:": MoveUp, "moveDown:": MoveDown,
	"moveWordLeft:": MoveWordLeft, "moveWordRight:": MoveWordRight, "moveWordBackward:": MoveWordLeft, "moveWordForward:": MoveWordRight,
	"moveToLeftEndOfLine:": MoveLineStart, "moveToRightEndOfLine:": MoveLineEnd,
	"moveToBeginningOfLine:": MoveLineStart, "moveToEndOfLine:": MoveLineEnd,
	"moveToBeginningOfParagraph:": MoveLineStart, "moveToEndOfParagraph:": MoveLineEnd,
	"moveParagraphBackward:": MoveUp, "moveParagraphForward:": MoveDown,
	"moveToBeginningOfDocument:": MoveStart, "moveToEndOfDocument:": MoveEnd,
	"scrollToBeginningOfDocument:": MoveStart, "scrollToEndOfDocument:": MoveEnd,
	"pageUp:": MovePageUp, "pageDown:": MovePageDown, "scrollPageUp:": MovePageUp, "scrollPageDown:": MovePageDown,
	"deleteBackward:": DeleteBack, "deleteForward:": DeleteForward, "deleteBackwardByDecomposingPreviousCharacter:": DeleteBack,
	"deleteWordBackward:": DeleteWordBack, "deleteWordForward:": DeleteWordForward,
	"deleteToBeginningOfLine:": DeleteLineBack, "deleteToEndOfLine:": DeleteLineForward,
	"deleteToBeginningOfParagraph:": DeleteLineBack, "deleteToEndOfParagraph:": DeleteLineForward,
	"insertNewline:": Newline, "insertLineBreak:": Newline, "insertParagraphSeparator:": Newline, "insertNewlineIgnoringFieldEditor:": Newline,
	"selectAll:": SelectAll, "cut:": Cut, "copy:": Copy, "paste:": Paste, "undo:": Undo, "redo:": Redo,
}

// Selector does what a Mac calls by name, and reports whether that is known.
func (h *Host) Selector(name string) bool {
	switch name {
	case "insertTab:":
		return h.KeyDown(KeyTab, 0)
	case "insertBacktab:":
		return h.KeyDown(KeyTab, Shift)
	case "cancelOperation:":
		return h.KeyDown(KeyEscape, 0)
	}
	name, extend := strings.CutSuffix(name, "AndModifySelection:")
	if extend {
		name += ":"
	}
	c, ok := selectors[name]
	return ok && h.Command(c, extend)
}
