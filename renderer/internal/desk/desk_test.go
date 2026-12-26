package desk

import (
	"fmt"
	"testing"
)

func TestSplit(t *testing.T) {
	s := "afié"
	got := Split(s, []Cluster{{Start: 0, End: 1, Left: 0, Right: 8}, {Start: 1, End: 3, Left: 8, Right: 20}, {Start: 3, End: 5, Left: 20, Right: 28}})
	if want := "[{0 1 0 8 false} {1 2 8 14 false} {2 3 14 20 false} {3 5 20 28 false}]"; fmt.Sprint(got) != want {
		t.Errorf("got  %v\nwant %s", got, want)
	}
	// Lam and alef, from right to left.
	got = Split("لا", []Cluster{{Start: 0, End: 4, Left: 0, Right: 10, RTL: true}})
	if want := "[{0 2 5 10 true} {2 4 0 5 true}]"; fmt.Sprint(got) != want {
		t.Errorf("got  %v\nwant %s", got, want)
	}
	// An accent belongs to its letter.
	if got = Split("e\u0301", []Cluster{{Start: 0, End: 3, Right: 8}}); len(got) != 1 {
		t.Error(got)
	}
}

func TestTrim(t *testing.T) {
	pix := make([]byte, 5*4*4)
	pix[(2*5+3)*4+3] = 9
	if g := Trim(pix, 5, 4, 1, 3); g.Left != 2 || g.Top != -1 || g.W != 1 || g.H != 1 || g.Pix[3] != 9 {
		t.Errorf("%+v", g)
	}
	if g := Trim(make([]byte, 5*4*4), 5, 4, 0, 0); g.W != 0 {
		t.Errorf("%+v", g)
	}
}
