package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// ---- Fieldset ----

var fieldsetKey = core.NewKey[reactive.Value[bool]]("ui.Fieldset")

// fieldsetState is set by the first Fieldset.Disabled, so that an
// application without one does not ship the lookup.
var fieldsetState func(ctx *core.Context, own reactive.Value[bool]) reactive.Value[bool]

// withinFieldset returns own combined with the state of the disabled
// Fieldset around the control, if there is one: a field inside a disabled
// group is not validated, as one disabled by itself is not.
func withinFieldset(ctx *core.Context, own reactive.Value[bool]) reactive.Value[bool] {
	if fieldsetState == nil {
		return own
	}
	return fieldsetState(ctx, own)
}

func lookupFieldset(ctx *core.Context, own reactive.Value[bool]) reactive.Value[bool] {
	outer, ok := core.Use(ctx, fieldsetKey)
	if !ok {
		return own
	}
	if own == nil {
		return outer
	}
	return reactive.NewComputed(ctx.Scope(), func() bool { return own.Get() || outer.Get() }, own, outer)
}

// FieldsetEl is the result of Fieldset.
type FieldsetEl struct {
	legend, help string
	disabled     reactive.Value[bool]
	children     []Component
	columns      int
	classes      []string
}

// Fieldset groups related controls under a caption, as a <fieldset> with
// its <legend>: a screen reader announces the caption with each control
// inside, which a heading above them does not do.
func Fieldset(legend string, children ...Component) *FieldsetEl {
	return &FieldsetEl{legend: legend, children: children}
}

// Help sets a text under the caption, announced with the group.
func (f *FieldsetEl) Help(text string) *FieldsetEl { f.help = text; return f }

// Disabled disables every control inside while v is true, and leaves their
// fields out of validation.
func (f *FieldsetEl) Disabled(v reactive.Value[bool]) *FieldsetEl {
	f.disabled, fieldsetState = v, lookupFieldset
	return f
}

// Columns lays the controls in n columns from 640px of width; below that
// there is one.
func (f *FieldsetEl) Columns(n int) *FieldsetEl { f.columns = n; return f }

// Class adds CSS classes to the fieldset.
func (f *FieldsetEl) Class(names ...string) *FieldsetEl {
	f.classes = append(f.classes, names...)
	return f
}

// Mount implements Component.
//
//go:noinline
func (f *FieldsetEl) Mount(ctx *core.Context) dom.Node {
	body := html.Div(f.children...).Class("sopro-fieldset-body")
	if f.columns > 1 {
		body.Class("sopro-fieldset-body--columns").Style("--sopro-columns", strconv.Itoa(f.columns))
	}
	root := html.El("fieldset", html.El("legend", html.Text(f.legend)).Class("sopro-fieldset-legend")).
		Class("sopro-fieldset").Class(f.classes...)
	if f.help != "" {
		id := NewID("sopro-fieldset")
		root.Attr("aria-describedby", id).Add(html.P(html.Text(f.help)).ID(id).Class("sopro-help"))
	}
	root.Add(body)
	if f.disabled == nil {
		return root.Mount(ctx)
	}
	root.BindBoolProp("disabled", f.disabled)
	return core.MountChild(ctx, core.Provide(fieldsetKey, withinFieldset(ctx, f.disabled), root))
}

// ---- FormSection ----

// FormSectionEl is the result of FormSection.
type FormSectionEl struct {
	title, description string
	level, columns     int
	aside              bool
	children           []Component
	classes            []string
}

// FormSection is a part of a long form with a heading: "Address",
// "Billing". Sections that follow one another are separated by a line.
// Use Fieldset when the caption must be announced with each control, as
// for a set of options; use FormSection to give a page of fields structure.
func FormSection(title string, children ...Component) *FormSectionEl {
	return &FormSectionEl{title: title, level: 2, children: children}
}

// Description sets a text under the heading.
func (s *FormSectionEl) Description(text string) *FormSectionEl { s.description = text; return s }

// Level sets the heading level, from 1 to 6 (default 2).
func (s *FormSectionEl) Level(n int) *FormSectionEl {
	if n < 1 || n > 6 {
		panic("ui: heading level must be between 1 and 6")
	}
	s.level = n
	return s
}

// Aside puts the heading and the description beside the controls from
// 768px of width, the usual arrangement of a settings page.
func (s *FormSectionEl) Aside() *FormSectionEl { s.aside = true; return s }

// Columns lays the controls in n columns from 640px of width.
func (s *FormSectionEl) Columns(n int) *FormSectionEl { s.columns = n; return s }

// Class adds CSS classes to the section.
func (s *FormSectionEl) Class(names ...string) *FormSectionEl {
	s.classes = append(s.classes, names...)
	return s
}

// Mount implements Component.
//
//go:noinline
func (s *FormSectionEl) Mount(ctx *core.Context) dom.Node {
	id := NewID("sopro-form-section")
	head := html.Div(html.El("h"+strconv.Itoa(s.level), html.Text(s.title)).ID(id).Class("sopro-form-section-title")).
		Class("sopro-form-section-head")
	if s.description != "" {
		head.Add(html.P(html.Text(s.description)).Class("sopro-help"))
	}
	body := html.Div(s.children...).Class("sopro-fieldset-body")
	if s.columns > 1 {
		body.Class("sopro-fieldset-body--columns").Style("--sopro-columns", strconv.Itoa(s.columns))
	}
	root := html.El("section", head, body).Attr("aria-labelledby", id).Class("sopro-form-section").Class(s.classes...)
	if s.aside {
		root.Class("sopro-form-section--aside")
	}
	return root.Mount(ctx)
}

// ---- CheckboxGroup ----

// CheckGroupEl is the result of CheckboxGroup.
type CheckGroupEl struct {
	fieldBase[*CheckGroupEl]
	f       *Field[[]string]
	options []Option
	follow  *followed
	inline  bool
}

// CheckboxGroup returns a set of checkboxes bound to a list: the field
// holds the Values of the checked options, in the order of the options.
// Create the field with NewListField.
func CheckboxGroup(f *Field[[]string], options ...Option) *CheckGroupEl {
	g := &CheckGroupEl{f: f, options: options}
	g.self = g
	return g
}

// OptionsOf makes the options follow a value, in the place of those given
// at construction. What is checked and is not among the options stays in the
// field until the user changes one of them.
func (g *CheckGroupEl) OptionsOf(options reactive.Value[[]Option]) *CheckGroupEl {
	g.follow = followOptions(options)
	return g
}

// Inline lays the options in a row that wraps, instead of one per line.
func (g *CheckGroupEl) Inline() *CheckGroupEl { g.inline = true; return g }

// Mount implements Component.
//
//go:noinline
func (g *CheckGroupEl) Mount(ctx *core.Context) dom.Node {
	f := g.f
	id := NewID("sopro-field")
	described, help, _ := g.described(id)
	invalid := reactive.NewComputed(ctx.Scope(), func() string {
		if f.shown.Get() != "" {
			return "true"
		}
		return "false"
	}, f.shown)
	group := html.El("fieldset", g.legend()).
		Class("sopro-radio-group").Attr("aria-describedby", described).
		On("focusout", func(dom.Event) { f.Touch() })
	if g.inline {
		group.Class("sopro-radio-group--inline")
	}
	g.dress(group)
	var control html.Ref
	g.addOptions(group, &control, g.options, g.follow, nil, func(o Option) *html.Element {
		box := html.Input("checkbox").Class("sopro-checkbox").Attr("value", o.Value).
			Attr("aria-describedby", id+"-error").BindAttr("aria-invalid", invalid).
			On("change", func(e dom.Event) {
				// Rebuilt in the order of the options, whatever the order of the clicks.
				had := f.Get()
				next := make([]string, 0, len(had)+1)
				options := g.options
				if g.follow != nil {
					options = g.follow.options.Get()
				}
				for _, opt := range options {
					on := opt.Value == o.Value && e.Checked() || opt.Value != o.Value && holds(had, opt.Value)
					if on {
						next = append(next, opt.Value)
					}
				}
				f.Set(next)
			}).
			Use(func(ctx *core.Context, n dom.Node) {
				reactive.NewEffect(ctx.Scope(), func() {
					if on := holds(f.Get(), o.Value); n.BoolProp("checked") != on {
						n.SetBoolProp("checked", on)
					}
				}, f)
			})
		if g.disabled != nil {
			box.BindBoolProp("disabled", g.disabled)
		}
		return box
	})
	attach(ctx, f, &control, g.disabled)
	return html.Div(group, help,
		errorLine(id+"-error", f.shown),
	).Class("sopro-field").Class(g.classes...).Mount(ctx)
}

func holds(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// ---- InputGroup ----

// InputGroupEl is the result of InputGroup.
type InputGroupEl struct {
	label, help string
	required    bool
	children    []Component
	columns     []string
	classes     []string
}

// InputGroup joins several controls in one row under one label: a country
// code and a number, a search text and its button, a value and its unit.
//
//	ui.InputGroup(
//	    ui.Select(unit, units...).Attr("aria-label", "Unit"),
//	    ui.Input(amount).Attr("aria-label", "Amount"),
//	    ui.Button("Convert"),
//	).Label("Conversion")
//
// The controls inside take no Label of their own; give each an aria-label,
// which is what a screen reader says after the label of the group.
func InputGroup(children ...Component) *InputGroupEl {
	return &InputGroupEl{children: children}
}

// Label sets the visible label of the group.
func (g *InputGroupEl) Label(text string) *InputGroupEl { g.label = text; return g }

// Help sets a text under the group, announced with it.
func (g *InputGroupEl) Help(text string) *InputGroupEl { g.help = text; return g }

// Required shows the required mark beside the label.
func (g *InputGroupEl) Required() *InputGroupEl { g.required = true; return g }

// Columns sets the width of each control, as CSS grid tracks: "7em",
// "1fr", "auto". Without it text controls share the row and buttons take
// what they need.
func (g *InputGroupEl) Columns(tracks ...string) *InputGroupEl { g.columns = tracks; return g }

// Class adds CSS classes to the group.
func (g *InputGroupEl) Class(names ...string) *InputGroupEl {
	g.classes = append(g.classes, names...)
	return g
}

// Mount implements Component.
//
//go:noinline
func (g *InputGroupEl) Mount(ctx *core.Context) dom.Node {
	id := NewID("sopro-field")
	row := html.Div(g.children...).Class("sopro-control-row")
	if len(g.columns) > 0 {
		tracks := ""
		for i, t := range g.columns {
			if i > 0 {
				tracks += " "
			}
			tracks += t
		}
		row.Class("sopro-control-row--grid").Style("grid-template-columns", tracks)
	}
	root := html.Div().Attr("role", "group").Class("sopro-field", "sopro-control-group").Class(g.classes...)
	if g.label != "" {
		label := html.Span(html.Text(g.label)).ID(id + "-label").Class("sopro-label")
		if g.required {
			label.Add(html.Span(html.Text(" *")).Class("sopro-required").Attr("aria-hidden", "true"))
		}
		root.Attr("aria-labelledby", id+"-label").Add(label)
	}
	root.Add(row)
	if g.help != "" {
		root.Attr("aria-describedby", id+"-help").Add(html.P(html.Text(g.help)).ID(id + "-help").Class("sopro-help"))
	}
	return root.Mount(ctx)
}
