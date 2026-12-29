package ui

import (
	"strconv"
	"strings"
)

// Locale holds what the components say and how they write dates and
// numbers. Set one with SetLocale; English is the default. Texts given to
// one component (Labels, CloseLabel, …) still win over the locale.
//
// To make a locale, copy English and change it, so that a text added to a
// later version keeps its English value instead of being empty:
//
//	mine := ui.English
//	mine.Cancel = "Abbrechen"
//	ui.SetLocale(&mine)
//
// Ready locales other than English live in their own packages, such as
// locale/ptbr, so that an application ships only the one it uses.
type Locale struct {
	// Date is the format of dates and the names of months and days.
	Date DateLocale
	// Decimal and Group are the separators of numbers: "." and "," in
	// English, "," and "." in Portuguese.
	Decimal, Group string
	// Currency is the symbol CurrencyInput shows, such as "R$". Empty
	// shows none.
	Currency string

	// Buttons.
	Close, Dismiss, Confirm, Cancel, Clear string
	// Resize names the bar between the panes of a SplitPane.
	Resize string
	// ColorShade, ColorHue and ColorCode name the parts of a ColorPicker:
	// the area of how vivid and how light a color is, the bar of its hue
	// and the field of its code.
	ColorShade, ColorHue, ColorCode string
	// Loading names a spinner.
	Loading string
	// ShowPassword names the button of PasswordInput.
	ShowPassword string
	// TypeToConfirm is the label of the field of ConfirmDialog.Typed.
	TypeToConfirm func(name string) string
	// LogView: the levels, in the order information, warning, error and
	// debug; the button that leads back to the end, without and with new
	// lines; and the button that copies the lines, before and after.
	LogLevels    [4]string
	LogToEnd     string
	LogNewLines  func(n int) string
	Copy, Copied string
	// Retry is the button that asks again for what could not be loaded.
	Retry string
	// TimePicker and DateTimePicker: the button that opens the times, and
	// the names of the two parts of a date with a time.
	ChooseTime, DatePart, TimePart string
	// Combobox and MultiSelect.
	NoResults string
	Remove    func(label string) string
	// Pagination.
	Pagination, PreviousPage, NextPage string
	PageOf                             func(page, pages int) string
	// The filter and the menu in the title of a column of a grid. The
	// conditions are, in order: contains, starts with, ends with, is equal
	// to, does not contain; and is equal to, at least, greater than, at
	// most, less than, between.
	FilterColumn, ColumnMenu                              func(title string) string
	FilterApply, FilterCondition, FilterValue, FilterUpTo string
	FilterAny                                             string
	TextConditions                                        [5]string
	NumberConditions                                      [6]string
	SortAscending, SortDescending                         string
	PinToStart, PinToEnd, Unpin, HideColumn               string
	// The grouping of the rows of a grid: the invitation in the band over
	// the titles, and the two items of the menu of a column.
	GroupHint, GroupByColumn, Ungroup string
	// The buttons of a row that is edited in place; the one that gives up
	// is Cancel.
	EditRow, SaveRow string
	// The pages as numbers, the ends, the size of a page and what it shows.
	FirstPage, LastPage, ItemsPerPage string
	PageNumber                        func(page int) string
	ItemsOf                           func(from, to, total int) string
	// EndlessRows: the button under the rows.
	LoadMore string
	// WorkspaceTabs: the menu of a tab.
	CloseOthers, CloseAll string
	// Stepper: what is read after the title of a step.
	StepDone, StepInvalid string
	// DataGrid.
	SelectAllRows, SelectRow, ShowDetails string
	// FileUpload: what the drop zone says, and why a file was left out.
	ChooseFiles     string
	FileTooLarge    func(name, limit string) string
	FileNotAccepted func(name string) string
	// Admin kit landmarks.
	MainNavigation, Breadcrumb, Sidebar string
	Notifications                       func(unread int) string
}

// English is the default locale. Dates are written as 2026-03-21.
var English = Locale{
	Date: DateLocale{
		Months:   [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
		Weekdays: [7]string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"},
		DayNames: [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
		Order:    "ymd", Sep: "-",
		Open: "Choose date", Previous: "Previous month", Next: "Next month",
	},
	Decimal: ".", Group: ",",
	Close: "Close", Dismiss: "Dismiss", Confirm: "Confirm", Cancel: "Cancel", Clear: "Clear",
	Resize:     "Resize",
	ColorShade: "Saturation and brightness", ColorHue: "Hue", ColorCode: "Color code",
	Loading:       "Loading",
	ShowPassword:  "Show password",
	TypeToConfirm: func(name string) string { return "Type " + name + " to confirm" },
	Retry:         "Try again",
	LogLevels:     [4]string{"Info", "Warning", "Error", "Debug"},
	LogToEnd:      "To the end",
	LogNewLines: func(n int) string {
		if n == 1 {
			return "1 new line"
		}
		return strconv.Itoa(n) + " new lines"
	},
	Copy: "Copy", Copied: "Copied",
	ChooseTime: "Choose time", DatePart: "Date", TimePart: "Time",
	NoResults:  "No results",
	Remove:     func(label string) string { return "Remove " + label },
	Pagination: "Pagination", PreviousPage: "Previous page", NextPage: "Next page",
	PageOf: func(page, pages int) string {
		return "Page " + strconv.Itoa(page) + " of " + strconv.Itoa(pages)
	},
	FilterColumn: func(title string) string { return "Filter " + title },
	ColumnMenu:   func(title string) string { return "Options of " + title },
	FilterApply:  "Filter", FilterCondition: "Condition", FilterValue: "Value", FilterUpTo: "Up to", FilterAny: "Any",
	TextConditions:   [5]string{"Contains", "Starts with", "Ends with", "Is equal to", "Does not contain"},
	NumberConditions: [6]string{"Is equal to", "At least", "Greater than", "At most", "Less than", "Between"},
	SortAscending:    "Sort ascending", SortDescending: "Sort descending",
	PinToStart: "Pin to the start", PinToEnd: "Pin to the end", Unpin: "Unpin", HideColumn: "Hide the column",
	GroupHint: "Drag a column title here to group by it", GroupByColumn: "Group by this column", Ungroup: "Stop grouping by this column",
	EditRow: "Edit the row", SaveRow: "Save",
	FirstPage: "First page", LastPage: "Last page", ItemsPerPage: "items per page",
	PageNumber: func(page int) string { return "Page " + strconv.Itoa(page) },
	ItemsOf: func(from, to, total int) string {
		if total == 0 {
			return "No items"
		}
		return strconv.Itoa(from) + " - " + strconv.Itoa(to) + " of " + strconv.Itoa(total) + " items"
	},
	LoadMore:    "Load more",
	CloseOthers: "Close others", CloseAll: "Close all",
	StepDone: "completed", StepInvalid: "needs attention",
	SelectAllRows: "Select all rows", SelectRow: "Select row", ShowDetails: "Show details",
	ChooseFiles:     "Choose a file or drop it here",
	FileTooLarge:    func(name, limit string) string { return name + " is larger than " + limit },
	FileNotAccepted: func(name string) string { return name + " is not of an accepted type" },
	MainNavigation:  "Main", Breadcrumb: "Breadcrumb", Sidebar: "Sidebar",
	Notifications: func(unread int) string {
		if unread == 0 {
			return "Notifications"
		}
		return "Notifications, " + strconv.Itoa(unread) + " unread"
	},
}

var locale = &English

// SetLocale makes l the locale of the application. Call it before building
// the interface: a component reads the locale when it is created, so what
// is already on screen keeps the texts it has. To change language while
// running, set the locale and build the screen again, for example by
// keying a core.Switch on the language.
func SetLocale(l *Locale) {
	if l == nil {
		l = &English
	}
	locale = l
}

// CurrentLocale returns the locale set by SetLocale.
func CurrentLocale() *Locale { return locale }

// FormatDate writes a date held as YYYY-MM-DD in the format of the locale:
// "2026-03-21" is "21/03/2026" in Portuguese. Text that is not a date is
// returned unchanged, so an empty value stays empty.
func (l *Locale) FormatDate(iso string) string {
	d := parseISO(iso)
	if !d.valid() {
		return iso
	}
	return l.Date.format(d)
}

// ParseDate reads a date written in the format of the locale and returns
// it as YYYY-MM-DD, or "" when the text is not a date.
func (l *Locale) ParseDate(text string) string {
	return parseParts(text, l.Date.Sep, l.Date.Order).iso()
}

// FormatNumber writes n with the group separator of the locale: 1234567 is
// "1,234,567" in English.
func (l *Locale) FormatNumber(n int64) string { return l.FormatAmount(n, 0) }

// FormatAmount writes an amount held in the smallest unit of a currency,
// with that many decimal places: FormatAmount(123450, 2) is "1,234.50" in
// English and "1.234,50" in Portuguese. Money is never a float.
func (l *Locale) FormatAmount(amount int64, decimals int) string {
	return formatAmount(amount, decimals, l.Decimal, l.Group)
}

func formatAmount(amount int64, decimals int, decimal, group string) string {
	neg := amount < 0
	if neg {
		amount = -amount
	}
	digits := strconv.FormatInt(amount, 10)
	for len(digits) <= decimals {
		digits = "0" + digits
	}
	whole, frac := digits[:len(digits)-decimals], digits[len(digits)-decimals:]
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	for i := 0; i < len(whole); i++ {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteString(group)
		}
		b.WriteByte(whole[i])
	}
	if decimals > 0 {
		b.WriteString(decimal)
		b.WriteString(frac)
	}
	return b.String()
}
