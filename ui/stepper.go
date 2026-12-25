package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// Step is one step of a Stepper.
type Step struct {
	Title string
	// Description is a line under the title. It may be empty.
	Description string
	// Content renders the step while it is the current one. It may be nil.
	Content func() Component
	// Invalid, when set, marks the step as having something to correct.
	Invalid reactive.Value[bool]
}

// StepperEl is the result of Stepper.
type StepperEl struct {
	current  *reactive.Signal[int]
	steps    []Step
	vertical bool
	free     bool
	label    string
	classes  []string
}

// Stepper returns the steps of a task, numbered and in order, with the
// content of the current one under them. current is the position of the
// current step, from zero; the application changes it, usually with its own
// Back and Next buttons, after checking what the step asks for.
//
// The steps before the current one are marked as completed. The user goes
// back to a step already visited by clicking it; a step not reached yet
// cannot be clicked, unless Free is set.
//
// The content of a step is mounted when the step becomes the current one
// and unmounted when it stops being it: keep what the user types in
// signals of the application.
func Stepper(current *reactive.Signal[int], steps ...Step) *StepperEl {
	return &StepperEl{current: current, steps: steps}
}

// Vertical puts the steps in a column beside the content.
func (s *StepperEl) Vertical() *StepperEl { s.vertical = true; return s }

// Free lets the user go to any step, in any order.
func (s *StepperEl) Free() *StepperEl { s.free = true; return s }

// Label names the list of steps for assistive technology.
func (s *StepperEl) Label(text string) *StepperEl { s.label = text; return s }

// Class adds CSS classes to the stepper.
func (s *StepperEl) Class(names ...string) *StepperEl {
	s.classes = append(s.classes, names...)
	return s
}

// Mount implements Component.
//
//go:noinline
func (s *StepperEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	// The furthest step the user has been at.
	reached := reactive.NewSignal(s.current.Get())
	reactive.NewEffect(sc, func() {
		if at := s.current.Get(); at > reached.Get() {
			reached.Set(at)
		}
	}, s.current)

	list := html.Ol().Class("sopro-steps")
	if s.label != "" {
		list.Attr("aria-label", s.label)
	}
	for i, step := range s.steps {
		isCurrent := reactive.NewComputed(sc, func() bool { return s.current.Get() == i }, s.current)
		done := reactive.NewComputed(sc, func() bool { return s.current.Get() > i }, s.current)
		invalid := step.Invalid
		if invalid == nil {
			invalid = reactive.NewSignal(false)
		}
		// What the mark shows, and what is read after the title.
		mark := reactive.NewComputed(sc, func() string {
			switch {
			case invalid.Get():
				return "!"
			case done.Get():
				return "✓"
			}
			return strconv.Itoa(i + 1)
		}, done, invalid)
		status := reactive.NewComputed(sc, func() string {
			switch {
			case invalid.Get():
				return ", " + locale.StepInvalid
			case done.Get():
				return ", " + locale.StepDone
			}
			return ""
		}, done, invalid)

		text := html.Span(html.Span(html.Text(step.Title)).Class("sopro-step-title")).Class("sopro-step-text")
		if step.Description != "" {
			text.Add(html.Span(html.Text(step.Description)).Class("sopro-step-description"))
		}
		button := html.Button(
			html.Span(html.TextOf(mark)).Class("sopro-step-mark").Attr("aria-hidden", "true"),
			text,
			html.Span(html.TextOf(status)).Class("sopro-sr-only"),
		).Class("sopro-step-button").
			BindAttrWhen("aria-current", "step", isCurrent).
			OnClick(func() { s.current.Set(i) })
		if !s.free {
			button.BindBoolProp("disabled", reactive.NewComputed(sc, func() bool { return i > reached.Get() }, reached))
		}
		list.Add(html.Li(button).Class("sopro-step").
			BindClass("is-current", isCurrent).BindClass("is-done", done).BindClass("is-invalid", invalid))
	}

	panel := html.Div(core.Switch(s.current, func(at int) Component {
		if at < 0 || at >= len(s.steps) || s.steps[at].Content == nil {
			return nil
		}
		return s.steps[at].Content()
	})).Class("sopro-step-panel").Attr("role", "group").
		BindAttr("aria-label", reactive.NewComputed(sc, func() string {
			if at := s.current.Get(); at >= 0 && at < len(s.steps) {
				return s.steps[at].Title
			}
			return ""
		}, s.current))

	root := html.Div(list, panel).Class("sopro-stepper").Class(s.classes...)
	if s.vertical {
		root.Class("sopro-stepper--vertical")
	}
	return root.Mount(ctx)
}
