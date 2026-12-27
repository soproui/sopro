package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

type hardRow struct {
	ID    int
	Name  string
	City  string
	Notes string
}

func hardKey(r hardRow) int { return r.ID }

func findAll(root dom.Node, pred func(dom.Node) bool) []dom.Node {
	var out []dom.Node
	var walk func(dom.Node)
	walk = func(n dom.Node) {
		if pred(n) {
			out = append(out, n)
		}
		for _, c := range n.ChildNodes() {
			walk(c)
		}
	}
	walk(root)
	return out
}

func TestHardeningEditRowsHiddenColumnDropsValueAndValidation(t *testing.T) {
	dom.Reset()
	rows := reactive.NewSignalFunc([]hardRow{{1, "Ana", "SP", "secret"}}, nil)
	g := ui.DataGrid(rows, hardKey,
		ui.GridColumn[hardRow]{ID: "name", Title: "Name", Cell: func(r hardRow) ui.Component { return html.Text(r.Name) }},
		ui.GridColumn[hardRow]{ID: "notes", Title: "Notes", Hidden: true, Cell: func(r hardRow) ui.Component { return html.Text(r.Notes) }},
	)
	var saved map[string]string
	ed := ui.EditRows(g, map[string]ui.RowField[hardRow]{
		"name":  {Value: func(r hardRow) string { return r.Name }},
		"notes": {Value: func(r hardRow) string { return r.Notes }, Check: func(string) string { return "must fail" }},
	}, func(_ hardRow, values map[string]string, done func(string)) { saved = values; done("") })

	h := core.Mount(dom.Body(), g)
	defer h.Unmount()

	ed.Edit(hardRow{1, "Ana", "SP", "secret"})
	g.HiddenColumns().Set("")
	if !strings.Contains(dom.Body().HTML(), `aria-label="Notes"`) {
		t.Errorf("a: unhiding editable column mid-edit rendered blank cell")
	}
	ed.Cancel()
	ed.Edit(hardRow{1, "Ana", "SP", "secret"})
	g.HiddenColumns().Set("notes")
	ed.Save()
	if saved != nil {
		t.Fatalf("b: Save skipped Check on hidden column and dropped 'notes': %v", saved)
	}
}

func TestHardeningEditRowsStaleRowAfterReloadAndOrphanedEditingState(t *testing.T) {
	dom.Reset()
	rows := reactive.NewSignalFunc([]hardRow{{1, "Old", "SP", "v1"}}, nil)
	g := ui.DataGrid(rows, hardKey,
		ui.GridColumn[hardRow]{ID: "name", Title: "Name", Cell: func(r hardRow) ui.Component { return html.Text(r.Name) }},
	)
	var savedRow hardRow
	ed := ui.EditRows(g, map[string]ui.RowField[hardRow]{
		"name": {Value: func(r hardRow) string { return r.Name }},
	}, func(r hardRow, _ map[string]string, done func(string)) { savedRow = r; done("") })

	h := core.Mount(dom.Body(), g)
	defer h.Unmount()

	ed.Edit(hardRow{1, "Old", "SP", "v1"})
	rows.Set([]hardRow{{1, "ServerUpdated", "RJ", "v2"}})
	ed.Save()
	if savedRow.Notes != "v2" {
		t.Errorf("a: Save passed stale row %+v", savedRow)
	}
	ed.Edit(hardRow{1, "ServerUpdated", "RJ", "v2"})
	rows.Set(nil)
	if ed.Editing() {
		t.Errorf("b: Editing() stayed true after row disappeared")
	}
}

func TestHardeningEditRowsAddBlankCollisionAndSelection(t *testing.T) {
	dom.Reset()
	blank := hardRow{ID: 0, Name: ""}
	rows := reactive.NewSignalFunc([]hardRow{blank, {ID: 1, Name: "Ana"}}, nil)
	sel := ui.NewSelection[int]()
	g := ui.DataGrid(rows, hardKey,
		ui.GridColumn[hardRow]{ID: "name", Title: "Name", Cell: func(r hardRow) ui.Component { return html.Text(r.Name) }},
	).Selection(sel)
	ed := ui.EditRows(g, map[string]ui.RowField[hardRow]{
		"name": {Value: func(r hardRow) string { return r.Name }},
	}, func(_ hardRow, _ map[string]string, done func(string)) { done("") })

	h := core.Mount(dom.Body(), g)
	defer h.Unmount()

	ed.Add(blank)
	if n := strings.Count(dom.Body().HTML(), "sopro-rowedit-input"); n != 1 {
		t.Errorf("a row equal to the one being added is edited with it: %d inputs", n)
	}
	// The box of every row and one of each of the two rows: the row being
	// added is not a row yet and cannot be selected.
	checks := findAll(dom.Body(), func(n dom.Node) bool { return n.Tag() == "input" && n.Attr("type") == "checkbox" })
	if len(checks) != 3 {
		t.Errorf("%d checkboxes, want 3: the row being added has none", len(checks))
	}
	ed.Cancel()
}

func TestHardeningReorderColumnsWipesColumnMenuPin(t *testing.T) {
	dom.Reset()
	rows := reactive.NewSignalFunc([]hardRow{{1, "Ana", "SP", "x"}}, nil)
	g := ui.DataGrid(rows, hardKey,
		ui.GridColumn[hardRow]{ID: "name", Title: "Name", Cell: func(r hardRow) ui.Component { return html.Text(r.Name) }},
		ui.GridColumn[hardRow]{ID: "city", Title: "City", Cell: func(r hardRow) ui.Component { return html.Text(r.City) }},
		ui.GridColumn[hardRow]{ID: "notes", Title: "Notes", Cell: func(r hardRow) ui.Component { return html.Text(r.Notes) }},
	)
	ui.ReorderColumns(g, reactive.NewSignal(""))
	ui.ColumnMenu(g)

	h := core.Mount(dom.Body(), g)
	defer h.Unmount()

	findAll(dom.Body(), func(n dom.Node) bool { return n.Attr("aria-label") == "Options of City" })[0].Click()
	findAll(dom.Body(), func(n dom.Node) bool { return n.Attr("role") == "menuitem" && n.Text() == "Pin to the start" })[0].Click()
	g.HiddenColumns().Set("notes")
	if !strings.Contains(dom.Body().HTML(), `data-pin="start"`) {
		t.Fatal("ColumnMenu pin wiped out on HiddenColumns/order change")
	}
}

func TestHardeningRemoteViewEndlessLoadingDeadlock(t *testing.T) {
	dom.Reset()
	sc := reactive.NewScope()
	defer sc.Dispose()
	v := ui.NewRemoteView(sc, func(q ui.RemoteQuery, done func([]int, int, error)) func() {
		done([]int{1, 2}, 10, nil)
		return func() {}
	}).PageSize(2).Endless()

	dom.Advance(0)
	v.More()
	v.Page().Set(1)
	dom.Advance(0)
	if v.Loading().Get() {
		t.Fatal("RemoteView.Loading() stuck true forever")
	}
}

func TestHardeningFormResetBreaksCheckAsyncInFieldList(t *testing.T) {
	dom.Reset()
	form := ui.NewForm()
	type rowFields struct{ Code *ui.Field[string] }
	items := ui.NewFieldList(form, "items", func() rowFields {
		return rowFields{
			Code: ui.NewField(form, "code", "").CheckAsync(100, func(_ string, _ func(string)) func() {
				return func() {}
			}),
		}
	})
	items.Init(1, func(_ int, r rowFields) { r.Code.Init("init") })
	form.Reset()

	items.Rows().Get()[0].Fields.Code.Set("taken")
	submitted := false
	form.Submit(func(done func(error)) { submitted = true; done(nil) })
	if submitted {
		t.Fatal("Submit did not wait for CheckAsync after Form.Reset()")
	}
}

func TestHardeningFieldRuleLeaksSubscriptionAfterRemove(t *testing.T) {
	form := ui.NewForm()
	dep := reactive.NewSignal(0)
	f := ui.NewField(form, "f", "").Rule(func() string { return "" }, dep)
	f.Remove()
	if dep.Observers() != 0 {
		t.Fatalf("Field.Rule leaked %d observer(s)", dep.Observers())
	}
}

func TestHardeningMultiSelectLeaksComputedPerRemovedChip(t *testing.T) {
	dom.Reset()
	form := ui.NewForm()
	f := ui.NewListField(form, "tags", []string{"a", "b"})
	known := reactive.NewSignalFunc([]ui.Option{{"a", "Alpha"}, {"b", "Beta"}}, nil)

	calls := 0
	ms := ui.MultiSelect(f, ui.Option{"a", "Alpha"}, ui.Option{"b", "Beta"}).
		Label("Tags").Known(known).
		RemoveLabel(func(label string) string { calls++; return "Remove " + label })

	h := core.Mount(dom.Body(), ms)
	defer h.Unmount()
	f.Set(nil)
	f.Set([]string{"a", "b"})
	f.Set(nil)

	calls = 0
	known.Set([]ui.Option{{"a", "Alpha2"}, {"b", "Beta2"}})
	if calls > 0 {
		t.Fatalf("%d leaked Computed effect(s) ran for removed chips", calls)
	}
}

func TestHardeningDisabledFieldBlockedByInFlightCheckAsyncAfterSubmit(t *testing.T) {
	dom.Reset()
	form := ui.NewForm()
	disabled := reactive.NewSignal(false)
	var finish func(string)
	name := ui.NewField(form, "name", "").CheckAsync(100, func(_ string, done func(string)) func() {
		finish = done
		return func() {}
	})
	submitted := false
	h := core.Mount(dom.Body(), form.View(func(done func(error)) { submitted = true; done(nil) },
		ui.Input(name).Label("Name").Disabled(disabled)))
	defer h.Unmount()

	name.Set("alice")
	form.Submit(func(done func(error)) { submitted = true; done(nil) })
	disabled.Set(true)
	finish("taken")
	if !submitted && name.Error().Get() != "" {
		t.Fatalf("disabled field got async error %q and blocked Submit", name.Error().Get())
	}
}

func TestHardeningCloseTabEagerlyMountsFirstTabInKeepAlive(t *testing.T) {
	dom.Reset()
	mounted0 := 0
	tabs := ui.NewTabList(
		ui.Tab{ID: "t0", Label: "Zero", Content: func() ui.Component { mounted0++; return html.Text("zero") }},
		ui.Tab{ID: "t1", Label: "One", Closable: true, Content: func() ui.Component { return html.Text("one") }},
		ui.Tab{ID: "t2", Label: "Two", Closable: true, Content: func() ui.Component { return html.Text("two") }},
	)
	sel := reactive.NewSignal("t1")
	h := core.Mount(dom.Body(), ui.TabsOf(sel, tabs).KeepAlive())
	defer h.Unmount()

	ui.CloseTab(tabs, sel, "t1")
	if mounted0 != 0 {
		t.Fatalf("CloseTab transiently mounted t0 (%d time)", mounted0)
	}
}

func TestHardeningDropdownArrowEntersOpenSubMenu(t *testing.T) {
	dom.Reset()
	h := core.Mount(dom.Body(), ui.Dropdown(html.Text("Menu"),
		ui.SubMenu("More", ui.MenuItem("SubA"), ui.MenuItem("SubB")),
		ui.MenuItem("TopB"),
	))
	defer h.Unmount()

	findAll(dom.Body(), func(n dom.Node) bool { return strings.Contains(n.Attr("class"), "sopro-dropdown-trigger") })[0].Click()
	subTrigger := findAll(dom.Body(), func(n dom.Node) bool { return strings.Contains(n.Attr("class"), "sopro-submenu-trigger") })[0]
	subWrap, _ := subTrigger.Parent()
	subWrap.Dispatch("mouseenter", dom.Event{})
	subTrigger.Focus()
	subTrigger.Key("ArrowDown")
	active, _ := dom.ActiveElement()
	if active.Text() != "TopB" {
		t.Fatalf("ArrowDown focused %q instead of 'TopB'", active.Text())
	}
}

func TestHardeningCalendarArrowOntoDisabledDateLosesTabStop(t *testing.T) {
	dom.Reset()
	form := ui.NewForm()
	f := ui.NewField(form, "date", "2026-03-10")
	h := core.Mount(dom.Body(), ui.DatePicker(f).Label("Date").Disable(func(iso string) bool { return iso == "2026-03-11" }))
	defer h.Unmount()

	findAll(dom.Body(), func(n dom.Node) bool { return n.Attr("aria-label") == "Choose date" })[0].Click()
	active, _ := dom.ActiveElement()
	active.Key("ArrowRight")

	grid := findAll(dom.Body(), func(n dom.Node) bool { return strings.Contains(n.Attr("class"), "sopro-calendar-grid") })[0]
	tabZero := 0
	for _, n := range grid.Focusables() {
		if n.Attr("tabindex") == "0" {
			tabZero++
		}
	}
	if tabZero == 0 {
		t.Fatal("calendar grid left with 0 reachable tabindex=0 buttons")
	}
}

func TestHardeningWindowDoublePointerDownLeaksRootListeners(t *testing.T) {
	dom.Reset()
	before := dom.LiveCallbacks()
	h := core.Mount(dom.Body(), ui.Window(reactive.NewSignal(true), "Notes", html.Text("hi")))
	bar := findAll(dom.Body(), func(n dom.Node) bool { return strings.Contains(n.Attr("class"), "sopro-window-bar") })[0]
	bar.Dispatch("pointerdown", dom.Event{})
	bar.Dispatch("pointerdown", dom.Event{})
	h.Unmount()
	if after := dom.LiveCallbacks(); after != before {
		t.Fatalf("leaked %d listener(s)", after-before)
	}
}

func TestHardeningGroupTotalsBeforeGroupRowsSilentlyDropped(t *testing.T) {
	dom.Reset()
	rows := reactive.NewSignalFunc([]hardRow{{1, "Ana", "SP", ""}}, nil)
	g := ui.DataGrid(rows, hardKey,
		ui.GridColumn[hardRow]{ID: "city", Title: "City", Cell: func(r hardRow) ui.Component { return html.Text(r.City) }},
	)
	ui.GroupTotals(g, func([]hardRow) ui.ColumnParts { return ui.ColumnParts{"city": html.Text("TOTAL")} })
	ui.GroupRows(g, reactive.NewSignal("city"), map[string]func(hardRow) string{"city": func(r hardRow) string { return r.City }})
	h := core.Mount(dom.Body(), g)
	defer h.Unmount()
	if !strings.Contains(dom.Body().HTML(), "TOTAL") {
		t.Fatal("GroupTotals before GroupRows silently dropped")
	}
}

func TestHardeningGroupRowsWithVirtualRowsInconsistent(t *testing.T) {
	dom.Reset()
	rows := reactive.NewSignalFunc([]hardRow{{1, "Ana", "SP", ""}, {2, "Bob", "RJ", ""}}, nil)
	g := ui.DataGrid(rows, hardKey,
		ui.GridColumn[hardRow]{ID: "city", Title: "City", Cell: func(r hardRow) ui.Component { return html.Text(r.City) }},
	)
	ui.VirtualRows(g, 40, ui.Px(200))
	ui.GroupRows(g, reactive.NewSignal("city"), map[string]func(hardRow) string{"city": func(r hardRow) string { return r.City }})
	h := core.Mount(dom.Body(), g)
	defer h.Unmount()
	out := dom.Body().HTML()
	if strings.Contains(out, "sopro-group-chip") && !strings.Contains(out, "sopro-datagrid-group-toggle") {
		t.Fatal("active group chips shown while grouping is ignored in VirtualRows body")
	}
}

func TestHardeningPagerIssues(t *testing.T) {
	dom.Reset()
	h := core.Mount(dom.Body(), ui.Pager(reactive.NewSignal(1), reactive.NewSignal(5)).Sizes(reactive.NewSignal(30), 15, 30, 60))
	defer h.Unmount()
	if !strings.Contains(dom.Body().HTML(), `<option value="30" selected`) {
		t.Errorf("T37: Pager.Sizes <option value=30> lacks selected attribute")
	}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("T36: PageSlots(1, -1) panicked: %v", r)
		}
	}()
	_ = ui.PageSlots(1, -1)
}
