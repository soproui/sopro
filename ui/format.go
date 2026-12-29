package ui

import (
	"strings"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

// FormatNumber writes a number with this many decimals, up to six, and the
// separators of the locale: 1234.5 with one decimal is "1,234.5" in English
// and "1.234,5" in Portuguese. What is not a number is written as "".
func FormatNumber(v float64, decimals int) string {
	if v != v || v-v != 0 { // NaN and the infinities
		return ""
	}
	decimals = min(max(decimals, 0), 6)
	sign := ""
	if v < 0 {
		sign, v = "-", -v
	}
	// An int64 holds eighteen digits, and a float says no more than
	// seventeen: decimals that do not fit are zeros, and so is the end of a
	// number that is larger still.
	pow := func(n int) float64 {
		p := 1.0
		for range n {
			p *= 10
		}
		return p
	}
	zeros, tail := "", ""
	for decimals > 0 && v*pow(decimals) >= 1e18 {
		decimals--
		zeros += "0"
	}
	scaled := v * pow(decimals)
	for scaled >= 1e18 {
		scaled /= 1000
		tail += locale.Group + "000"
	}
	n := int64(scaled + .5)
	out := formatAmount(n, decimals, locale.Decimal, locale.Group) + tail
	if zeros != "" {
		if decimals == 0 {
			out += locale.Decimal
		}
		out += zeros
	}
	if n == 0 {
		sign = ""
	}
	return sign + out
}

// FormatNumberUpTo is FormatNumber without the zeros at the end: with one
// decimal, 1.5 is "1.5" and 1 is "1".
func FormatNumberUpTo(v float64, decimals int) string {
	out := FormatNumber(v, decimals)
	if decimals <= 0 || out == "" {
		return out
	}
	for out[len(out)-1] == '0' {
		out = out[:len(out)-1]
	}
	return strings.TrimSuffix(out, locale.Decimal)
}

// FormatDate writes the date of a moment, in seconds since 1970, where the
// user is and in the format of the locale. Zero is no date, and is "".
func FormatDate(unix int64) string {
	if unix == 0 {
		return ""
	}
	y, m, d, _, _, _ := dom.LocalTime(unix)
	return locale.Date.format(date{y, m, d})
}

// FormatDateTime writes the date and the time of a moment, in seconds since
// 1970, where the user is: "01/03/2026 14:30". Zero is no date, and is "".
func FormatDateTime(unix int64) string {
	if unix == 0 {
		return ""
	}
	return FormatDate(unix) + " " + FormatTime(unix)
}

// FormatDateTimeSeconds is FormatDateTime with the seconds, for a log.
func FormatDateTimeSeconds(unix int64) string {
	if unix == 0 {
		return ""
	}
	return FormatDate(unix) + " " + FormatTimeSeconds(unix)
}

// FormatTime writes the time of day of a moment, in seconds since 1970, where
// the user is: "14:30". Zero is no date, and is "".
func FormatTime(unix int64) string {
	if unix == 0 {
		return ""
	}
	_, _, _, h, m, _ := dom.LocalTime(unix)
	return pad(h, 2) + ":" + pad(m, 2)
}

// FormatTimeSeconds is FormatTime with the seconds: "14:30:05".
func FormatTimeSeconds(unix int64) string {
	if unix == 0 {
		return ""
	}
	_, _, _, _, _, s := dom.LocalTime(unix)
	return FormatTime(unix) + ":" + pad(s, 2)
}

// FormatWeekday writes the day of the week of a moment, in seconds since
// 1970, where the user is: "Monday". Zero is no date, and is "".
func FormatWeekday(unix int64) string {
	if unix == 0 {
		return ""
	}
	y, m, d, _, _, _ := dom.LocalTime(unix)
	return locale.Date.DayNames[date{y, m, d}.weekday()]
}

// ParseTime reads a date or a time as servers write them in JSON, such as
// "2026-03-01T14:30:00Z", into the seconds the functions above take. A text
// without a time zone is a time where the user is. ok is false for a text
// that is not a time.
//
// It costs nothing beside the browser's own reader; package time, with the
// same work, adds tens of kilobytes to an application.
func ParseTime(text string) (unix int64, ok bool) { return dom.ParseTime(text) }

// Below follows whether the viewport is narrower than the breakpoint, until
// sc is disposed. It is for what CSS cannot do, such as building a list in
// place of a grid; what only hides or stacks belongs in the responsive
// properties, which run no code.
func Below(sc *reactive.Scope, bp Breakpoint) reactive.Value[bool] {
	query := MediaBelow(bp)
	below := reactive.NewSignal(dom.MatchMedia(query))
	off := dom.OnMediaChange(query, func(matches bool) { below.Set(matches) })
	if sc != nil {
		sc.OnCleanup(off)
	}
	return below
}
