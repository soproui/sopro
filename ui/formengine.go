package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// ---- Validation that takes time ----

// asyncCheck is what a form knows about one CheckAsync.
type asyncCheck struct {
	owner   formField
	pending func() bool // a check is waiting to start or running
	flush   func()      // start now a check that is waiting
	stop    func()
}

// sendWhenSettled is the end of Submit for a form with checks that take
// time: they are given the chance to finish, the ones waiting for the user
// to stop typing start at once, and the answer of any of them may be that
// the form cannot be sent.
func (f *Form) sendWhenSettled(send func(done func(error))) {
	for _, a := range f.async {
		a.flush()
	}
	f.onSettle = func() {
		if invalid := f.invalidFields(); len(invalid) > 0 {
			f.submitting.Set(false)
			focusFirst(invalid)
			return
		}
		f.send(send)
	}
	f.asyncDone()
}

func (f *Form) asyncDone() {
	if f.onSettle == nil {
		return
	}
	for _, a := range f.async {
		if a.pending() {
			return
		}
	}
	done := f.onSettle
	f.onSettle = nil
	done()
}

// CheckAsync adds a validation that needs time, such as asking the server
// whether a name is taken. check receives the value and calls done with a
// message, or "" when the value is acceptable; it returns a function that
// abandons the question, called when the value changes before the answer.
//
//	name.CheckAsync(300, func(v string, done func(string)) (cancel func()) {
//	    return api.Get("/names/"+v, func(taken bool, err error) {
//	        if taken { done("This name is taken") } else { done("") }
//	    })
//	})
//
// The check runs delayMs after the last change, and only for a value that
// passes the other validators and differs from the initial one. Checking
// is true while a question is out. Form.Submit waits for the answer.
func (f *Field[T]) CheckAsync(delayMs int, check func(value T, done func(message string)) (cancel func())) *Field[T] {
	f.Checking()
	var (
		cancelTimer, cancelRun func()
		waiting, running       bool
		run                    int // tells the answer of a check that was abandoned
	)
	stop := func() {
		if cancelTimer != nil {
			cancelTimer()
		}
		if cancelRun != nil {
			cancelRun()
		}
		cancelTimer, cancelRun = nil, nil
		waiting, running = false, false
		run++
	}
	start := func() {
		cancelTimer, waiting, running = nil, false, true
		run++
		mine := run
		f.checking.Set(true)
		cancel := check(f.value.Get(), func(msg string) {
			if mine != run {
				return
			}
			running, cancelRun = false, nil
			run++
			if f.isDisabled() {
				msg = "" // disabled since it was asked: it is not checked
			}
			reactive.Batch(func() {
				f.asyncMsg = msg
				f.checking.Set(false)
				f.refresh()
			})
			f.form.asyncDone()
		})
		if mine == run { // not answered at once
			cancelRun = cancel
		}
	}
	f.onChange = func() {
		stop()
		f.asyncMsg = ""
		f.checking.Set(false)
		if f.syncMessage() != "" || f.equal(f.value.Get(), f.initial) || f.isDisabled() {
			f.form.asyncDone()
			return
		}
		waiting = true
		cancelTimer = dom.SetTimeout(delayMs, start)
	}
	f.check = &asyncCheck{
		owner:   f,
		pending: func() bool { return waiting || running },
		flush: func() {
			if waiting {
				cancelTimer()
				start()
			}
		},
		stop: stop,
	}
	f.form.async = append(f.form.async, *f.check)
	f.form.settle = f.form.sendWhenSettled
	return f
}

// Checking is true while a CheckAsync of the field waits for its answer.
// Bind it to the control: ui.Input(name).Loading(name.Checking()).
func (f *Field[T]) Checking() reactive.Value[bool] {
	if f.checking == nil {
		f.checking = reactive.NewSignal(false)
	}
	return f.checking
}

// ---- Rules between fields ----

// Rule adds a validation that depends on other values: check returns a
// message or "", and runs again when one of deps changes, so the message
// of this field follows them.
//
//	confirm.Rule(func() string {
//	    if confirm.Get() != password.Get() {
//	        return "The passwords are different"
//	    }
//	    return ""
//	}, password)
func (f *Field[T]) Rule(check func() string, deps ...reactive.Source) *Field[T] {
	f.validators = append(f.validators, func(T) string { return check() })
	for _, d := range deps {
		f.ruleDeps = append(f.ruleDeps, d)
		f.ruleStops = append(f.ruleStops, d.Subscribe(f.refresh))
	}
	return f
}

// ---- Lists of fields ----

// ListRow is one row of a FieldList.
type ListRow[R any] struct {
	// ID identifies the row while it exists, whatever its position: the key
	// for core.For.
	ID int
	// Fields is what the function given to NewFieldList returned.
	Fields R

	prefix string
	fields []formField
}

// FieldList is a part of a form that repeats: the items of an order, the
// phone numbers of a contact. Each row has its own fields, created by one
// function; rows are added, removed and moved, and the fields of a row are
// named after its position, as "items.2.price".
type FieldList[R any] struct {
	form    *Form
	name    string
	build   func() R
	rows    *reactive.Signal[[]*ListRow[R]]
	initial []*ListRow[R]
	nextID  int
	min     int
	minMsg  string
	err     *reactive.Signal[string]
}

// NewFieldList adds a list of rows to form. build creates the fields of
// one row, with NewField on the same form and the names they have inside
// the row:
//
//	type item struct {
//	    Product *ui.Field[string]
//	    Qty     *ui.Field[int]
//	}
//	items := ui.NewFieldList(form, "items", func() item {
//	    return item{
//	        Product: ui.NewField(form, "product", "", ui.Required[string]("Choose a product")),
//	        Qty:     ui.NewField(form, "qty", 1),
//	    }
//	})
//
// The list starts empty. Changing the rows makes the form dirty, Reset
// brings back the rows of the last Init or successful submission, and an
// error of the server for "items" is shown by Error.
func NewFieldList[R any](form *Form, name string, build func() R) *FieldList[R] {
	l := &FieldList[R]{
		form: form, name: name, build: build,
		rows: reactive.NewSignalFunc[[]*ListRow[R]](nil, func(a, b []*ListRow[R]) bool { return false }),
		err:  reactive.NewSignal(""),
	}
	form.fields = append(form.fields, l)
	return l
}

// Rows is the rows in order. Render it with core.For, keyed by ListRow.ID.
func (l *FieldList[R]) Rows() reactive.Value[[]*ListRow[R]] { return l.rows }

// Len returns the number of rows.
func (l *FieldList[R]) Len() int { return len(l.rows.Get()) }

// Error is the message of the list itself: the one of Min, or what the
// server said about the list as a whole.
func (l *FieldList[R]) Error() reactive.Value[string] { return l.err }

// Min requires at least n rows; message is shown by Error when the form is
// validated with fewer.
func (l *FieldList[R]) Min(n int, message string) *FieldList[R] {
	l.min, l.minMsg = n, message
	return l
}

func (l *FieldList[R]) newRow() *ListRow[R] {
	row := &ListRow[R]{ID: l.nextID}
	l.nextID++
	start := len(l.form.fields)
	l.form.rowPrefix = &row.prefix
	row.Fields = l.build()
	l.form.rowPrefix = nil
	row.fields = append([]formField(nil), l.form.fields[start:]...)
	return row
}

// set makes rows the rows of the list and renames their fields.
func (l *FieldList[R]) set(rows []*ListRow[R]) {
	for i, row := range rows {
		row.prefix = l.name + "." + strconv.Itoa(i) + "."
	}
	reactive.Batch(func() {
		l.rows.Set(rows)
		l.err.Set("")
		l.form.recalc()
	})
}

// Add appends a row and returns it.
func (l *FieldList[R]) Add() *ListRow[R] {
	row := l.newRow()
	l.set(append(append([]*ListRow[R](nil), l.rows.Get()...), row))
	return row
}

// Remove takes row out of the list and its fields out of the form.
func (l *FieldList[R]) Remove(row *ListRow[R]) {
	var rest []*ListRow[R]
	for _, r := range l.rows.Get() {
		if r != row {
			rest = append(rest, r)
		}
	}
	l.detach(row)
	l.set(rest)
}

// Move puts row at position to, counting from zero.
func (l *FieldList[R]) Move(row *ListRow[R], to int) {
	var rest []*ListRow[R]
	for _, r := range l.rows.Get() {
		if r != row {
			rest = append(rest, r)
		}
	}
	to = min(max(to, 0), len(rest))
	rows := append(append(append([]*ListRow[R](nil), rest[:to]...), row), rest[to:]...)
	l.set(rows)
}

// Init replaces the rows by n new ones and makes them the initial state,
// as Field.Init does for a value: use it when the record being edited
// arrives. fill receives each row to Init its fields.
func (l *FieldList[R]) Init(n int, fill func(i int, fields R)) {
	for _, row := range l.rows.Get() {
		l.detach(row)
	}
	rows := make([]*ListRow[R], n)
	for i := range rows {
		rows[i] = l.newRow()
		if fill != nil {
			fill(i, rows[i].Fields)
		}
	}
	l.initial = rows
	l.set(rows)
}

func (l *FieldList[R]) detach(row *ListRow[R]) {
	for _, fld := range row.fields {
		l.form.remove(fld)
	}
}

// The list is a member of the form, as a field is.

func (l *FieldList[R]) fieldName() string { return l.name }
func (l *FieldList[R]) hasError() bool    { return l.err.Get() != "" }
func (l *FieldList[R]) focus() bool       { return false }
func (l *FieldList[R]) bind()             {}
func (l *FieldList[R]) unbind()           {}

func (l *FieldList[R]) validate() bool {
	if l.min > 0 && l.Len() < l.min {
		l.err.Set(l.minMsg)
		return false
	}
	l.err.Set("")
	return true
}

func (l *FieldList[R]) isDirty() bool {
	rows := l.rows.Get()
	if len(rows) != len(l.initial) {
		return true
	}
	for i := range rows {
		if rows[i] != l.initial[i] {
			return true
		}
	}
	return false
}

func (l *FieldList[R]) setServerError(msg string) { l.err.Set(msg) }

func (l *FieldList[R]) snapshot() func() {
	sent := l.rows.Get()
	return func() { l.initial = sent }
}

func (l *FieldList[R]) reset() {
	for _, row := range l.rows.Get() {
		l.detach(row)
	}
	for _, row := range l.initial {
		l.form.fields = append(l.form.fields, row.fields...)
		for _, fld := range row.fields {
			fld.bind() // its rules and checks left with it
			fld.reset()
		}
	}
	l.set(append([]*ListRow[R](nil), l.initial...))
}

// ---- Leaving with unsaved changes ----

// LeaveGuard makes the browser ask before the tab is closed or reloaded
// while dirty is true and the component is mounted. It shows nothing:
//
//	form.View(save, ui.LeaveGuard(form.Dirty()), fields...)
//
// The question is the browser's own and cannot be worded. Navigation
// inside the application does not pass through it: use Router.Block.
func LeaveGuard(dirty reactive.Value[bool]) Component {
	return core.Func(func(ctx *core.Context) Component {
		ctx.OnCleanup(dom.OnBeforeUnload(dirty.Get))
		return html.Text("")
	})
}
