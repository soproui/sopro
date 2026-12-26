// Package icons provides a small set of original line icons as components.
//
// Each icon is a separate function, so the compiler drops the ones an
// application does not use. Icons are decorative (aria-hidden): the control
// that contains one must carry its own accessible label. They take the
// current text color and scale with the font size.
package icons

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/html"
)

// Icon builds a 24x24 stroked icon from SVG path data. Applications can use
// it to define their own icons in the same style.
func Icon(paths ...string) core.Component {
	svg := html.SVG("svg").Class("sopro-icon").
		Attr("viewBox", "0 0 24 24").
		Attr("fill", "none").
		Attr("stroke", "currentColor").
		Attr("stroke-width", "2").
		Attr("stroke-linecap", "round").
		Attr("stroke-linejoin", "round").
		Attr("aria-hidden", "true").
		Attr("focusable", "false")
	for _, d := range paths {
		svg.Add(html.SVG("path").Attr("d", d))
	}
	return svg
}

// Menu is three horizontal lines.
func Menu() core.Component { return Icon("M4 6h16", "M4 12h16", "M4 18h16") }

// Close is a diagonal cross.
func Close() core.Component { return Icon("M6 6l12 12", "M18 6L6 18") }

// Bell is a notification bell.
func Bell() core.Component {
	return Icon("M6 16v-5a6 6 0 0 1 12 0v5l2 2H4z", "M10 21h4")
}

// ChevronDown points down.
func ChevronDown() core.Component { return Icon("M6 9l6 6 6-6") }

// ChevronLeft returns a chevron pointing left.
func ChevronLeft() core.Component { return Icon("M15 6l-6 6 6 6") }

// Plus returns a plus sign.
func Plus() core.Component { return Icon("M12 5v14", "M5 12h14") }

// Pencil returns a pencil, for editing.
func Pencil() core.Component { return Icon("M4 20h4L19 9l-4-4L4 16z", "M13.5 6.5l4 4") }

// Trash returns a trash can, for deleting.
func Trash() core.Component {
	return Icon("M4 7h16", "M9 7V4h6v3", "M6 7l1 13h10l1-13", "M10 11v6", "M14 11v6")
}

// Users returns two people, for lists of people.
func Users() core.Component {
	return Icon("M9 11a3.5 3.5 0 1 0 0-7a3.5 3.5 0 0 0 0 7z", "M2.5 20a6.5 6.5 0 0 1 13 0",
		"M16 4.3a3.5 3.5 0 0 1 0 6.4", "M18 14.5a6.5 6.5 0 0 1 3.5 5.5")
}

// Filter is a funnel.
func Filter() core.Component { return Icon("M4 5h16l-6.5 7.5V18l-3 1.5v-7z") }

// MoreVertical is three dots, one over the other: more about one thing.
func MoreVertical() core.Component { return Icon("M12 5.5v.01", "M12 12v.01", "M12 18.5v.01") }

// FirstPage points left at a bar: the first of a series.
func FirstPage() core.Component { return Icon("M17 6l-6 6 6 6", "M7 6v12") }

// LastPage points right at a bar: the last of a series.
func LastPage() core.Component { return Icon("M7 6l6 6-6 6", "M17 6v12") }

// ChevronRight points right.
func ChevronRight() core.Component { return Icon("M9 6l6 6-6 6") }

// Search is a magnifying glass.
func Search() core.Component {
	return Icon("M11 4a7 7 0 1 0 0 14a7 7 0 0 0 0-14z", "M16 16l4 4")
}

// User is a head and shoulders.
func User() core.Component {
	return Icon("M12 4a4 4 0 1 0 0 8a4 4 0 0 0 0-8z", "M4 20a8 8 0 0 1 16 0")
}

// Home is a house.
func Home() core.Component { return Icon("M4 11l8-7l8 7v9H4z", "M10 20v-6h4v6") }

// Chart is a bar chart.
func Chart() core.Component { return Icon("M4 20h16", "M7 20v-8", "M12 20V5", "M17 20v-5") }

// Wallet is a wallet with a clasp.
func Wallet() core.Component {
	return Icon("M4 7h14a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H4z", "M4 7V5h12v2", "M16 13.5h.01")
}

// Sun is a sun, for the light color scheme.
func Sun() core.Component {
	return Icon("M12 8a4 4 0 1 0 0 8a4 4 0 0 0 0-8z",
		"M12 2v2", "M12 20v2", "M2 12h2", "M20 12h2",
		"M5 5l1.5 1.5", "M17.5 17.5L19 19", "M5 19l1.5-1.5", "M17.5 6.5L19 5")
}

// Moon is a crescent, for the dark color scheme.
func Moon() core.Component { return Icon("M20 14a8 8 0 1 1-10-10a6.5 6.5 0 0 0 10 10z") }

// Calendar is a month calendar.
func Calendar() core.Component {
	return Icon("M5 5h14v15H5z", "M5 10h14", "M9 3v4", "M15 3v4")
}

// Folder is a closed folder.
func Folder() core.Component { return Icon("M3 6h6l2 2h10v11H3z") }

// File is a sheet of paper.
func File() core.Component { return Icon("M6 3h8l4 4v14H6z", "M14 3v4h4") }

// Book is an open book, for what is read in order: lessons, a manual.
func Book() core.Component {
	return Icon("M12 6c-2-1.3-4.5-2-8-2v14c3.5 0 6 .7 8 2 2-1.3 4.5-2 8-2V4c-3.5 0-6 .7-8 2z", "M12 6v14")
}

// Grid is four squares, for a catalog or a set of things side by side.
func Grid() core.Component {
	return Icon("M4 4h7v7H4z", "M13 4h7v7h-7z", "M4 13h7v7H4z", "M13 13h7v7h-7z")
}

// Code is a pair of angle brackets, for source code and what is written in it.
func Code() core.Component { return Icon("M8 7l-5 5 5 5", "M16 7l5 5-5 5") }

// Copy is two sheets, one over the other, for copying.
func Copy() core.Component {
	return Icon("M9 9h11v11H9z", "M5 15H4V4h11v1")
}

// Download is an arrow into a tray, for what is brought to the device.
func Download() core.Component { return Icon("M12 4v11", "M7 10l5 5 5-5", "M5 20h14") }

// Check is a check mark, for what is done.
func Check() core.Component { return Icon("M5 12l5 5 9-10") }

// Clock is a clock face, for a time.
func Clock() core.Component { return Icon("M12 3a9 9 0 100 18 9 9 0 000-18z", "M12 7v5l3 2") }

// Drop is a drop of paint: colors.
func Drop() core.Component { return Icon("M12 3c4 5 6 8 6 11a6 6 0 0 1-12 0c0-3 2-6 6-11z") }
