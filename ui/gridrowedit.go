package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// RowField says how a column is edited in a grid with EditRows.
type RowField[T any] struct {
	// Value is the text the field starts with, for a row.
	Value func(row T) string
	// Type is the type of the field, such as "number" or "date". The
	// default is "text".
	Type string
	// Options makes the field a select with these options.
	Options []Option
	// Check returns why a value is not accepted, or "". The reason is shown
	// under the field, and the row is not saved while there is one.
	Check func(value string) string
}

// RowEditor is the editing of the rows of a grid; see EditRows.
type RowEditor[T comparable, K comparable] struct {
	g      *GridEl[T, K]
	fields map[string]RowField[T]
	save   func(row T, values map[string]string, done func(problem string))

	// What is being edited, and what counts each time that changes.
	active, adding bool
	row            T
	turn           *reactive.Signal[int]
	draft, faults  map[string]*reactive.Signal[string]
	problem        *reactive.Signal[string]
	saving         *reactive.Signal[bool]
	inputs         map[string]*html.Ref
	// The field that takes the focus when it is mounted, and the row whose
	// button takes it back when the editing ends.
	focus   string
	back    K
	hasBack bool
}

// EditRows lets the user edit a whole row of the grid in place, and returns
// the editor. The grid gains a column at its end with a button in each row:
// it puts a field in every column that has one in fields, by the ID of the
// column, and gives place to the buttons that save and cancel. Enter in a
// field saves as well, and Escape cancels. One row is edited at a time.
//
// Saving first asks the Check of each field, and shows what is wrong under
// it. Then save is called with the row as it was and the values typed, by
// the ID of their columns. It stores them, here or on a server, and calls
// done: with "" when they are stored, which ends the editing, or with what
// went wrong, which is shown under the row while it stays open. Storing
// usually changes the rows the grid shows.
//
//	editor := ui.EditRows(grid, map[string]ui.RowField[Order]{
//		"customer": {Value: func(o Order) string { return o.Customer }, Check: required},
//		"amount":   {Value: func(o Order) string { return strconv.Itoa(o.Amount) }, Type: "number"},
//	}, func(o Order, values map[string]string, done func(problem string)) {
//		store(o.ID, values)
//		done("")
//	})
//	grid.Toolbar(ui.Button("New order").OnClick(func() { editor.Add(Order{}) }))
func EditRows[T comparable, K comparable](g *GridEl[T, K], fields map[string]RowField[T], save func(row T, values map[string]string, done func(problem string))) *RowEditor[T, K] {
	e := &RowEditor[T, K]{
		g: g, fields: fields, save: save,
		turn: reactive.NewSignal(0), problem: reactive.NewSignal(""), saving: reactive.NewSignal(false),
	}
	g.editCell = func(id string, row T, lead bool, shown func(T) Component) Component {
		f, ok := fields[id]
		if !ok {
			return shown(row)
		}
		return e.when(row, lead, func() Component { return shown(row) }, func() Component { return e.field(id, f) })
	}
	g.editTools = func(row T, lead bool) Component {
		return e.when(row, lead, func() Component {
			var self html.Ref
			button := IconButton(icons.Pencil()).Label(locale.EditRow).Variant(Ghost).Size(Small).
				Class("sopro-rowedit-start").OnClick(func() { e.Edit(row) })
			button.Element().Ref(&self)
			if e.hasBack && e.back == g.key(row) {
				e.hasBack = false
				return core.Func(func(ctx *core.Context) core.Component {
					ctx.OnMount(func() {
						if n, ok := self.Node(); ok {
							n.Focus()
						}
					})
					return button
				})
			}
			return button
		}, func() Component {
			return html.Span(
				IconButton(icons.Check()).Label(locale.SaveRow).Variant(Primary).Size(Small).Disabled(e.saving).OnClick(e.Save),
				IconButton(icons.Close()).Label(locale.Cancel).Size(Small).Disabled(e.saving).OnClick(e.Cancel),
			).Class("sopro-rowedit-tools")
		})
	}
	g.rowNote = func(row T, lead bool, span int, role func(*html.Element, string) *html.Element) Component {
		return core.Func(func(ctx *core.Context) core.Component {
			wrong := reactive.NewComputed(ctx.Scope(), func() bool { return e.is(row, lead) && e.problem.Get() != "" }, e.turn, e.problem)
			return core.If(wrong, core.Func(func(*core.Context) core.Component {
				return role(html.Tr(
					role(html.Td(html.Div(html.TextOf(e.problem)).Class("sopro-rowedit-problem").Attr("role", "alert")), "cell").
						Attr("colspan", strconv.Itoa(span)),
				), "row").Class("sopro-datagrid-note")
			}), nil)
		})
	}
	g.lead = func(ctx *core.Context, cols any, role func(*html.Element, string) *html.Element) Component {
		// The turn while a new row is open, and 0 otherwise.
		// The row being edited follows the rows: it takes what arrives
		// for it, and the editing ends when it is no longer among them.
		reactive.NewEffect(ctx.Scope(), func() {
			if !e.active || e.adding || e.saving.Get() {
				return
			}
			key := g.key(e.row)
			for _, row := range g.rows.Get() {
				if g.key(row) == key {
					e.row = row
					return
				}
			}
			e.end()
		}, g.rows)
		adding := reactive.NewComputed(ctx.Scope(), func() int {
			if e.active && e.adding {
				return e.turn.Get()
			}
			return 0
		}, e.turn)
		return core.Switch[int](adding, func(turn int) Component {
			if turn == 0 {
				return nil
			}
			return g.row(e.row, atLead, cols.([]gridCol[T]), role)
		})
	}
	return e
}

// is reports whether a row is the one being edited. lead is whether it is
// the row shown before the others, which is the one being added.
func (e *RowEditor[T, K]) is(row T, lead bool) bool {
	if !e.active || e.adding != lead {
		return false
	}
	return lead || e.g.key(row) == e.g.key(e.row)
}

// when shows one thing for a row at rest and another while it is edited.
func (e *RowEditor[T, K]) when(row T, lead bool, rest, editing func() Component) Component {
	return core.Func(func(ctx *core.Context) core.Component {
		on := reactive.NewComputed(ctx.Scope(), func() bool { return e.is(row, lead) }, e.turn)
		return core.Switch[bool](on, func(on bool) Component {
			if on {
				return editing()
			}
			return rest()
		})
	})
}

func (e *RowEditor[T, K]) begin(row T, adding bool) {
	if e.saving.Get() {
		return
	}
	e.row, e.adding, e.active = row, adding, true
	e.draft, e.faults, e.inputs = map[string]*reactive.Signal[string]{}, map[string]*reactive.Signal[string]{}, map[string]*html.Ref{}
	e.focus = ""
	// Every column that has a field, shown or not: one hidden now may be
	// shown while the row is edited, and is checked and saved all the same.
	for _, c := range e.g.cols {
		id := c.id()
		if f, ok := e.fields[id]; ok {
			e.draft[id], e.faults[id], e.inputs[id] = reactive.NewSignal(f.Value(row)), reactive.NewSignal(""), &html.Ref{}
		}
	}
	for _, c := range e.g.layout() {
		if e.draft[c.id()] != nil {
			e.focus = c.id()
			break
		}
	}
	e.problem.Set("")
	e.turn.Set(e.turn.Get() + 1)
}

func (e *RowEditor[T, K]) end() {
	if !e.adding {
		e.back, e.hasBack = e.g.key(e.row), true
	}
	e.active, e.adding = false, false
	e.turn.Set(e.turn.Get() + 1)
	e.hasBack = false
}

// Edit starts editing a row, as its button does. A row that was being
// edited is given up.
func (e *RowEditor[T, K]) Edit(row T) { e.begin(row, false) }

// Add opens a new row at the top of the grid, with the values of blank, to
// be filled in and saved. save receives blank as the row: an application
// tells a new row by it, usually by its empty key.
func (e *RowEditor[T, K]) Add(blank T) { e.begin(blank, true) }

// Editing reports whether a row is being edited or added.
func (e *RowEditor[T, K]) Editing() bool { return e.active }

// Cancel gives up what is being edited.
func (e *RowEditor[T, K]) Cancel() {
	if e.active && !e.saving.Get() {
		e.end()
	}
}

// Save checks and saves the row being edited, as its button does.
func (e *RowEditor[T, K]) Save() {
	if !e.active || e.saving.Get() {
		return
	}
	values := map[string]string{}
	wrong, hidden := "", ""
	for _, c := range e.g.cols {
		id := c.id()
		f, ok := e.fields[id]
		if !ok || e.draft[id] == nil {
			continue
		}
		values[id] = e.draft[id].Get()
		msg := ""
		if f.Check != nil {
			msg = f.Check(values[id])
		}
		e.faults[id].Set(msg)
		if msg == "" {
			continue
		}
		if _, shown := e.inputs[id].Node(); !shown && hidden == "" {
			hidden = c.Title + ": " + msg // nowhere else to say it
		}
		if wrong == "" {
			wrong = id
		}
	}
	if wrong != "" {
		e.problem.Set(hidden)
		if n, ok := e.inputs[wrong].Node(); ok {
			n.Focus()
		}
		return
	}
	e.problem.Set("")
	e.saving.Set(true)
	turn := e.turn.Get()
	e.save(e.row, values, func(problem string) {
		if e.turn.Get() != turn || !e.saving.Get() {
			return // answered twice, or for a row that is no longer edited
		}
		e.saving.Set(false)
		if problem != "" {
			e.problem.Set(problem)
			return
		}
		e.end()
	})
}

// field is the field of one column of the row being edited.
func (e *RowEditor[T, K]) field(id string, f RowField[T]) Component {
	draft, fault, ref := e.draft[id], e.faults[id], e.inputs[id]
	if draft == nil {
		return nil
	}
	title := id
	for _, c := range e.g.cols {
		if c.id() == id {
			title = c.Title
		}
	}
	return core.Func(func(ctx *core.Context) core.Component {
		var input *html.Element
		if len(f.Options) > 0 {
			input = html.El("select")
			for _, o := range f.Options {
				opt := html.El("option", html.Text(o.Label)).Attr("value", o.Value)
				if o.Value == draft.Get() {
					opt.Attr("selected", "")
				}
				input.Add(opt)
			}
			input.On("change", func(ev dom.Event) { draft.Set(ev.Value()) })
		} else {
			kind := f.Type
			if kind == "" {
				kind = "text"
			}
			input = html.Input(kind).Attr("autocomplete", "off").On("input", func(ev dom.Event) { draft.Set(ev.Value()) })
		}
		errorID := NewID("sopro-rowedit")
		input.Class("sopro-input", "sopro-rowedit-input").Prop("value", draft.Get()).Ref(ref).
			Attr("aria-label", title).Attr("aria-describedby", errorID).
			BindAttrWhen("aria-invalid", "true", reactive.NewComputed(ctx.Scope(), func() bool { return fault.Get() != "" }, fault)).
			On("keydown", func(ev dom.Event) {
				switch ev.Key() {
				case "Enter":
					ev.PreventDefault()
					e.Save()
				case "Escape":
					ev.PreventDefault()
					ev.StopPropagation() // a dialog around the grid stays open
					e.Cancel()
				}
			})
		if e.focus == id {
			e.focus = ""
			ctx.OnMount(func() {
				if n, ok := ref.Node(); ok {
					n.Focus()
				}
			})
		}
		return html.Span(
			input,
			html.Span(html.TextOf(fault)).Class("sopro-rowedit-error").ID(errorID).Attr("role", "alert"),
		).Class("sopro-rowedit")
	})
}
