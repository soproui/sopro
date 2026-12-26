package ui

import (
	"strings"

	"github.com/soproui/sopro/dom"
)

// CSVColumn is one column of a CSV: its title and the text of a row in it.
type CSVColumn[T any] struct {
	Title string
	Value func(row T) string
	// Raw writes the values as they are. Without it a value that a
	// spreadsheet would run as a formula is written as text; see CSV.
	Raw bool
}

// CSV returns rows as text separated by commas, with a first line of
// titles. It follows RFC 4180: lines end in CRLF and a value with a comma,
// a quote or a line break is put between quotes.
//
// A spreadsheet runs as a formula a value that starts with "=", "+", "-" or
// "@", and a formula can send what is in the file somewhere else. What
// people typed must not be able to do that, so such a value gets an
// apostrophe before it, which makes it text. Numbers with a sign are left
// alone. A column of formulas the application itself wrote sets Raw.
//
// Give it every row to export, not the page on screen: with a DataView that
// is Filtered().Get().
func CSV[T any](rows []T, cols ...CSVColumn[T]) string {
	return CSVWith(",", rows, cols...)
}

// CSVWith is CSV with another separator: ";" is what a spreadsheet expects
// where the comma is the decimal separator, and "\t" gives TSV.
func CSVWith[T any](sep string, rows []T, cols ...CSVColumn[T]) string {
	var b strings.Builder
	for i, c := range cols {
		csvField(&b, sep, i, csvText(c.Title))
	}
	b.WriteString("\r\n")
	for _, row := range rows {
		for i, c := range cols {
			value := c.Value(row)
			if !c.Raw {
				value = csvText(value)
			}
			csvField(&b, sep, i, value)
		}
		b.WriteString("\r\n")
	}
	return b.String()
}

// csvText returns value as a spreadsheet will read as text and not as a
// formula: itself, or with an apostrophe before it.
func csvText(value string) string {
	if value == "" || !strings.ContainsRune("=+-@\t\r", rune(value[0])) {
		return value
	}
	// A number with a sign is not a formula.
	digits := 0
	for _, c := range value[1:] {
		switch {
		case c >= '0' && c <= '9':
			digits++
		case c != '.' && c != ',':
			return "'" + value
		}
	}
	if digits == 0 || value[0] == '=' || value[0] == '@' {
		return "'" + value
	}
	return value
}

// csvField writes the value of the column at position i of a line.
func csvField(b *strings.Builder, sep string, i int, value string) {
	if i > 0 {
		b.WriteString(sep)
	}
	quote := strings.Contains(value, sep) || strings.ContainsAny(value, "\"\r\n") ||
		strings.HasPrefix(value, " ") || strings.HasSuffix(value, " ")
	if !quote {
		b.WriteString(value)
		return
	}
	b.WriteByte('"')
	b.WriteString(strings.ReplaceAll(value, `"`, `""`))
	b.WriteByte('"')
}

// DownloadCSV gives the user a CSV as a file with the given name, such as
// "entries.csv". The file is UTF-8 and starts with a byte order mark,
// which is how spreadsheets know that it is.
func DownloadCSV(name, csv string) {
	dom.Download(name, "text/csv;charset=utf-8", "\uFEFF"+csv)
}
