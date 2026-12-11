package host

import (
	"testing"
	"time"
)

func TestSetTimeZone(t *testing.T) {
	was := time.Local
	defer func() { time.Local = was }()
	summer := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	winter := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	SetTimeZone("America/New_York", -5*3600)
	if summer.Local().Hour() != 8 || winter.Local().Hour() != 7 {
		t.Errorf("in New York noon is %v and %v", summer.Local(), winter.Local())
	}
	for _, name := range []string{"Nowhere/Land", ""} {
		SetTimeZone(name, 3600+1800)
		if l := winter.Local(); l.Hour() != 13 || l.Minute() != 30 {
			t.Errorf("in %q noon is %v", name, l)
		}
	}
}
