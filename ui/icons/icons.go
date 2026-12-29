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
func MoreVertical() core.Component { return Icon("M12 5v1", "M12 11.5v1", "M12 18v1") }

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

// Eye is an open eye, for what is shown.
func Eye() core.Component {
	return Icon("M2 12c3-5 6-7 10-7s7 2 10 7c-3 5-6 7-10 7s-7-2-10-7z", "M12 9a3 3 0 100 6 3 3 0 000-6z")
}

// EyeOff is an eye with a line across it, for what is hidden.
func EyeOff() core.Component {
	return Icon("M2 12c3-5 6-7 10-7s7 2 10 7c-3 5-6 7-10 7s-7-2-10-7z", "M12 9a3 3 0 100 6 3 3 0 000-6z", "M4 4l16 16")
}

// ChevronUp points up.
func ChevronUp() core.Component {
	return Icon("M6 15l6-6 6 6")
}

// ArrowUp is an arrow up.
func ArrowUp() core.Component {
	return Icon("M12 20V4", "M6 10l6-6 6 6")
}

// ArrowDown is an arrow down.
func ArrowDown() core.Component {
	return Icon("M12 4v16", "M6 14l6 6 6-6")
}

// ArrowLeft is an arrow to the left.
func ArrowLeft() core.Component {
	return Icon("M20 12H4", "M10 6l-6 6 6 6")
}

// ArrowRight is an arrow to the right.
func ArrowRight() core.Component {
	return Icon("M4 12h16", "M14 6l6 6-6 6")
}

// Minus is a minus sign.
func Minus() core.Component {
	return Icon("M5 12h14")
}

// MoreHorizontal is three dots in a line, for more actions.
func MoreHorizontal() core.Component {
	return Icon("M4.5 12h1", "M11.5 12h1", "M18.5 12h1")
}

// Refresh is two arrows in a circle, to load again.
func Refresh() core.Component {
	return Icon("M20 11a8 8 0 0 0-14.5-4L4 9", "M4 4v5h5", "M4 13a8 8 0 0 0 14.5 4l1.5-2", "M20 20v-5h-5")
}

// Undo is an arrow that turns back.
func Undo() core.Component {
	return Icon("M9 14l-5-5 5-5", "M4 9h10a6 6 0 0 1 0 12h-3")
}

// Redo is an arrow that turns forward.
func Redo() core.Component {
	return Icon("M15 14l5-5-5-5", "M20 9H10a6 6 0 0 0 0 12h3")
}

// Upload is an arrow leaving a tray.
func Upload() core.Component {
	return Icon("M12 16V4", "M7 9l5-5 5 5", "M4 16v4h16v-4")
}

// Save is a floppy disk.
func Save() core.Component {
	return Icon("M4 4h12l4 4v12H4z", "M8 4v5h7V4", "M8 20v-6h8v6")
}

// Printer is a printer.
func Printer() core.Component {
	return Icon("M7 9V3h10v6", "M7 18H4V9h16v9h-3", "M7 14h10v7H7z")
}

// ExternalLink is an arrow leaving a box, for what opens elsewhere.
func ExternalLink() core.Component {
	return Icon("M14 4h6v6", "M20 4l-9 9", "M18 14v6H4V6h6")
}

// Link is two links of a chain.
func Link() core.Component {
	return Icon("M10 14a4 4 0 0 0 5.7 0l3.5-3.5a4 4 0 0 0-5.7-5.7L12 6.3", "M14 10a4 4 0 0 0-5.7 0l-3.5 3.5a4 4 0 0 0 5.7 5.7l1.5-1.5")
}

// Paperclip is a paper clip, for attachments.
func Paperclip() core.Component {
	return Icon("M20 11l-8.5 8.5a5 5 0 0 1-7-7L13 4a3.3 3.3 0 0 1 4.7 4.7L9.2 17a1.7 1.7 0 0 1-2.4-2.4L14 7.5")
}

// Mail is an envelope.
func Mail() core.Component {
	return Icon("M3 5h18v14H3z", "M3 7l9 6 9-6")
}

// Phone is a telephone.
func Phone() core.Component {
	return Icon("M5 3h4l2 5-2.5 1.5a11 11 0 0 0 6 6L16 13l5 2v4a2 2 0 0 1-2 2A16 16 0 0 1 3 5a2 2 0 0 1 2-2z")
}

// Message is a speech balloon.
func Message() core.Component {
	return Icon("M4 4h16v13H9l-5 4z")
}

// Send is a paper plane.
func Send() core.Component {
	return Icon("M21 3L10 14", "M21 3l-7 18-4-7-7-4z")
}

// Lock is a closed padlock.
func Lock() core.Component {
	return Icon("M5 11h14v10H5z", "M8 11V7a4 4 0 0 1 8 0v4")
}

// Unlock is an open padlock.
func Unlock() core.Component {
	return Icon("M5 11h14v10H5z", "M8 11V7a4 4 0 0 1 7.7-1.5")
}

// Key is a key.
func Key() core.Component {
	return Icon("M12 15a4 4 0 1 1-8 0 4 4 0 0 1 8 0z", "M11 12l9-9", "M16 7l3 3")
}

// Shield is a shield, for security.
func Shield() core.Component {
	return Icon("M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z")
}

// ShieldCheck is a shield with a check mark.
func ShieldCheck() core.Component {
	return Icon("M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z", "M9 12l2 2 4-4")
}

// Settings is three sliders.
func Settings() core.Component {
	return Icon("M4 6h9", "M17 6h3", "M15 4v4", "M4 12h3", "M11 12h9", "M9 10v4", "M4 18h11", "M19 18h1", "M17 16v4")
}

// Tool is a wrench.
func Tool() core.Component {
	return Icon("M14.5 6.5a4.5 4.5 0 0 1 6-1l-3 3 1.5 1.5 3-3a4.5 4.5 0 0 1-6.5 5L8 19.5a2.1 2.1 0 0 1-3-3l7.5-7.5a4.5 4.5 0 0 1 2-2.5z")
}

// Info is a letter i in a circle.
func Info() core.Component {
	return Icon("M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0z", "M12 11v5", "M12 8h.01")
}

// Help is a question mark in a circle.
func Help() core.Component {
	return Icon("M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0z", "M9.5 9.5a2.5 2.5 0 1 1 3.5 2.3c-.7.3-1 .8-1 1.7", "M12 16.5h.01")
}

// Warning is an exclamation mark in a triangle.
func Warning() core.Component {
	return Icon("M12 4l9 16H3z", "M12 10v4", "M12 17h.01")
}

// CheckCircle is a check mark in a circle.
func CheckCircle() core.Component {
	return Icon("M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0z", "M8 12l3 3 5-6")
}

// CloseCircle is a cross in a circle.
func CloseCircle() core.Component {
	return Icon("M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0z", "M9 9l6 6", "M15 9l-6 6")
}

// Ban is a circle with a line through it.
func Ban() core.Component {
	return Icon("M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0z", "M5.7 5.7l12.6 12.6")
}

// Star is a star.
func Star() core.Component {
	return Icon("M12 3l2.8 5.7 6.2.9-4.5 4.4 1.1 6.2L12 17.3l-5.6 2.9 1.1-6.2L3 9.6l6.2-.9z")
}

// Heart is a heart.
func Heart() core.Component {
	return Icon("M12 20l-7.5-7.5a4.8 4.8 0 0 1 7.5-6 4.8 4.8 0 0 1 7.5 6z")
}

// Flag is a flag.
func Flag() core.Component {
	return Icon("M5 21V4", "M5 4h13l-3 4.5 3 4.5H5")
}

// Bookmark is a bookmark.
func Bookmark() core.Component {
	return Icon("M6 3h12v18l-6-5-6 5z")
}

// Tag is a price tag.
func Tag() core.Component {
	return Icon("M3 3h9l9 9-9 9-9-9z", "M7.5 7.5h.01")
}

// Hash is a number sign.
func Hash() core.Component {
	return Icon("M9 4L7 20", "M17 4l-2 16", "M4 9h16", "M4 15h16")
}

// Percent is a percent sign.
func Percent() core.Component {
	return Icon("M19 5L5 19", "M9 7a2 2 0 1 1-4 0 2 2 0 0 1 4 0z", "M19 17a2 2 0 1 1-4 0 2 2 0 0 1 4 0z")
}

// Cart is a shopping cart.
func Cart() core.Component {
	return Icon("M3 4h3l2.5 11H18l2-8H7", "M9 20h.01", "M17 20h.01")
}

// Package is a box.
func Package() core.Component {
	return Icon("M12 3l8 4.5v9L12 21l-8-4.5v-9z", "M4 7.5l8 4.5 8-4.5", "M12 12v9")
}

// Truck is a truck.
func Truck() core.Component {
	return Icon("M3 6h11v11H3z", "M14 10h4l3 3v4h-7", "M7 20h.01", "M17 20h.01")
}

// Receipt is a receipt.
func Receipt() core.Component {
	return Icon("M5 3h14v18l-3-2-2 2-2-2-2 2-2-2-3 2z", "M9 8h6", "M9 12h6")
}

// CreditCard is a credit card.
func CreditCard() core.Component {
	return Icon("M3 5h18v14H3z", "M3 10h18", "M7 15h3")
}

// Money is a bank note.
func Money() core.Component {
	return Icon("M3 6h18v12H3z", "M14.5 12a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0z", "M6 9h.01", "M18 15h.01")
}

// Briefcase is a briefcase.
func Briefcase() core.Component {
	return Icon("M3 8h18v12H3z", "M9 8V4h6v4", "M3 13h18")
}

// Building is a building.
func Building() core.Component {
	return Icon("M5 21V3h14v18", "M3 21h18", "M9 7h.01", "M15 7h.01", "M9 11h.01", "M15 11h.01", "M10 21v-5h4v5")
}

// MapPin is a point on a map.
func MapPin() core.Component {
	return Icon("M12 21c4-4.5 7-8 7-11a7 7 0 0 0-14 0c0 3 3 6.5 7 11z", "M14.5 10a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0z")
}

// Globe is the globe, for a site or a language.
func Globe() core.Component {
	return Icon("M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0z", "M3 12h18", "M12 3c3 3 3.5 6 3.5 9s-.5 6-3.5 9c-3-3-3.5-6-3.5-9s.5-6 3.5-9z")
}

// Image is a picture.
func Image() core.Component {
	return Icon("M3 4h18v16H3z", "M3 17l5-5 4 4 3-3 6 5", "M15 8.5h.01")
}

// Camera is a camera.
func Camera() core.Component {
	return Icon("M3 7h5l2-3h4l2 3h5v13H3z", "M15.5 13a3.5 3.5 0 1 1-7 0 3.5 3.5 0 0 1 7 0z")
}

// Play is the triangle that starts.
func Play() core.Component {
	return Icon("M7 4l13 8-13 8z")
}

// Pause is two bars.
func Pause() core.Component {
	return Icon("M8 5v14", "M16 5v14")
}

// Stop is a square.
func Stop() core.Component {
	return Icon("M6 6h12v12H6z")
}

// Power is the sign of a power button.
func Power() core.Component {
	return Icon("M12 3v9", "M6.3 7a8 8 0 1 0 11.4 0")
}

// LogIn is an arrow entering a door.
func LogIn() core.Component {
	return Icon("M14 4h6v16h-6", "M3 12h12", "M10 7l5 5-5 5")
}

// LogOut is an arrow leaving a door.
func LogOut() core.Component {
	return Icon("M10 4H4v16h6", "M9 12h12", "M16 7l5 5-5 5")
}

// UserPlus is a person with a plus sign.
func UserPlus() core.Component {
	return Icon("M13 8a4 4 0 1 1-8 0 4 4 0 0 1 8 0z", "M2 21a7 7 0 0 1 14 0", "M19 8v6", "M16 11h6")
}

// Server is two machines of a rack.
func Server() core.Component {
	return Icon("M4 4h16v6H4z", "M4 14h16v6H4z", "M8 7h.01", "M8 17h.01")
}

// Database is a cylinder.
func Database() core.Component {
	return Icon("M20 6c0 1.7-3.6 3-8 3S4 7.7 4 6s3.6-3 8-3 8 1.3 8 3z", "M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6", "M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3")
}

// HardDrive is a disk.
func HardDrive() core.Component {
	return Icon("M6 5h12l3 8v6H3v-6z", "M3 13h18", "M7 16h.01")
}

// Monitor is the screen of a computer.
func Monitor() core.Component {
	return Icon("M3 4h18v12H3z", "M12 16v4", "M8 20h8")
}

// Smartphone is a telephone with a screen.
func Smartphone() core.Component {
	return Icon("M7 3h10v18H7z", "M12 18h.01")
}

// Network is three machines joined.
func Network() core.Component {
	return Icon("M9 3h6v5H9z", "M3 16h6v5H3z", "M15 16h6v5h-6z", "M12 8v4", "M6 16v-4h12v4")
}

// Wifi is waves of a wireless network.
func Wifi() core.Component {
	return Icon("M2.5 9.5a14 14 0 0 1 19 0", "M5.5 13a9.5 9.5 0 0 1 13 0", "M8.5 16.3a5 5 0 0 1 7 0", "M12 20h.01")
}

// Cloud is a cloud.
func Cloud() core.Component {
	return Icon("M7 19a4.5 4.5 0 0 1-.5-9 6 6 0 0 1 11.5 1.5A3.8 3.8 0 0 1 17.5 19z")
}

// Terminal is a prompt.
func Terminal() core.Component {
	return Icon("M3 4h18v16H3z", "M7 9l3 3-3 3", "M13 15h4")
}

// List is lines with their marks.
func List() core.Component {
	return Icon("M9 6h11", "M9 12h11", "M9 18h11", "M4 6h.01", "M4 12h.01", "M4 18h.01")
}

// Table is a table.
func Table() core.Component {
	return Icon("M3 4h18v16H3z", "M3 10h18", "M9 10v10")
}

// Columns is two columns.
func Columns() core.Component {
	return Icon("M3 4h18v16H3z", "M12 4v16")
}

// Layers is sheets one over the other.
func Layers() core.Component {
	return Icon("M12 3l9 5-9 5-9-5z", "M3 13l9 5 9-5")
}

// Maximize is four corners, to fill the screen.
func Maximize() core.Component {
	return Icon("M4 9V4h5", "M15 4h5v5", "M20 15v5h-5", "M9 20H4v-5")
}

// Trend is a line that goes up.
func Trend() core.Component {
	return Icon("M3 17l6-6 4 4 8-9", "M15 6h6v6")
}

// Activity is a pulse.
func Activity() core.Component {
	return Icon("M3 12h4l3-8 4 16 3-8h4")
}

// Archive is a box with a lid.
func Archive() core.Component {
	return Icon("M3 4h18v5H3z", "M5 9v11h14V9", "M10 13h4")
}

// FilePlus is a sheet with a plus sign.
func FilePlus() core.Component {
	return Icon("M6 3h8l4 4v14H6z", "M12 11v6", "M9 14h6")
}

// FolderPlus is a folder with a plus sign.
func FolderPlus() core.Component {
	return Icon("M3 6h7l2 2h9v11H3z", "M12 11v5", "M9.5 13.5h5")
}

// FolderOpen is an open folder.
func FolderOpen() core.Component {
	return Icon("M3 19V6h7l2 2h7v3", "M3 19l3-8h16l-3 8z")
}

// Share is a point joined to two others.
func Share() core.Component {
	return Icon("M9 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0z", "M21 6a3 3 0 1 1-6 0 3 3 0 0 1 6 0z", "M21 18a3 3 0 1 1-6 0 3 3 0 0 1 6 0z", "M8.7 10.7l6.6-3.4", "M8.7 13.3l6.6 3.4")
}

// Bolt is a lightning, for what is automatic.
func Bolt() core.Component {
	return Icon("M13 3L5 14h6l-1 7 8-11h-6z")
}
