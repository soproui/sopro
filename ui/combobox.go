package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// ComboEl is the result of Combobox and MultiSelect.
type ComboEl struct {
	fieldBase[*ComboEl]
	single  *Field[string]
	multi   *Field[[]string]
	options []Option
	search  func(query string, done func([]Option)) (cancel func())
	delay   int
	empty   string
	remove  func(label string) string
	known   reactive.Value[[]Option]
}

// Combobox returns a text control with a list of suggestions: the user
// types to filter the options and picks one. The field holds the Value of
// the option picked, or "" when there is none; the control shows its Label.
//
// Keyboard: the down and up arrows open the list and move in it, Enter
// picks, Escape closes. Leaving the control with a text that matches no
// option restores the last choice; leaving it empty clears the field.
//
// With Search the options come from the application, typically from the
// server, which makes it an autocomplete.
func Combobox(f *Field[string], options ...Option) *ComboEl {
	c := &ComboEl{single: f, options: options}
	return c.init()
}

// MultiSelect is a Combobox that picks several options. The field holds
// their Values, in the order they were picked; each one is shown as a chip
// with a button to remove it, and Backspace in the empty control removes
// the last. Create the field with NewListField.
func MultiSelect(f *Field[[]string], options ...Option) *ComboEl {
	c := &ComboEl{multi: f, options: options}
	return c.init()
}

func (c *ComboEl) init() *ComboEl {
	c.self = c
	c.delay = 200
	c.empty = locale.NoResults
	c.remove = locale.Remove
	return c
}

// Search makes the suggestions come from fn instead of from the options
// given at construction. fn is called with what the user typed, after a
// short pause, and answers by calling done, now or later; it returns the
// function that cancels the request, which is called when a newer search
// replaces it. Options given at construction are still used to show the
// label of the initial value.
func (c *ComboEl) Search(fn func(query string, done func([]Option)) (cancel func())) *ComboEl {
	c.search = fn
	return c
}

// Known gives the control options whose labels it should know although no
// search has returned them yet: typically the option of a value that came
// from the URL or from a saved record, loaded on its own. Until it is
// known, a value is shown as it is.
func (c *ComboEl) Known(v reactive.Value[[]Option]) *ComboEl { c.known = v; return c }

// EmptyText sets what the list shows when nothing matches (default "No
// results").
func (c *ComboEl) EmptyText(text string) *ComboEl { c.empty = text; return c }

// RemoveLabel sets the accessible name of the button that removes a chosen
// option of a MultiSelect (default "Remove " followed by its label).
func (c *ComboEl) RemoveLabel(fn func(label string) string) *ComboEl { c.remove = fn; return c }

// Mount implements Component.
//
//go:noinline
func (c *ComboEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	labels := map[string]string{}
	for _, o := range c.options {
		labels[o.Value] = o.Label
	}
	labelOf := func(value string) string {
		if l, ok := labels[value]; ok {
			return l
		}
		return value
	}
	chosen := func(value string) bool {
		if c.multi == nil {
			return c.single.Get() == value
		}
		for _, v := range c.multi.Get() {
			if v == value {
				return true
			}
		}
		return false
	}

	open := reactive.NewSignal(false)
	active := reactive.NewSignal(-1)
	rev := reactive.NewSignal(0)     // bumped when the list must be drawn again
	learned := reactive.NewSignal(0) // bumped when Known brings new labels
	var results []Option
	var control, anchor, list html.Ref
	listID := NewID("sopro-listbox")

	show := func(found []Option) {
		for _, o := range found {
			labels[o.Value] = o.Label
		}
		results = found
		reactive.Batch(func() {
			if len(found) > 0 {
				active.Set(0)
			} else {
				active.Set(-1)
			}
			rev.Set(rev.Get() + 1)
		})
	}
	var cancelSearch, cancelDelay func()
	stopSearch := func() {
		if cancelDelay != nil {
			cancelDelay()
			cancelDelay = nil
		}
		if cancelSearch != nil {
			cancelSearch()
			cancelSearch = nil
		}
	}
	ctx.OnCleanup(stopSearch)
	find := func(query string, wait bool) {
		stopSearch()
		if c.search == nil {
			var found []Option
			for _, o := range c.options {
				if query == "" || ContainsFold(o.Label, query) {
					found = append(found, o)
				}
			}
			show(found)
			return
		}
		run := func() {
			cancelDelay = nil
			cancelSearch = c.search(query, func(found []Option) {
				cancelSearch = nil
				show(found)
			})
		}
		if wait && c.delay > 0 {
			cancelDelay = dom.SetTimeout(c.delay, run)
		} else {
			run()
		}
	}

	setText := func(text string) {
		if n, ok := control.Node(); ok {
			n.SetProp("value", text)
		}
	}
	text := func() string {
		if n, ok := control.Node(); ok {
			return n.Prop("value")
		}
		return ""
	}
	// settle puts in the control the text that matches the field.
	settle := func() {
		if c.multi != nil {
			setText("")
		} else {
			setText(labelOf(c.single.Get()))
		}
	}
	closeList := func() {
		stopSearch()
		open.Set(false)
	}
	openList := func() {
		if !open.Get() {
			find("", false)
			open.Set(true)
		}
	}
	pick := func(i int) {
		if i < 0 || i >= len(results) {
			return
		}
		o := results[i]
		if c.multi == nil {
			c.single.Set(o.Value)
			setText(o.Label)
			closeList()
			return
		}
		var next []string
		found := false
		for _, v := range c.multi.Get() {
			if v == o.Value {
				found = true
				continue
			}
			next = append(next, v)
		}
		if !found {
			next = append(next, o.Value)
		}
		c.multi.Set(next)
		setText("")
		find("", false) // the list stays open, showing every option again
	}
	move := func(delta int) {
		if !open.Get() {
			openList()
			return
		}
		if n := len(results); n > 0 {
			active.Set(((active.Get()+delta)%n + n) % n)
		}
	}
	touch := func() {
		if c.multi != nil {
			c.multi.Touch()
		} else {
			c.single.Touch()
		}
	}

	expanded := reactive.NewComputed(sc, func() string {
		if open.Get() {
			return "true"
		}
		return "false"
	}, open)
	activeID := reactive.NewComputed(sc, func() string {
		if !open.Get() || active.Get() < 0 {
			return ""
		}
		return listID + "-" + strconv.Itoa(active.Get())
	}, open, active)

	shown := c.shownMessage()
	root := c.frame(ctx, shown, func(p fieldFrame) core.Component {
		input := p.decorate(html.Input("text")).ID(p.id).Ref(&control).
			Attr("role", "combobox").Attr("autocomplete", "off").
			Attr("aria-autocomplete", "list").Attr("aria-controls", listID).
			BindAttr("aria-expanded", expanded).BindAttr("aria-activedescendant", activeID).
			OnClick(openList).
			On("input", func(e dom.Event) {
				find(e.Value(), true)
				open.Set(true)
			}).
			On("keydown", func(e dom.Event) {
				switch e.Key() {
				case "ArrowDown":
					move(1)
				case "ArrowUp":
					move(-1)
				case "Enter":
					if !open.Get() || active.Get() < 0 {
						return // let the form submit
					}
					pick(active.Get())
				case "Escape":
					if !open.Get() {
						return
					}
					e.StopPropagation() // do not also close an enclosing dialog
					closeList()
					settle()
				case "Backspace":
					if c.multi != nil && text() == "" {
						if v := c.multi.Get(); len(v) > 0 {
							c.multi.Set(append([]string(nil), v[:len(v)-1]...))
						}
					}
					return
				default:
					return
				}
				e.PreventDefault()
			}).
			On("blur", func(dom.Event) {
				if c.multi == nil && text() == "" {
					c.single.Set("")
				}
				closeList()
				settle()
				touch()
			})

		// What follows a value inside a list that is built again is of the
		// scope of what was built, and goes away with it.
		listbox := html.Div(core.Switch(rev, func(int) Component {
			box := html.Div().Class("sopro-combo-options")
			if len(results) == 0 {
				return box.Add(html.Div(html.Text(c.empty)).Class("sopro-combo-empty"))
			}
			return core.Func(func(ic *core.Context) core.Component {
				sc := ic.Scope()
				for i, o := range results {
					selected := "false"
					if chosen(o.Value) {
						selected = "true"
					}
					box.Add(html.Div(html.Text(o.Label)).Class("sopro-combo-option").
						ID(listID+"-"+strconv.Itoa(i)).Attr("role", "option").Attr("aria-selected", selected).
						BindClass("is-active", reactive.NewComputed(sc, func() bool { return active.Get() == i }, active)).
						// Keep focus in the control: the click must not blur it.
						On("mousedown", func(e dom.Event) { e.PreventDefault() }).
						OnClick(func() { pick(i) }))
				}
				return box
			})
		})).Class("sopro-combo-list").ID(listID).Attr("role", "listbox").
			Attr("popover", "manual").Attr("data-fit", "").Attr("aria-labelledby", p.labelID).Ref(&list)
		if c.multi != nil {
			listbox.Attr("aria-multiselectable", "true")
		}

		if c.multi == nil {
			return html.Div(input.Class("sopro-input", "sopro-combo-input").Ref(&anchor), listbox).Class("sopro-combo")
		}
		var chip func(sc *reactive.Scope, v string) Component
		chips := core.For(c.multi, func(v string) string { return v }, func(v string) Component {
			// The label of a value may arrive later, through Known.
			return core.Func(func(ic *core.Context) core.Component {
				return chip(ic.Scope(), v)
			})
		})
		chip = func(sc *reactive.Scope, v string) Component {
			return html.Span(
				html.Span(html.TextFunc(learned, func(int) string { return labelOf(v) })),
				html.Button(icons.Close()).Class("sopro-chip-remove").Attr("type", "button").
					BindAttr("aria-label", reactive.NewComputed(sc, func() string { return c.remove(labelOf(v)) }, learned)).
					OnClick(func() {
						var next []string
						for _, other := range c.multi.Get() {
							if other != v {
								next = append(next, other)
							}
						}
						c.multi.Set(next)
						rev.Set(rev.Get() + 1)
						if n, ok := control.Node(); ok {
							n.Focus()
						}
					}),
			).Class("sopro-chip")
		}
		return html.Div(
			html.Div(chips, input.Class("sopro-combo-input")).Class("sopro-input", "sopro-combo-box").Ref(&anchor),
			listbox,
		).Class("sopro-combo")
	})

	if c.multi != nil {
		attach(ctx, c.multi, &control, c.disabled)
	} else {
		attach(ctx, c.single, &control, c.disabled)
	}
	ctx.OnMount(func() {
		settle()
		node, _ := list.Node()
		target, _ := anchor.Node()
		var release func()
		hide := func() {
			if release != nil {
				release()
				release = nil
				node.ToggleClass("is-open", false)
			}
		}
		reactive.NewEffect(sc, func() {
			if open.Get() && release == nil {
				node.ToggleClass("is-open", true)
				release = node.AnchorTo(target, "bottom")
			} else if !open.Get() {
				hide()
			}
		}, open)
		ctx.OnCleanup(hide)
		// The option the arrows are on stays in view.
		reactive.NewEffect(sc, func() {
			if id := activeID.Get(); id != "" {
				for _, o := range node.ByRole("option") {
					if o.Attr("id") == id {
						o.Reveal()
						break
					}
				}
			}
		}, activeID)
		if c.known != nil {
			reactive.NewEffect(sc, func() {
				for _, o := range c.known.Get() {
					labels[o.Value] = o.Label
				}
				if !open.Get() {
					settle()
				}
				learned.Set(learned.Get() + 1)
			}, c.known)
		}
		// A value set by the application shows its label.
		if c.multi == nil {
			reactive.NewEffect(sc, func() {
				if !open.Get() {
					settle()
				}
			}, c.single)
		}
	})
	return root.Mount(ctx)
}

func (c *ComboEl) shownMessage() reactive.Value[string] {
	if c.multi != nil {
		return c.multi.shown
	}
	return c.single.shown
}
