package ui

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// Command is one entry of a CommandPalette.
type Command struct {
	Label string
	// Group puts the command under a title with the others of the group.
	Group string
	// Keys is the shortcut shown at the end of the line, as text: see
	// ShortcutLabel. It is only shown.
	Keys string
	// Keywords are other words the command is found by.
	Keywords string
	// Detail is a second line under the label, smaller: where the thing
	// is, or a few words about it. It is shown, not searched.
	Detail string
	Icon   Component
	// Run is called after the palette closes.
	Run func()
}

// paletteMax is how many commands are shown at once.
const paletteMax = 50

// PaletteEl is the result of CommandPalette.
type PaletteEl struct {
	open     *reactive.Signal[bool]
	label    string
	commands []Command
	source   func(query string) []Command
	deps     []reactive.Source
	hint     string
	grouped  bool
	footer   []Component
}

// CommandPalette returns a dialog, shown while open is true, in which the
// user types to find a command and runs it with Enter. label is the name of
// the field and the text shown in it while it is empty.
//
// Every word typed has to be in the label, the group or the keywords of a
// command, whatever the case and the accents. The up and down arrows move
// over the results, Enter or a click runs one and Escape closes the
// dialog. Open it from a button and from a Shortcut, such as "mod+k".
func CommandPalette(open *reactive.Signal[bool], label string, commands ...Command) *PaletteEl {
	return &PaletteEl{open: open, label: label, commands: commands}
}

// Source makes the palette show what find returns for what was typed,
// instead of looking in a fixed list: the results of a search over
// records, pages or anything the application holds. The commands are shown
// in the order they come, a title above each run of the same group, and
// only the first fifty.
//
// find is asked when the palette opens, with "", at each thing typed, and
// again when one of deps changes while the palette is open, which is how
// results that arrive later, from a server or a file, get shown.
//
//	ui.CommandPalette(open, "Search customers").Source(func(query string) []ui.Command {
//	    return matches(customers.Get(), query)
//	}, customers)
func (p *PaletteEl) Source(find func(query string) []Command, deps ...reactive.Source) *PaletteEl {
	p.source, p.deps = find, deps
	return p
}

// Placeholder sets the text shown in the field while it is empty, when it is
// not the name of the field: "Type a name, a page or an order number".
func (p *PaletteEl) Placeholder(text string) *PaletteEl { p.hint = text; return p }

// Grouped puts together the commands of a group that Source returns apart,
// as results ordered by how well they match are. The groups come in the
// order of their first command.
func (p *PaletteEl) Grouped() *PaletteEl { p.grouped = true; return p }

// Footer shows a line under the results that does not scroll: what the keys
// do, or a link to a full search.
func (p *PaletteEl) Footer(children ...Component) *PaletteEl { p.footer = children; return p }

// together returns the commands with those of each group one after the
// other, and only as many as are shown.
func together(all []Command) []Command {
	var groups []string
	for _, c := range all {
		known := false
		for _, g := range groups {
			known = known || g == c.Group
		}
		if !known {
			groups = append(groups, c.Group)
		}
	}
	out := make([]Command, 0, min(len(all), paletteMax))
	for _, g := range groups {
		for _, c := range all {
			if c.Group == g && len(out) < paletteMax {
				out = append(out, c)
			}
		}
	}
	return out
}

// find returns what to show for the query: what the source says, or the
// commands that have every word of the query, those of a group together,
// in the order the groups first appear.
func (p *PaletteEl) find(query string) []Command {
	if p.source != nil {
		found := p.source(query)
		if len(found) > paletteMax {
			found = found[:paletteMax]
		}
		if p.grouped {
			return together(found)
		}
		return found
	}
	words := strings.Fields(query)
	var hits []Command
	for _, c := range p.commands {
		text := c.Label + " " + c.Group + " " + c.Keywords
		ok := true
		for _, w := range words {
			if !ContainsFold(text, w) {
				ok = false
				break
			}
		}
		if ok {
			hits = append(hits, c)
		}
	}
	return together(hits)
}

// Mount implements Component.
//
//go:noinline
func (p *PaletteEl) Mount(ctx *core.Context) dom.Node {
	listID := NewID("sopro-palette")
	active := reactive.NewSignal(0)
	rev := reactive.NewSignal(0) // counts the changes of what is shown
	var shown []Command
	query := ""
	optionID := func(at int) string { return listID + "-" + strconv.Itoa(at) }
	run := func(at int) {
		if at < 0 || at >= len(shown) {
			return
		}
		c := shown[at]
		p.open.Set(false)
		if c.Run != nil {
			c.Run()
		}
	}
	move := func(delta int) {
		if len(shown) == 0 {
			return
		}
		at := ((active.Get()+delta)%len(shown) + len(shown)) % len(shown)
		active.Set(at)
		if n, ok := dom.Query("#" + optionID(at)); ok {
			n.Reveal()
		}
	}

	content := core.Func(func(cctx *core.Context) core.Component {
		sc := cctx.Scope()
		hint := p.hint
		if hint == "" {
			hint = p.label
		}
		query = ""
		shown = p.find("")
		active.Set(0)
		if len(p.deps) > 0 {
			first := true
			reactive.NewEffect(sc, func() {
				if first {
					first = false
					return
				}
				shown = p.find(query)
				active.Set(0)
				rev.Set(rev.Get() + 1)
			}, p.deps...)
		}
		input := html.Input("text").Class("sopro-input", "sopro-palette-input").
			Attr("role", "combobox").Attr("aria-expanded", "true").Attr("aria-controls", listID).
			Attr("aria-autocomplete", "list").Attr("aria-label", p.label).Attr("placeholder", hint).
			Attr("autocomplete", "off").
			BindAttr("aria-activedescendant", reactive.NewComputed(sc, func() string {
				if len(shown) == 0 {
					return ""
				}
				return optionID(active.Get())
			}, active, rev)).
			On("input", func(e dom.Event) {
				query = e.Value()
				shown = p.find(query)
				active.Set(0)
				rev.Set(rev.Get() + 1)
			}).
			On("keydown", func(e dom.Event) {
				switch e.Key() {
				case "ArrowDown":
					move(1)
				case "ArrowUp":
					move(-1)
				case "Enter":
					run(active.Get())
				default:
					return
				}
				e.PreventDefault()
			})
		results := core.Switch(rev, func(int) Component {
			return core.Func(func(ic *core.Context) core.Component {
				sc := ic.Scope() // of this list: what follows a value goes away with it
				list := html.Div().Class("sopro-palette-list").ID(listID).Attr("role", "listbox").Attr("aria-label", p.label)
				holder, group := list, ""
				for at, c := range shown {
					if c.Group != group {
						group, holder = c.Group, list
						if group != "" {
							holder = html.Div(
								html.Div(html.Text(group)).Class("sopro-palette-group-title").Attr("aria-hidden", "true"),
							).Class("sopro-palette-group").Attr("role", "group").Attr("aria-label", group)
							list.Add(holder)
						}
					}
					option := html.Div().Class("sopro-palette-option").ID(optionID(at)).Attr("role", "option").
						BindAttr("aria-selected", reactive.NewComputed(sc, func() string { return boolText(active.Get() == at) }, active)).
						OnClick(func() { run(at) })
					if c.Icon != nil {
						option.Add(c.Icon)
					}
					label := html.Span(html.Text(c.Label)).Class("sopro-palette-label")
					if c.Detail != "" {
						label = html.Span(label, html.Span(html.Text(c.Detail)).Class("sopro-palette-detail")).Class("sopro-palette-text")
					}
					option.Add(label)
					if c.Keys != "" {
						option.Add(html.Span(html.Text(c.Keys)).Class("sopro-palette-keys"))
					}
					holder.Add(option)
				}
				box := html.Div(list).Class("sopro-palette-results")
				if len(shown) == 0 {
					box.Add(html.Div(html.Text(locale.NoResults)).Class("sopro-palette-empty").Attr("role", "status"))
				}
				return box
			})
		})
		box := html.Div(input, results).Class("sopro-palette-box")
		if len(p.footer) > 0 {
			box.Add(html.Div(p.footer...).Class("sopro-palette-foot"))
		}
		return box
	})

	var n dom.Node
	n = html.El("dialog", core.If(p.open, content, nil)).Class("sopro-dialog", "sopro-palette").
		Attr("aria-label", p.label).
		On("close", func(dom.Event) { // Escape, or CloseDialog below; not a close from before it was opened again
			if !n.BoolProp("open") {
				p.open.Set(false)
			}
		}).
		On("click", func(e dom.Event) {
			if e.TargetIs(n) { // the backdrop
				p.open.Set(false)
			}
		}).Mount(ctx)
	sync := func() {
		if p.open.Get() {
			n.ShowModal()
		} else {
			n.CloseDialog()
		}
	}
	// As in Dialog: the content exists before showModal looks for what to
	// focus, and the first state is applied once the element is in the page.
	first := true
	reactive.NewEffect(ctx.Scope(), func() {
		if first {
			first = false
			return
		}
		sync()
	}, p.open)
	ctx.OnMount(sync)
	return n
}
