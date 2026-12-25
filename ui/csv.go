package ui

import (
	"strings"

	"github.com/soproui/sopro/dom"
)

// CSVColumn is one column of a CSV: its title and the text of a row in it.
type CSVColumn[T any] struct {
	Title string
	Value func(row T) string
}

// CSV returns rows as text separated by commas, with a first line of
// titles. It follows RFC 4180: lines end in CRLF and a value with a comma,
// a quote or a line break is put between quotes.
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
		csvField(&b, sep, i, c.Title)
	}
	b.WriteString("\r\n")
	for _, row := range rows {
		for i, c := range cols {
			csvField(&b, sep, i, c.Value(row))
		}
		b.WriteString("\r\n")
	}
	return b.String()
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
