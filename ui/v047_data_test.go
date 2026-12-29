package ui_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

type line struct {
	ID   int
	Name string
}

func lineGrid(rows reactive.Value[[]line]) *ui.GridEl[line, int] {
	return ui.DataGrid(rows, func(l line) int { return l.ID },
		ui.GridColumn[line]{Title: "Name", Cell: func(l line) ui.Component { return ui.Text(l.Name) }},
		ui.GridColumn[line]{Title: "Actions", Cell: func(l line) ui.Component { return ui.Button("Edit") }})
}

func TestGridRows(t *testing.T) {
	rows := reactive.NewSignalFunc([]line{{1, "Ana"}, {2, "Bia"}}, nil)
	opened, current := 0, reactive.NewSignal(0)
	picked := ui.NewSelection[int]()
	g := lineGrid(rows).OnRowClick(func(l line) { opened = l.ID }).Current(current).Selection(picked).
		RowClass(func(l line) string {
			if l.ID == 2 {
				return "late  blocked"
			}
			return ""
		}).
		Toolbar(ui.Text("tools")).ToolbarRow(ui.SelectionBar(picked, strconv.Itoa))
	n := render(t, ui.RowMenu(g, "Actions", func(l line) []ui.Component {
		if l.ID == 1 {
			return nil
		}
		return []ui.Component{ui.MenuItem("Open " + l.Name).OnClick(func() { opened = -l.ID })}
	}))
	bodies := n.ByClass("sopro-datagrid-row")
	tr := bodies[1].ChildNodes()[0]
	if !bodies[1].HasClass("late") || !bodies[1].HasClass("blocked") || bodies[0].HasClass("late") {
		t.Fatal("RowClass: " + n.HTML())
	}
	if len(n.ByClass("sopro-datagrid-bar--top")) != 2 {
		t.Fatal("two lines of tools")
	}
	tr.ChildNodes()[1].Click()
	if opened != 2 {
		t.Fatalf("a click on a cell opened %d", opened)
	}
	opened = 0
	first(t, bodies[1], "sopro-btn").Click()
	first(t, bodies[1], "sopro-checkbox").Click()
	first(t, bodies[1], "sopro-btn").Key("Enter")
	if opened != 0 {
		t.Fatal("what is pressed inside a row is not the row")
	}
	tr.Key("Enter")
	if opened != 2 || tr.Attr("tabindex") != "0" {
		t.Fatal("Enter on a row")
	}
	current.Set(2)
	if !bodies[1].HasClass("is-current") || tr.Attr("aria-current") != "true" || bodies[0].HasClass("is-current") {
		t.Fatal("Current: " + n.HTML())
	}

	tr.Dispatch("contextmenu", dom.Event{})
	item := first(t, n, "sopro-menu-item")
	if !strings.Contains(item.Text(), "Open Bia") {
		t.Fatal(item.Text())
	}
	item.Click()
	if opened != -2 {
		t.Fatal("the menu acts on its row")
	}
	bodies[0].ChildNodes()[0].Dispatch("contextmenu", dom.Event{})
	if len(n.ByClass("sopro-menu-item")) != 0 {
		t.Fatal("a row with no items keeps the menu of the browser")
	}
	// A row drawn again is found by its new value, and one gone is forgotten.
	rows.Set([]line{{2, "Beatriz"}})
	first(t, n, "sopro-datagrid-row").ChildNodes()[0].Dispatch("contextmenu", dom.Event{})
	if got := first(t, n, "sopro-menu-item").Text(); !strings.Contains(got, "Beatriz") {
		t.Fatal(got)
	}
}

func TestLogReplaceAndTail(t *testing.T) {
	log := ui.NewLog(4)
	n := render(t, ui.LogView(log).Height(ui.Px(480)))
	shown := func() string {
		var out []string
		for _, l := range n.ByClass("sopro-log-text") {
			out = append(out, l.Text())
		}
		return strings.Join(out, ",")
	}
	same := func(want string) {
		t.Helper()
		if got := shown(); got != want {
			t.Fatalf("shown = %q, want %q", got, want)
		}
	}
	log.Replace(ui.LogLines("a\r\nb\n")...)
	same("a,b")
	kept := n.ByClass("sopro-log-text")[0]
	log.Replace(ui.LogLines("a\nb\nc")...)
	same("a,b,c")
	if !n.ByClass("sopro-log-text")[0].Equal(kept) {
		t.Fatal("the lines that were there are drawn again")
	}
	log.Replace(ui.LogLines("a\nb\nc 10%")...)
	log.Replace(ui.LogLines("a\nb\nc 20%\nd")...)
	same("a,b,c 20%,d")
	if !n.ByClass("sopro-log-text")[0].Equal(kept) {
		t.Fatal("a last line that changed drew all of them")
	}
	log.Replace(ui.LogLines("a\nb\nc 20%\nd\ne\nf")...) // more than are kept
	same("c 20%,d,e,f")
	log.Replace(ui.LogLines("a\nb\nc 20%\nd\ne\nf\ng")...)
	same("d,e,f,g")
	log.Replace(ui.LogLines("a\nb")...) // it started over
	same("a,b")
	log.Replace()
	same("")
	log.Replace(ui.LogLines("")...)
	same("")

	log = ui.NewLog(100)
	n = render(t, ui.LogView(log).Height(ui.Px(480)))
	log.Tail(ui.LogLines("1\n2\n3")...)
	log.Tail(ui.LogLines("2\n3\n4")...)
	log.Tail(ui.LogLines("2\n3\n4")...)
	same("1,2,3,4")
	log.Tail(ui.LogLines("8\n9")...) // some were missed
	same("1,2,3,4,8,9")
}

func TestLogReplaceUnderASearch(t *testing.T) {
	log, find := ui.NewLog(100), reactive.NewSignal("%")
	n := render(t, ui.LogView(log).Search(find))
	log.Replace(ui.LogLines("start\ncopy 10%")...)
	log.Replace(ui.LogLines("start\ncopy 90%")...)
	if got := n.ByClass("sopro-log-text"); len(got) != 1 || got[0].Text() != "copy 90%" {
		t.Fatalf("%d lines: %s", len(got), n.HTML())
	}
}

func TestPaletteParts(t *testing.T) {
	open := reactive.NewSignal(true)
	n := render(t, ui.CommandPalette(open, "Search").Placeholder("Type a name").Footer(ui.Text("Enter opens")).Grouped().
		Source(func(string) []ui.Command {
			return []ui.Command{{Label: "Ana", Group: "People"}, {Label: "Order 1", Group: "Orders"}, {Label: "Bia", Group: "People"}}
		}))
	field := first(t, n, "sopro-palette-input")
	if field.Attr("placeholder") != "Type a name" || field.Attr("aria-label") != "Search" {
		t.Fatal(field.HTML())
	}
	if got := first(t, n, "sopro-palette-list").Text(); got != "PeopleAnaBiaOrdersOrder 1" {
		t.Fatal(got)
	}
	if first(t, n, "sopro-palette-foot").Text() != "Enter opens" {
		t.Fatal("no footer")
	}
}

func TestComboboxPages(t *testing.T) {
	f := ui.NewField(ui.NewForm(), "account", "")
	type ask struct {
		query string
		page  int
		done  func([]ui.Option, bool)
	}
	var asked []ask
	canceled := 0
	n := render(t, ui.Combobox(f).Label("Account").SearchPages(func(q string, page int, done func([]ui.Option, bool)) func() {
		asked = append(asked, ask{q, page, done})
		return func() { canceled++ }
	}))
	field, list := first(t, n, "sopro-combo-input"), first(t, n, "sopro-combo-list")
	key := func(k string) { field.Dispatch("keydown", dom.Event{KeyName: k}) }
	field.Click()
	asked[0].done([]ui.Option{{"1", "One"}, {"2", "Two"}}, true)
	key("ArrowDown") // to the last: the next page is asked for
	if len(asked) != 2 || asked[1].page != 2 || len(list.ByClass("sopro-combo-option")) != 2 {
		t.Fatalf("%+v", asked)
	}
	key("ArrowDown")
	if len(asked) != 2 {
		t.Fatal("asked twice for the same page")
	}
	asked[1].done([]ui.Option{{"3", "Three"}}, true)
	if len(list.ByClass("sopro-combo-option")) != 3 || !list.ByClass("sopro-combo-option")[1].HasClass("is-active") {
		t.Fatal("the page goes under the others: " + list.HTML())
	}
	list.SetScrollEnd(10)
	if len(asked) != 3 || asked[2].page != 3 {
		t.Fatalf("scrolled: %+v", asked)
	}
	list.SetScrollEnd(1 << 20)
	typeIn(field, "x")
	dom.Advance(300)
	if canceled != 1 || asked[3].query != "x" || asked[3].page != 1 {
		t.Fatalf("a new search: canceled %d, %+v", canceled, asked)
	}
	asked[3].done([]ui.Option{{"9", "x9"}}, false)
	key("ArrowDown")
	key("Enter")
	if len(asked) != 4 || f.Get() != "9" {
		t.Fatalf("picked %q", f.Get())
	}
}

func TestThemesByScheme(t *testing.T) {
	dom.Reset()
	root := dom.Root()
	defer func() { ui.SetTheme(nil); ui.SetScheme(ui.Light) }()
	color := func() string {
		_, after, _ := strings.Cut(root.HTML(), "--sopro-primary: ")
		value, _, _ := strings.Cut(after, ";")
		value, _, _ = strings.Cut(value, "\"")
		return value
	}
	ui.SetScheme(ui.Light)
	ui.SetThemes(ui.NewTheme().Primary("blue"), ui.NewTheme().Primary("aqua"))
	if color() != "blue" {
		t.Fatal(color())
	}
	ui.SetScheme(ui.Dark)
	if color() != "aqua" {
		t.Fatal(color())
	}
	ui.SetScheme(ui.System)
	if color() != "blue" {
		t.Fatal(color())
	}
	dom.SetMedia("(prefers-color-scheme: dark)", true)
	if color() != "aqua" {
		t.Fatal("the system changed: " + color())
	}
	ui.SetTheme(ui.NewTheme().Primary("red"))
	ui.SetScheme(ui.Dark)
	if color() != "red" {
		t.Fatal("SetTheme takes the place: " + color())
	}
	dom.SetMedia("(prefers-color-scheme: dark)", false)
}

func TestDropdownVariant(t *testing.T) {
	n := render(t, ui.Dropdown(ui.Text("New"), ui.MenuItem("Order")).Variant(ui.Primary))
	if b := first(t, n, "sopro-dropdown-trigger"); !b.HasClass("sopro-btn--primary") || b.HasClass("sopro-btn--ghost") {
		t.Fatal(b.HTML())
	}
	n = render(t, ui.Dropdown(ui.Text("Export"), ui.MenuItem("CSV")).Outlined())
	if b := first(t, n, "sopro-dropdown-trigger"); b.HasClass("sopro-btn--ghost") || b.HasClass("sopro-btn--outlined") {
		t.Fatal(b.HTML())
	}
}
