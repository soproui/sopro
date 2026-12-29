package ui

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// SegmentedEl is the result of Segmented.
type SegmentedEl struct {
	value    *reactive.Signal[string]
	options  []Option
	icons    map[string]Component
	change   func(string)
	disabled reactive.Value[bool]
	el       *html.Element
}

// Segmented returns a few buttons joined in a row, of which one is always
// chosen: a period, a level of access, a way to see a list. value holds the
// Value of the chosen option.
//
// Keyboard: the row is one stop, and the arrows choose. Always set Label.
// In a form that is submitted, or with more than five options, use a
// RadioGroup or a Select.
//
//	ui.Segmented(period, ui.Option{Value: "month", Label: "Month"},
//	    ui.Option{Value: "week", Label: "Week"}).Label("Period")
func Segmented(value *reactive.Signal[string], options ...Option) *SegmentedEl {
	return &SegmentedEl{value: value, options: options,
		el: html.Div().Class("sopro-segmented").Attr("role", "radiogroup")}
}

// Label names the choice for assistive technology.
func (s *SegmentedEl) Label(text string) *SegmentedEl { return s.Attr("aria-label", text) }

// OnChange sets a function called when the user chooses another option,
// after the value changed. Choosing the same one again does not call it.
func (s *SegmentedEl) OnChange(fn func(value string)) *SegmentedEl { s.change = fn; return s }

// Icon shows an icon before the text of the option with that value.
func (s *SegmentedEl) Icon(value string, icon Component) *SegmentedEl {
	if s.icons == nil {
		s.icons = map[string]Component{}
	}
	s.icons[value] = icon
	return s
}

// Disabled makes the whole choice refuse a press while v is true.
func (s *SegmentedEl) Disabled(v reactive.Value[bool]) *SegmentedEl { s.disabled = v; return s }

// Block makes the options share the whole width.
func (s *SegmentedEl) Block() *SegmentedEl { return s.Class("sopro-segmented--block") }

// Class adds CSS classes.
func (s *SegmentedEl) Class(names ...string) *SegmentedEl { s.el.Class(names...); return s }

// Attr sets an attribute.
func (s *SegmentedEl) Attr(name, value string) *SegmentedEl { s.el.Attr(name, value); return s }

// Mount implements Component.
//
//go:noinline
func (s *SegmentedEl) Mount(ctx *core.Context) dom.Node {
	name := NewID("sopro-segmented")
	for _, o := range s.options {
		// The radios of the browser bring the arrows and what is announced.
		input := html.Input("radio").Class("sopro-segmented-input").Attr("name", name).Attr("value", o.Value).
			BindBoolProp("checked", reactive.NewComputed(ctx.Scope(), func() bool { return s.value.Get() == o.Value }, s.value)).
			On("change", func(dom.Event) {
				if s.value.Get() == o.Value {
					return
				}
				s.value.Set(o.Value)
				if s.change != nil {
					s.change(o.Value)
				}
			})
		if s.disabled != nil {
			input.BindBoolProp("disabled", s.disabled)
		}
		option := html.Label(input).Class("sopro-segmented-option")
		if icon := s.icons[o.Value]; icon != nil {
			option.Add(icon)
		}
		s.el.Add(option.Add(html.Span(html.Text(o.Label))))
	}
	return s.el.Mount(ctx)
}
