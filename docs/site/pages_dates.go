//go:build js && wasm

package main

import "strconv"

// datesState is what the playground of a control of dates shows: see
// comp_dates.go.
type datesState struct {
	control, locale   string
	weekends, presets bool
}

// weekend reports whether a date as YYYY-MM-DD is a Saturday or a Sunday.
func weekend(iso string) bool {
	y, _ := strconv.Atoi(iso[:4])
	m, _ := strconv.Atoi(iso[5:7])
	d, _ := strconv.Atoi(iso[8:])
	// Zeller's congruence: 0 is Saturday and 1 is Sunday.
	if m < 3 {
		m += 12
		y--
	}
	h := (d + 13*(m+1)/5 + y + y/4 - y/100 + y/400) % 7
	return h < 2
}
