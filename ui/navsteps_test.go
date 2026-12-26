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

func TestStepper(t *testing.T) {
	current := reactive.NewSignal(0)
	invalid := reactive.NewSignal(false)
	mounts := 0
	content := func(text string) func() ui.Component {
		return func() ui.Component { mounts++; return ui.Text(text) }
	}
	n := render(t, ui.Stepper(current,
		ui.Step{Title: "Account", Description: "Who you are", Content: content("account form")},
		ui.Step{Title: "Address", Content: content("address form"), Invalid: invalid},
		ui.Step{Title: "Review", Content: content("summary")},
	).Label("Sign up"))
	list := first(t, n, "sopro-steps")
	steps := n.ByClass("sopro-step")
	buttons := n.ByClass("sopro-step-button")
	panel := first(t, n, "sopro-step-panel")
	marks := func() string {
		var out []string
		for _, m := range n.ByClass("sopro-step-mark") {
			out = append(out, m.Text())
		}
		return strings.Join(out, " ")
	}
	if !strings.HasPrefix(list.HTML(), "<ol") || list.Attr("aria-label") != "Sign up" || len(steps) != 3 {
		t.Fatalf("list = %s", list.HTML())
	}
	if buttons[0].Attr("aria-current") != "step" || buttons[1].HasAttr("aria-current") || !steps[0].HasClass("is-current") {
		t.Fatalf("the first step is not the current one: %s", list.HTML())
	}
	if marks() != "1 2 3" || first(t, steps[0], "sopro-step-mark").Attr("aria-hidden") != "true" {
		t.Fatalf("marks = %q", marks())
	}
	if first(t, steps[0], "sopro-step-description").Text() != "Who you are" || len(steps[1].ByClass("sopro-step-description")) != 0 {
		t.Fatalf("descriptions: %s", list.HTML())
	}
	if panel.Text() != "account form" || panel.Attr("role") != "group" || panel.Attr("aria-label") != "Account" {
		t.Fatalf("panel = %s", panel.HTML())
	}
	// A step not reached yet cannot be clicked.
	if buttons[0].BoolProp("disabled") || !buttons[1].BoolProp("disabled") || !buttons[2].BoolProp("disabled") {
		t.Fatalf("which steps can be clicked: %s", list.HTML())
	}

	// The application goes on: the step before is completed, and says so.
	current.Set(1)
	if marks() != "✓ 2 3" || !steps[0].HasClass("is-done") || steps[0].HasClass("is-current") || buttons[1].Attr("aria-current") != "step" {
		t.Fatalf("after the first step: %q, %s", marks(), list.HTML())
	}
	if got := first(t, steps[0], "sopro-sr-only").Text(); got != ", completed" {
		t.Fatalf("what is read after a completed step = %q", got)
	}
	if panel.Text() != "address form" || panel.Attr("aria-label") != "Address" || mounts != 2 {
		t.Fatalf("panel = %s after %d mounts", panel.HTML(), mounts)
	}
	current.Set(2)
	// Going back by a click: the steps already visited stay within reach.
	buttons[0].Click()
	if current.Get() != 0 || buttons[2].BoolProp("disabled") || marks() != "1 2 3" {
		t.Fatalf("after going back: current %d, %q, %s", current.Get(), marks(), list.HTML())
	}

	// A step with something to correct.
	invalid.Set(true)
	if marks() != "1 ! 3" || !steps[1].HasClass("is-invalid") || first(t, steps[1], "sopro-sr-only").Text() != ", needs attention" {
		t.Fatalf("an invalid step: %q, %s", marks(), steps[1].HTML())
	}

	// Free: any step, in any order. Vertical is a class.
	free := reactive.NewSignal(0)
	n = render(t, ui.Stepper(free, ui.Step{Title: "One"}, ui.Step{Title: "Two"}, ui.Step{Title: "Three"}).Free().Vertical())
	if !n.HasClass("sopro-stepper--vertical") {
		t.Fatalf("vertical = %s", n.HTML())
	}
	last := n.ByClass("sopro-step-button")[2]
	if last.BoolProp("disabled") {
		t.Fatal("a free stepper has a step that cannot be clicked")
	}
	last.Click()
	if free.Get() != 2 || first(t, n, "sopro-step-panel").Text() != "" {
		t.Fatalf("after a click on the last step: %d, %s", free.Get(), n.HTML())
	}
}

func TestShortcut(t *testing.T) {
	var got []string
	hear := func(name string) func() { return func() { got = append(got, name) } }
	show := reactive.NewSignal(true)
	n := render(t, ui.Box(
		ui.Shortcut("mod+k", hear("palette")),
		ui.Shortcut("Ctrl+Shift+P", hear("print")),
		ui.Shortcut("?", hear("help")),
		ui.Shortcut("n", hear("new")),
		ui.Shortcut("F2", hear("rename")),
		ui.Shortcut("alt+arrowup", hear("up")),
		html.Input("text").Class("field"),
		core.If(show, ui.Shortcut("g", hear("go")), nil),
	))
	field := n.ByClass("field")[0]
	key := func(on dom.Node, e dom.Event) bool {
		prevented := false
		e.DefaultPrevented = &prevented
		on.Dispatch("keydown", e)
		return prevented
	}
	want := func(what string, names ...string) {
		t.Helper()
		if strings.Join(got, ",") != strings.Join(names, ",") {
			t.Fatalf("%s: heard %v, want %v", what, got, names)
		}
		got = nil
	}

	if !key(n, dom.Event{KeyName: "k", Ctrl: true}) {
		t.Fatal("the browser's own action for the keys was not canceled")
	}
	want("mod is Ctrl away from Apple", "palette")
	key(n, dom.Event{KeyName: "k", Meta: true})
	key(n, dom.Event{KeyName: "k"})
	key(n, dom.Event{KeyName: "k", Ctrl: true, Shift: true})
	key(n, dom.Event{KeyName: "k", Ctrl: true, Alt: true})
	want("other modifiers")
	dom.SetApple(true)
	key(n, dom.Event{KeyName: "k", Meta: true})
	key(n, dom.Event{KeyName: "k", Ctrl: true})
	want("mod is Command on Apple", "palette")
	dom.SetApple(false)

	key(n, dom.Event{KeyName: "P", Ctrl: true, Shift: true}) // with Shift the key comes in capitals
	want("letters in any case", "print")
	key(n, dom.Event{KeyName: "?", Shift: true})
	key(n, dom.Event{KeyName: "?"})
	want("a key that Shift writes", "help", "help")
	key(n, dom.Event{KeyName: "n"})
	key(n, dom.Event{KeyName: "N", Shift: true})
	want("a letter alone", "new")
	key(n, dom.Event{KeyName: "ArrowUp", Alt: true})
	want("a named key", "up")

	// What is typed in a field is text, unless Ctrl or a function key.
	if key(field, dom.Event{KeyName: "n"}) {
		t.Fatal("a letter typed in a field was canceled")
	}
	key(field, dom.Event{KeyName: "?", Shift: true})
	want("typing in a field")
	key(field, dom.Event{KeyName: "k", Ctrl: true})
	key(field, dom.Event{KeyName: "F2"})
	want("from a field", "palette", "rename")

	// A shortcut is heard while it is mounted.
	key(n, dom.Event{KeyName: "g"})
	show.Set(false)
	key(n, dom.Event{KeyName: "g"})
	want("after it is unmounted", "go")

	for _, c := range []struct{ keys, plain, apple string }{
		{"mod+k", "Ctrl+K", "⌘K"},
		{"ctrl+shift+p", "Ctrl+Shift+P", "⌃⇧P"},
		{"alt+arrowup", "Alt+Arrowup", "⌥Arrowup"},
		{"f2", "F2", "F2"},
		{"?", "?", "?"},
	} {
		if got := ui.ShortcutLabel(c.keys); got != c.plain {
			t.Errorf("ShortcutLabel(%q) = %q, want %q", c.keys, got, c.plain)
		}
		dom.SetApple(true)
		if got := ui.ShortcutLabel(c.keys); got != c.apple {
			t.Errorf("on Apple, ShortcutLabel(%q) = %q, want %q", c.keys, got, c.apple)
		}
		dom.SetApple(false)
	}
}

func TestCommandPalette(t *testing.T) {
	open := reactive.NewSignal(false)
	var ran []string
	run := func(name string) func() {
		return func() {
			if open.Get() {
				t.Errorf("%s ran before the palette closed", name)
			}
			ran = append(ran, name)
		}
	}
	n := render(t, ui.Box(
		ui.Button("Open"),
		ui.CommandPalette(open, "Type a command",
			ui.Command{Label: "New customer", Group: "Customers", Keys: "Ctrl+N", Run: run("new customer")},
			ui.Command{Label: "Go to orders", Group: "Navigation", Keywords: "sales pedidos", Run: run("orders")},
			ui.Command{Label: "Import customers", Group: "Customers", Run: run("import")},
			ui.Command{Label: "Ação rápida", Run: run("quick")},
			ui.Command{Label: "Sign out", Group: "Navigation"},
		),
	))
	dialog := first(t, n, "sopro-palette")
	if dialog.HasAttr("open") || len(n.ByClass("sopro-palette-input")) != 0 {
		t.Fatalf("the palette is there before it is opened: %s", dialog.HTML())
	}
	options := func() []string {
		var out []string
		for _, o := range n.ByClass("sopro-palette-option") {
			out = append(out, first(t, o, "sopro-palette-label").Text())
		}
		return out
	}
	selected := func() string {
		for _, o := range n.ByClass("sopro-palette-option") {
			if o.Attr("aria-selected") == "true" {
				return first(t, o, "sopro-palette-label").Text()
			}
		}
		return ""
	}
	typeText := func(text string) {
		first(t, n, "sopro-palette-input").Dispatch("input", dom.Event{TargetValue: text})
	}
	key := func(name string) { first(t, n, "sopro-palette-input").Key(name) }

	open.Set(true)
	input := first(t, n, "sopro-palette-input")
	list := first(t, n, "sopro-palette-list")
	if !dialog.HasAttr("open") || dialog.Attr("aria-label") != "Type a command" {
		t.Fatalf("dialog = %s", dialog.HTML())
	}
	if a, _ := dom.ActiveElement(); !a.Equal(input) {
		t.Fatal("the field does not have the focus")
	}
	if input.Attr("role") != "combobox" || input.Attr("aria-controls") != list.Attr("id") || input.Attr("aria-expanded") != "true" || input.Attr("placeholder") != "Type a command" || list.Attr("role") != "listbox" {
		t.Fatalf("field = %s", input.HTML())
	}
	// Every command, those of a group together, the first one chosen.
	if got := strings.Join(options(), "|"); got != "New customer|Import customers|Go to orders|Sign out|Ação rápida" {
		t.Fatalf("commands = %s", got)
	}
	groups := n.ByClass("sopro-palette-group")
	if len(groups) != 2 || groups[0].Attr("role") != "group" || groups[0].Attr("aria-label") != "Customers" || first(t, groups[0], "sopro-palette-group-title").Text() != "Customers" {
		t.Fatalf("groups: %s", list.HTML())
	}
	if first(t, n.ByClass("sopro-palette-option")[0], "sopro-palette-keys").Text() != "Ctrl+N" {
		t.Fatal("the keys of a command are not shown")
	}
	if selected() != "New customer" || input.Attr("aria-activedescendant") != n.ByClass("sopro-palette-option")[0].Attr("id") {
		t.Fatalf("chosen = %q, %s", selected(), input.HTML())
	}

	// The arrows move over the results and around.
	key("ArrowDown")
	if selected() != "Import customers" || input.Attr("aria-activedescendant") != n.ByClass("sopro-palette-option")[1].Attr("id") {
		t.Fatalf("after the down arrow: %q", selected())
	}
	key("ArrowUp")
	key("ArrowUp")
	if selected() != "Ação rápida" {
		t.Fatalf("around: %q", selected())
	}

	// Every word typed, in the label, the group or the keywords, whatever
	// the case and the accents.
	typeText("cust")
	if got := strings.Join(options(), "|"); got != "New customer|Import customers" || selected() != "New customer" {
		t.Fatalf("cust: %s, chosen %q", got, selected())
	}
	typeText("IMPORT cust")
	if got := strings.Join(options(), "|"); got != "Import customers" {
		t.Fatalf("two words: %s", got)
	}
	typeText("pedidos")
	if got := strings.Join(options(), "|"); got != "Go to orders" {
		t.Fatalf("a keyword: %s", got)
	}
	typeText("acao")
	if got := strings.Join(options(), "|"); got != "Ação rápida" {
		t.Fatalf("without accents: %s", got)
	}
	typeText("zzz")
	if len(options()) != 0 || first(t, n, "sopro-palette-empty").Text() != "No results" || first(t, n, "sopro-palette-input").Attr("aria-activedescendant") != "" {
		t.Fatalf("nothing found: %s", dialog.HTML())
	}
	key("Enter")
	if len(ran) != 0 || !open.Get() {
		t.Fatal("Enter with nothing found did something")
	}

	// Enter runs the chosen command, after the palette closes.
	typeText("navigation")
	key("Enter")
	if open.Get() || dialog.HasAttr("open") || len(ran) != 1 || ran[0] != "orders" {
		t.Fatalf("after Enter: open %v, ran %v", open.Get(), ran)
	}
	// It opens empty again; a click runs a command; one without Run closes.
	open.Set(true)
	if len(options()) != 5 || selected() != "New customer" || first(t, n, "sopro-palette-input").Prop("value") != "" {
		t.Fatalf("opened again: %v, chosen %q", options(), selected())
	}
	n.ByClass("sopro-palette-option")[1].Click()
	if open.Get() || len(ran) != 2 || ran[1] != "import" {
		t.Fatalf("after a click: open %v, ran %v", open.Get(), ran)
	}
	open.Set(true)
	typeText("sign")
	key("Enter")
	if open.Get() {
		t.Fatal("a command without Run left the palette open")
	}
	// Escape is the dialog's own close.
	open.Set(true)
	dialog.CloseDialog()
	if open.Get() {
		t.Fatal("closing the dialog did not tell the signal")
	}
}

func TestCommandPaletteSource(t *testing.T) {
	open := reactive.NewSignal(false)
	loaded := reactive.NewSignal(false)
	var asked []string
	ran := ""
	n := render(t, ui.CommandPalette(open, "Search").Source(func(query string) []ui.Command {
		asked = append(asked, query)
		found := []ui.Command{{Label: "Button", Group: "Pages", Detail: "Library", Run: func() { ran = "button" }}}
		if loaded.Get() {
			found = append(found,
				ui.Command{Label: "Variant", Group: "Properties", Detail: "Button › Playground"},
				ui.Command{Label: "Buttons in a row", Group: "Pages"})
		}
		return found
	}, loaded))
	labels := func() string {
		var out []string
		for _, o := range n.ByClass("sopro-palette-label") {
			out = append(out, o.Text())
		}
		return strings.Join(out, "|")
	}

	open.Set(true)
	if strings.Join(asked, "|") != "" || len(asked) != 1 || labels() != "Button" {
		t.Fatalf("on opening: asked %q, shown %s", asked, labels())
	}
	if got := first(t, n, "sopro-palette-detail").Text(); got != "Library" {
		t.Fatalf("detail = %q", got)
	}
	first(t, n, "sopro-palette-input").Dispatch("input", dom.Event{TargetValue: "but"})
	if asked[len(asked)-1] != "but" {
		t.Fatalf("asked %q", asked)
	}

	// What arrives later is shown, for what is typed, in the order given: a
	// title at each change of group.
	loaded.Set(true)
	if asked[len(asked)-1] != "but" || labels() != "Button|Variant|Buttons in a row" {
		t.Fatalf("after loading: asked %q, shown %s", asked, labels())
	}
	if got := len(n.ByClass("sopro-palette-group")); got != 3 {
		t.Fatalf("groups = %d, want one for each run", got)
	}
	first(t, n, "sopro-palette-input").Key("Enter")
	if ran != "button" || open.Get() {
		t.Fatalf("ran %q, open %v", ran, open.Get())
	}

	// Closed, a change of what it depends on asks nothing.
	before := len(asked)
	loaded.Set(false)
	if len(asked) != before {
		t.Fatalf("asked while closed: %q", asked[before:])
	}
}
