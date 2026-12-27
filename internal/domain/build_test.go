package domain_test

import (
	"testing"

	"github.com/tsvsheet/isnow.go/internal/domain"
)

func TestFields_Pattern(t *testing.T) {
	for want, fields := range map[string]domain.Fields{
		"*/*/* * *:*:00":                         {},
		"*/*/* * 12:00:00":                       {Hour: "12"},
		"*/*/* * *:30:00":                        {Minute: "30"},
		"*/*/* * *:*:15":                         {Second: "15"},
		"*/*/* * 12:*:15":                        {Hour: "12", Second: "15"},
		"*/*/* * 12:30:15":                       {Hour: "12", Minute: "30", Second: "15"},
		"2026/12/25 * *:*:00":                    {Year: "2026", Month: "12", Day: "25"},
		"*/*/* Tuesday *:*:00":                   {Weekday: "3"},
		"*/*/* !Tuesday *:*:00":                  {Weekday: "!3"},
		"*/*/* Monday-Friday-[1] 09:00:00":       {Weekday: "2-6-[1]", Hour: "9"},
		"*/*/* Sunday,Saturday *:*:00":           {Weekday: "1,7"},
		"*/*/* Monday,Wednesday,Friday 12:00:00": {Weekday: "M,W,F", Hour: "12"},
		"*/*/* Thursday+[4] *:*:00":              {Weekday: "Th+[4]"},
		"*/*/* * *:0+[15]:00":                    {Hour: " ", Minute: "0+[15]"},
		"*/*/* * 12:00:00 >=2011/*/* * *:*:* <=2016/*/* * *:*:*": {
			Hour: "12", Since: "2011", Until: "2016",
		},
		// A field with only spaces is not set.
		"2026/*/* * *:*:00": {Year: "2026", Hour: " ", Since: " ", Until: "\t"},
	} {
		if got := parse(t, fields.Pattern()).Canonical(); got != want {
			t.Errorf("%+v = %q (from %q), want %q", fields, got, fields.Pattern(), want)
		}
	}
}
