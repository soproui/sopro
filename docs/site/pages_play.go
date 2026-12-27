//go:build js && wasm

package main

import (
	"slices"
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

// The playgrounds of the component pages. Each returns the first section
// of its page.

// ---- Overlays ----

type drawerState struct {
	side, width string
	footer      bool
}

type floatState struct{ side string }

func placement(name string) ui.Placement {
	switch name {
	case "Top":
		return ui.PlaceTop
	case "Start":
		return ui.PlaceStart
	case "End":
		return ui.PlaceEnd
	}
	return ui.PlaceBottom
}

// ---- Display ----

type displayState struct {
	variant, message, value string
	indeterminate           bool
}

func variant(name string) ui.Variant {
	switch name {
	case "Success":
		return ui.Success
	case "Warning":
		return ui.Warning
	case "Danger":
		return ui.Danger
	}
	return ui.Info
}

// ---- Layout ----

type layoutState struct {
	kind, gap, align, justify, columns string
	wrap                               bool
}

func layoutPlayground() ui.Component {
	k := newKnobs()
	kind := k.pick("Container", "HBox", "VBox", "Grid")
	gap := k.pick("Gap", "12", "0", "4", "24")
	align := k.pick("Align", "Stretch", "Start", "Center", "End")
	k.only(kind, "HBox", "VBox")
	justify := k.pick("Justify", "Start", "Center", "End", "Between")
	k.only(kind, "HBox", "VBox")
	columns := k.pick("Grid columns", "3", "2", "4")
	k.only(kind, "Grid")
	wrap := k.flag("Wrap", false)
	k.only(kind, "HBox", "VBox")
	aligns := map[string]ui.Align{"Stretch": ui.AlignStretch, "Start": ui.AlignStart, "Center": ui.AlignCenter, "End": ui.AlignEnd}
	justifies := map[string]ui.Justify{"Start": ui.JustifyStart, "Center": ui.JustifyCenter, "End": ui.JustifyEnd, "Between": ui.JustifyBetween}
	return section("Playground",
		playground("layout-demo", k,
			func() layoutState {
				return layoutState{kind.Get(), gap.Get(), align.Get(), justify.Get(), columns.Get(), wrap.Get()}
			},
			func(s layoutState) ui.Component {
				var items []ui.Component
				for i, h := range []int{40, 64, 48, 56, 40} {
					items = append(items, ui.Box(ui.Text("Item "+strconv.Itoa(i+1))).Class("doc-swatch").MinHeight(ui.Px(h)).Padding(8))
				}
				gapPx, _ := num.Atoi(s.gap)
				var box *ui.Layout
				switch s.kind {
				case "VBox":
					box = ui.VBox(items...)
				case "Grid":
					n, _ := num.Atoi(s.columns)
					return ui.Grid(items...).Columns(n).Gap(gapPx)
				default:
					box = ui.HBox(items...)
				}
				box.Gap(gapPx).Align(aligns[s.align]).Justify(justifies[s.justify]).MinHeight(ui.Px(140))
				if s.wrap {
					box.Wrap()
				}
				return box
			},
			func(s layoutState) string {
				if s.kind == "Grid" {
					return "ui.Grid(items...).Columns(" + s.columns + ").Gap(" + s.gap + ")\n\n" +
						"// fewer columns on a phone:\nui.Grid(items...).Columns(1).MD(ui.Columns(" + s.columns + ")).Gap(" + s.gap + ")"
				}
				return "ui." + s.kind + "(items...).Gap(" + s.gap + ")" +
					when(s.align != "Stretch", ".Align(ui.Align"+s.align+")") +
					when(s.justify != "Start", ".Justify(ui.Justify"+s.justify+")") +
					when(s.wrap, ".Wrap()")
			}),
		props("Properties of the containers",
			prop{"Gap(px), Padding(px)", "Space between children and around them."},
			prop{"Align(a)", "Across the direction of the container: `ui.AlignStart`, `AlignCenter`, `AlignEnd`, `AlignStretch`, `AlignBaseline`."},
			prop{"Justify(j)", "Along the direction: `ui.JustifyStart`, `JustifyCenter`, `JustifyEnd`, `JustifyBetween`, `JustifyAround`, `JustifyEvenly`."},
			prop{"Wrap()", "Children that do not fit go to the next line."},
			prop{"Grow(n), Shrink(n)", "How a child takes or gives up free space. `ui.Spacer()` is a child that grows."},
			prop{"Columns(n), Span(n)", "The columns of a `Grid`, and how many a child takes."},
			prop{"SM, MD, LG, XL", "The same properties from a breakpoint up, such as `.MD(ui.Columns(3))`."},
			prop{"Width, MinWidth, MaxWidth, Height…", "Sizes, as `ui.Px(n)`, `ui.Pct(n)`, `ui.VH(n)` or `ui.VW(n)`."},
		),
	)
}

// ---- Form controls ----

type inputState struct {
	control, label                 string
	help, required, disabled, fail bool
}

// ---- Pickers ----

type numberState struct{ format, symbol string }

// ---- Tabs and accordion ----

type tabsState struct {
	position, look, panels              string
	fill, extras, manual, many, scrolls bool
}

// tabsWorkspace shows tabs that are opened and closed.
func tabsWorkspace() ui.Component {
	return core.Func(func(*core.Context) ui.Component {
		next := 3
		order := func(n int) ui.Tab {
			id := strconv.Itoa(n)
			return ui.Tab{ID: id, Label: "Order " + id, Closable: true, Content: func() ui.Component {
				note := ui.NewField(ui.NewForm(), "note", "")
				return ui.VBox(
					ui.Text("Order "+id+", waiting for payment."),
					ui.Input(note).Label("Note for order "+id),
				).Gap(10).MaxWidth(ui.Px(320))
			}}
		}
		home := ui.Tab{ID: "home", Label: "All orders", Icon: icons.Home(), Content: func() ui.Component {
			return ui.Text("The list of orders. It cannot be closed.")
		}}
		tabs := ui.NewTabList(home, order(1), order(2))
		selected := reactive.NewSignal("1")
		return ui.VBox(
			ui.HBox(ui.Button("Open an order").Variant(ui.Primary).Size(ui.Small).OnClick(func() {
				tab := order(next)
				next++
				tabs.Set(append(slices.Clone(tabs.Get()), tab))
				selected.Set(tab.ID)
			})),
			ui.TabsOf(selected, tabs).Label("Open orders").Variant(ui.TabsEnclosed).KeepAlive().ScrollButtons().
				OnClose(func(id string) { ui.CloseTab(tabs, selected, id) }),
		).Gap(12).Attr("data-testid", "tabs-open")
	})
}

type accordionState struct {
	single bool
	level  string
}

// ---- Toast and confirm ----

type toastState struct {
	variant, message string
	danger           bool
}

func feedbackPlayground() ui.Component {
	asking := reactive.NewSignal(false)
	k := newKnobs()
	kind := k.pick("Toast", "Success", "Error", "Info")
	message := k.text("Message", "Changes saved")
	danger := k.flag("Dangerous confirmation", true)
	return section("Playground",
		playground("feedback-demo", k,
			func() toastState { return toastState{kind.Get(), message.Get(), danger.Get()} },
			func(s toastState) ui.Component {
				confirm := ui.ConfirmDialog(asking, "Delete the customer?", func() { toasts.Success("Deleted (not really)") },
					ui.Text("This cannot be undone.")).Labels("Delete", "Cancel")
				if s.danger {
					confirm.Danger()
				}
				return ui.HBox(
					ui.Button("Show the toast").Variant(ui.Primary).OnClick(func() {
						switch s.variant {
						case "Error":
							toasts.Error(s.message)
						case "Info":
							toasts.Info(s.message)
						default:
							toasts.Success(s.message)
						}
					}),
					ui.Button("Ask for confirmation").OnClick(func() { asking.Set(true) }),
					confirm,
				).Gap(8).Wrap()
			},
			func(s toastState) string {
				return lines(
					"toasts := ui.NewToaster() // one for the application; mount toasts.View() once",
					" ",
					"toasts."+s.variant+`("`+s.message+`")`,
					" ",
					`ui.ConfirmDialog(asking, "Delete the customer?", remove, ui.Text("This cannot be undone.")).`,
					`    Labels("Delete", "Cancel")`+when(s.danger, ".\n    Danger() // the confirming button is red, and focus starts on Cancel"),
				)
			}),
	)
}

// ---- Admin kit ----

type shellState struct {
	side, nav string
	collapsed bool
}

func adminPlayground() ui.Component {
	path := reactive.NewSignal("/customers")
	k := newKnobs()
	nav := k.pick("Navigation", "Sidebar", "App bar")
	side := k.pick("Sidebar side", "Start", "End")
	k.only(nav, "Sidebar")
	collapsed := k.flag("Collapsed to icons", false)
	k.only(nav, "Sidebar")
	items := func() *admin.NavMenuEl {
		return admin.NavMenu(
			admin.NavItem("Dashboard", "/").Icon(icons.Home()),
			admin.NavItem("Customers", "/customers").Icon(icons.Users()),
			admin.NavItem("Reports", "/reports").Icon(icons.Chart()),
		).Label("Example").Current(path).OnNavigate(path.Set)
	}
	return section("Playground",
		prose("A shell is a composition. These three properties only move the blocks around; the code shows where each one ends up."),
		playground("shell-demo", k,
			func() shellState { return shellState{side.Get(), nav.Get(), collapsed.Get()} },
			func(s shellState) ui.Component {
				// A real shell puts the page in admin.Content, the <main> of the
				// document. This page already has one, so the miniature uses a box.
				content := ui.Box(ui.TextFunc(path, func(p string) string { return "The page at " + p })).Padding(16).Grow(1)
				if s.nav == "App bar" {
					return ui.VBox(
						admin.AppBar(ui.Text("Acme").Bold(), items().Horizontal(), ui.Spacer(), ui.Avatar("Ana Lima").Size(ui.Small)),
						content,
					).Class("doc-shell")
				}
				bar := admin.Sidebar(ui.Box(ui.Text("Acme").Bold().Class("sopro-sidebar-hide")).Padding(8), items()).
					Collapsed(reactive.NewSignal(s.collapsed)).Width(ui.Px(190))
				main := ui.VBox(admin.AppBar(ui.Text("Customers").Muted(), ui.Spacer(), ui.Avatar("Ana Lima").Size(ui.Small)), content).Grow(1).MinWidth(ui.Px(0))
				if s.side == "End" {
					return ui.HBox(main, bar.Right()).Class("doc-shell")
				}
				return ui.HBox(bar, main).Class("doc-shell")
			},
			func(s shellState) string {
				if s.nav == "App bar" {
					return lines(
						"ui.VBox(",
						"    admin.AppBar(brand, admin.NavMenu(items...).Horizontal().Current(app.Path()).OnNavigate(app.Navigate), ui.Spacer(), userMenu),",
						"    admin.Content(app.Outlet()),",
						").MinHeight(ui.VH(100))",
					)
				}
				bar := "admin.Sidebar(brand, admin.NavMenu(items...).Current(app.Path()).OnNavigate(app.Navigate))." +
					"\n        Collapsed(collapsed)" + when(s.side == "End", ".Right()") + ","
				main := "    ui.VBox(admin.AppBar(title, ui.Spacer(), userMenu), admin.Content(app.Outlet())).Grow(1),"
				if s.side == "End" {
					return lines("collapsed := reactive.NewSignal("+strconv.FormatBool(s.collapsed)+")", " ", "ui.HBox(", main, "    "+bar, ").MinHeight(ui.VH(100))")
				}
				return lines("collapsed := reactive.NewSignal("+strconv.FormatBool(s.collapsed)+")", " ", "ui.HBox(", "    "+bar, main, ").MinHeight(ui.VH(100))")
			}),
	)
}

// ---- Input: label position and what goes around the text ----

type fieldState struct {
	label, prefix, suffix                  string
	clear, counter, readOnly, loading, all bool
}
