package host

import "time"

// SetTimeZone makes the time zone called name, which now is so many seconds
// east of UTC, time.Local. Go cannot tell what it is on a phone, and would
// take it to be UTC.
func SetTimeZone(name string, east int) {
	if l, err := time.LoadLocation(name); err == nil && name != "" {
		time.Local = l
		return
	}
	time.Local = time.FixedZone(name, east)
}
