package cedate

import (
	"strings"
	"time"
)

// Parse string layout(e.g. 2006-01) to CE Date
func Parse(value string) (time.Time, error) {
	const layout = "2006-01-02"
	date, err := time.Parse(layout, value)
	if err == nil {
		return date, err
	}

	perr, ok := err.(*time.ParseError)
	if !ok {
		return time.Time{}, err
	}

	if perr.LayoutElem != "2006" {
		return time.Time{}, err
	}

	if !strings.HasPrefix(perr.ValueElem, "-") {
		return time.Time{}, err
	}

	value = strings.Replace(value, perr.ValueElem, perr.ValueElem[1:], 1)
	date, derr := time.Parse(layout, value)
	if derr != nil {
		return time.Time{}, err
	}

	return date.AddDate(-2*date.Year(), 0, 0), derr
}

// ParseWithLayout parse string to date with custom layout(e.g. 2006-01) to CE Date
func ParseWithLayout(layout, value string) (time.Time, error) {
	date, err := time.Parse(layout, value)
	if err == nil {
		return date, err
	}

	perr, ok := err.(*time.ParseError)
	if !ok {
		return time.Time{}, err
	}

	if perr.LayoutElem != "2006" {
		return time.Time{}, err
	}

	if !strings.HasPrefix(perr.ValueElem, "-") {
		return time.Time{}, err
	}

	value = strings.Replace(value, perr.ValueElem, perr.ValueElem[1:], 1)
	date, derr := time.Parse(layout, value)
	if derr != nil {
		return time.Time{}, err
	}

	return date.AddDate(-2*date.Year(), 0, 0), derr
}
