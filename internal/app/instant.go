package app

import (
	"time"

	"github.com/tsvsheet/isnow.go/internal/constants"
)

// Zone is the IANA name of a time zone. The empty name is the local zone.
type Zone string

// Location returns the location of a zone. The error of an unknown zone is
// [constants.ErrBadZone].
func (z Zone) Location() (*time.Location, error) {
	if z == "" {
		return time.Local, nil
	}
	loc, err := time.LoadLocation(string(z))
	if err != nil {
		return nil, constants.ErrBadZone.With(err)
	}
	return loc, nil
}

// Instant is the text of an instant: RFC 3339, or a date with or without a time.
type Instant string

// In returns the instant. A text without an offset is a time in the zone. The error
// of any other text is [constants.ErrBadTime].
func (i Instant) In(zone *time.Location) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", time.DateTime, time.DateOnly} {
		if t, err := time.ParseInLocation(layout, string(i), zone); err == nil {
			return t, nil
		}
	}
	return time.Time{}, constants.ErrBadTime.With(nil, string(i))
}
