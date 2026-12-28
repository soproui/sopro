//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// What every control of a form can be, for their playgrounds: so the same
// properties have the same names and are in the same place on every page.

// fieldish is what the controls of a form have in common.
type fieldish[S any] interface {
	Help(text string) S
	Required() S
	Disabled(v reactive.Value[bool]) S
	LabelPosition(p ui.LabelPosition) S
}

// formState is the part of the state of a playground that every control
// has.
type formState struct {
	position                 string
	help, required, disabled bool
}

// fieldKnobs adds the properties every control of a form has and returns
// what reads them.
func fieldKnobs(k *knobs) func() formState {
	position := k.pick("Label position", "above", "beside", "inset", "floating")
	help := k.flag("Help text", false)
	required := k.flag("Required", false)
	disabled := k.flag("Disabled", false)
	return func() formState {
		return formState{position.Get(), help.Get(), required.Get(), disabled.Get()}
	}
}

// dress applies the state to a control. help is the text of the help.
func dress[S fieldish[S]](c S, s formState, help string) S {
	switch s.position {
	case "beside":
		c.LabelPosition(ui.LabelBeside)
	case "inset":
		c.LabelPosition(ui.LabelInset)
	case "floating":
		c.LabelPosition(ui.LabelFloating)
	}
	if s.help {
		c.Help(help)
	}
	if s.required {
		c.Required()
	}
	if s.disabled {
		c.Disabled(reactive.NewSignal(true))
	}
	return c
}

// source is the code of the state, to put after the label of a control.
func (s formState) source(help string) string {
	out := ""
	switch s.position {
	case "beside":
		out += ".\n\tLabelPosition(ui.LabelBeside)"
	case "inset":
		out += ".\n\tLabelPosition(ui.LabelInset)"
	case "floating":
		out += ".\n\tLabelPosition(ui.LabelFloating)"
	}
	out += when(s.help, ".\n\tHelp(\""+help+"\")")
	out += when(s.required, ".\n\tRequired()")
	out += when(s.disabled, ".\n\tDisabled(reactive.NewSignal(true))")
	return out
}

// narrow keeps a control at the width it has in a form.
func narrow(children ...ui.Component) ui.Component {
	return ui.VBox(children...).Gap(12).MaxWidth(ui.Px(360))
}

// eachState shows what a control of a form can be. make builds a new one
// each time, with the label given.
func eachState(build func(label string, state formState) ui.Component) ui.Component {
	return ui.Grid(
		build("Plain", formState{}),
		build("With help", formState{help: true}),
		build("Required", formState{required: true}),
		build("Disabled", formState{disabled: true}),
		build("Label beside", formState{position: "beside"}),
		build("Label inset", formState{position: "inset"}),
		build("Label floating", formState{position: "floating"}),
	).Columns(1).MD(ui.Columns(2)).Gap(16)
}

// checked is a required field that is validated by a button.
func checked(build func(f *ui.Field[string]) ui.Component) ui.Component {
	form := ui.NewForm()
	field := ui.NewField(form, "checked", "", ui.Required[string]("Fill this in"))
	return narrow(build(field), ui.HBox(
		button("Check").OnClick(func() { form.Validate() }),
		button("Start over").Variant(ui.Ghost).OnClick(func() { form.Reset() }),
	).Gap(8))
}

// statesSource is the code of the examples of dateStates, for one control.
func statesSource(ctor string) string {
	return "\n" + ctor + `.Label("With help").Help("What this field is for.")
` + ctor + `.Label("Required").Required()
` + ctor + `.Label("Disabled").Disabled(reactive.NewSignal(true))
` + ctor + `.Label("Label beside").LabelPosition(ui.LabelBeside)
` + ctor + `.Label("Label inset").LabelPosition(ui.LabelInset)
` + ctor + `.Label("Label floating").LabelPosition(ui.LabelFloating)`
}
