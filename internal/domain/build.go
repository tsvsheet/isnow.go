package domain

import (
	"strings"

	isnow "github.com/tsvsheet/go-isnow"
)

// Field is the text of one field of a pattern. The empty text is a field that is not
// set.
type Field string

// Fields are the fields that a pattern is built from.
type Fields struct {
	Year, Month, Day     Field
	Weekday              Field
	Hour, Minute, Second Field
	Since, Until         Field
}

// Pattern returns the text of the pattern that the fields describe.
//
// Contract:
//   - B1: the text has all three groups, so a weekday can be a number from 1 (Sunday)
//     to 7.
//   - B2: a field that is not set is "*", with two exceptions. The second is "00". The
//     minute is "00" if the hour is set and the second is not. These are the short forms
//     of the language.
//   - B3: since and until become the bounds ">=" and "<=".
func (f Fields) Pattern() isnow.PatternText {
	minute := Field("*")
	if f.Hour.isSet() && !f.Second.isSet() {
		minute = "00"
	}
	return isnow.PatternText(
		f.Year.or("*") + "/" + f.Month.or("*") + "/" + f.Day.or("*") +
			" " + f.Weekday.or("*") +
			" " + f.Hour.or("*") + ":" + f.Minute.or(minute) + ":" + f.Second.or("00") +
			f.Since.bound(" >=") + f.Until.bound(" <="),
	)
}

// isSet reports whether a field has a text.
func (f Field) isSet() bool { return strings.TrimSpace(string(f)) != "" }

// or returns the field, or the default if the field is not set.
func (f Field) or(value Field) Field {
	if f.isSet() {
		return f
	}
	return value
}

// bound returns the operator and the field, or nothing if the field is not set.
func (f Field) bound(operator Field) Field {
	if f.isSet() {
		return operator + f
	}
	return ""
}
