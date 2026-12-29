package ui

import (
	"math"
	"testing"
	"time"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

func TestFormatNumber(t *testing.T) {
	for _, tt := range []struct {
		v        float64
		decimals int
		want     string
	}{
		{0, 0, "0"}, {1234.5, 1, "1,234.5"}, {1234.5, 0, "1,235"}, {-0.004, 2, "0.00"}, {-1.5, 2, "-1.50"},
		{0.1 + 0.2, 2, "0.30"}, {1234567890123.5, 2, "1,234,567,890,123.50"}, {1e12, 6, "1,000,000,000,000.000000"},
		{1e21, 0, "1,000,000,000,000,000,000,000"}, {math.NaN(), 1, ""}, {math.Inf(1), 1, ""}, {999.999, 2, "1,000.00"},
	} {
		if got := FormatNumber(tt.v, tt.decimals); got != tt.want {
			t.Errorf("FormatNumber(%v, %d) = %q, want %q", tt.v, tt.decimals, got, tt.want)
		}
	}
	mine := English
	mine.Decimal, mine.Group, mine.Date.Order, mine.Date.Sep = ",", ".", "dmy", "/"
	SetLocale(&mine)
	defer SetLocale(&English)
	if got := FormatNumber(1234.5, 1); got != "1.234,5" {
		t.Error(got)
	}

	zone := time.Local
	defer func() { time.Local = zone }()
	time.Local = time.FixedZone("BRT", -3*3600)
	unix, ok := ParseTime("2026-03-01T01:30:00Z")
	if !ok || FormatDate(unix) != "28/02/2026" || FormatDateTime(unix) != "28/02/2026 22:30" {
		t.Errorf("%d: %s", unix, FormatDateTime(unix))
	}
	if day, ok := ParseTime("2026-03-01"); !ok || FormatDateTime(day) != "01/03/2026 00:00" {
		t.Error("a date alone is a day where the user is")
	}
	if _, ok := ParseTime("soon"); ok || FormatDate(0) != "" || FormatDateTime(0) != "" {
		t.Error("what is not a time")
	}
}

func TestBelow(t *testing.T) {
	dom.Reset()
	sc := reactive.NewScope()
	small := Below(sc, MD)
	if small.Get() {
		t.Fatal("wide at the start")
	}
	dom.SetMedia(MediaBelow(MD), true)
	if !small.Get() {
		t.Fatal("it follows the viewport")
	}
	sc.Dispose()
	if n := dom.LiveCallbacks(); n != 0 {
		t.Fatalf("%d callbacks left", n)
	}
}

type team struct {
	ID    int
	Names []string
	Size  int64
	Rate  float64
}

func TestRowsThatCannotBeCompared(t *testing.T) {
	dom.Reset()
	same := func(a, b team) bool { return a.ID == b.ID && len(a.Names) == len(b.Names) }
	rows := reactive.NewSignalFunc([]team{{ID: 1, Names: []string{"ana"}}, {ID: 2}}, nil)
	drawn := map[int]int{}
	id := func(r team) int { return r.ID }
	col := GridColumn[team]{Title: "Names", Cell: func(r team) Component { drawn[r.ID]++; return Text(r.Names0()) }}
	grid := VirtualRows(DataGridFunc(rows, id, same, col), 30, Px(200))
	app := core.Mount(dom.Body(), VBox(
		DataGridFunc(rows, id, same, col),
		grid,
		GroupRows(DataGridFunc(rows, id, same, col), reactive.NewSignal("names"), map[string]func(team) string{"names": team.Names0}),
		TableFunc(rows, id, same, Column[team]{Title: "Names", Cell: col.Cell}),
		VirtualListFunc(rows, id, same, 30, func(r team) Component { return col.Cell(r) }),
	))
	defer app.Unmount()
	first := drawn[2]
	if first < 5 {
		t.Fatalf("drawn %v", drawn)
	}
	rows.Set([]team{{ID: 1, Names: []string{"ana", "rui"}}, {ID: 2}})
	if drawn[1] != 2*first || drawn[2] != first {
		t.Fatalf("only the row that changed is drawn again: %v, %d each at the start", drawn, first)
	}
}

func (r team) Names0() string {
	if len(r.Names) == 0 {
		return "-"
	}
	return r.Names[0]
}

func TestNumbersOfAView(t *testing.T) {
	SetLocale(&English)
	for _, tt := range []struct {
		query string
		want  bool
	}{{"5000000000", true}, {">4999999999", true}, {"<5000000000", false}, {"1..6000000000", true}, {"x", false}} {
		if got := matchNumber(int64(5000000000), tt.query, parseWhole); got != tt.want {
			t.Errorf("%q: %v", tt.query, got)
		}
	}
	mine := English
	mine.Decimal = ","
	SetLocale(&mine)
	defer SetLocale(&English)
	for query, want := range map[string]bool{">1,4": true, "1.5": true, "1,5..2": true, "<1,5": false, ">-0,5": true, "1,5x": false, ">": false, "1.5.0": false} {
		if got := matchNumber(1.5, query, parseDecimal); got != want {
			t.Errorf("%q: %v", query, got)
		}
	}
}
