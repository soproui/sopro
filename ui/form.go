package ui

import (
	"strings"
	"unicode/utf8"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// Form is the state of a form: its fields, whether it is being submitted
// and the error of the last submission. It is created once, outside any
// Mount, and shown with View.
type Form struct {
	fields     []formField
	submitting *reactive.Signal[bool]
	dirty      *reactive.Signal[bool]
	err        *reactive.Signal[string]

	// rowPrefix is set while a FieldList builds a row: the fields created
	// then take their names from it.
	rowPrefix *string
	// transient is set by FormDialog: what was sent does not become the
	// initial value of the fields.
	transient bool
	// What asynchronous checks need. settle is set by the first CheckAsync,
	// so that a form without one does not ship the waiting.
	async    []asyncCheck
	settle   func(send func(done func(error)))
	onSettle func()
}

type formField interface {
	fieldName() string
	validate() bool
	hasError() bool
	isDirty() bool
	setServerError(msg string)
	snapshot() (commit func())
	reset()
	focus() bool
	// bind and unbind tie the member to what it follows outside the
	// form, and let go of it: a member taken out of the form must not be
	// held by the values of its rules.
	bind()
	unbind()
}

// NewForm returns an empty form. Add fields with NewField.
func NewForm() *Form {
	return &Form{
		submitting: reactive.NewSignal(false),
		dirty:      reactive.NewSignal(false),
		err:        reactive.NewSignal(""),
	}
}

// Submitting is true from a valid submission until its done is called.
func (f *Form) Submitting() reactive.Value[bool] { return f.submitting }

// Dirty is true while any field differs from its initial value.
func (f *Form) Dirty() reactive.Value[bool] { return f.dirty }

// Error is the message of the last failed submission that does not belong
// to a field. View shows it above the fields.
func (f *Form) Error() reactive.Value[string] { return f.err }

// Validate runs every validator, shows the messages and moves focus to the
// first invalid field. It reports whether the form is valid.
//
// Each validator runs once. Fields whose control is disabled are skipped:
// the user cannot fix them.
func (f *Form) Validate() bool {
	var invalid []formField
	reactive.Batch(func() {
		for _, fld := range f.fields {
			if !fld.validate() {
				invalid = append(invalid, fld)
			}
		}
	})
	focusFirst(invalid)
	return len(invalid) == 0
}

// focusFirst moves focus to the first of fields that has a mounted control.
func focusFirst(fields []formField) {
	for _, fld := range fields {
		if fld.focus() {
			return
		}
	}
}

// invalidFields returns the fields showing a message, without running the
// validators again.
func (f *Form) invalidFields() []formField {
	var out []formField
	for _, fld := range f.fields {
		if fld.hasError() {
			out = append(out, fld)
		}
	}
	return out
}

// remove takes a field out of the form.
func (f *Form) remove(fld formField) {
	for i, other := range f.fields {
		if other == fld {
			f.fields = append(f.fields[:i:i], f.fields[i+1:]...)
			break
		}
	}
	for i, a := range f.async {
		if a.owner == fld {
			a.stop()
			f.async = append(f.async[:i:i], f.async[i+1:]...)
			break
		}
	}
	fld.unbind()
	f.recalc()
}

// Reset puts every field back to its initial value and clears the errors.
func (f *Form) Reset() {
	reactive.Batch(func() {
		// A copy: a FieldList puts its initial rows back while resetting.
		for _, fld := range append([]formField(nil), f.fields...) {
			fld.reset()
		}
		f.err.Set("")
		f.dirty.Set(false)
	})
}

// Submit validates the form and, when it is valid, calls send. send starts
// the request and calls done with its outcome, now or later:
//
//	form.Submit(func(done func(error)) {
//		api.Do("POST", "/customers", payload(), done)
//	})
//
// While the request is in flight Submitting is true and further submissions
// are ignored. Fields with CheckAsync are waited for first, and send is not
// called when one of them refuses its value. A nil outcome makes the values that were sent the new initial
// ones; a field edited while the request was in flight stays dirty.
// An error is shown: when it has a method FieldErrors() map[string]string,
// as client.StatusError does, each message goes to the field with that
// name; the rest goes to Error.
func (f *Form) Submit(send func(done func(error))) {
	if f.submitting.Get() {
		return
	}
	f.err.Set("")
	if !f.Validate() {
		return
	}
	f.submitting.Set(true)
	if f.settle != nil {
		f.settle(send)
		return
	}
	f.send(send)
}

func (f *Form) send(send func(done func(error))) {
	// What is being sent, so that an edit made during the request is not
	// mistaken for saved.
	commits := make([]func(), len(f.fields))
	for i, fld := range f.fields {
		commits[i] = fld.snapshot()
	}
	settled := false
	send(func(err error) {
		if settled {
			return
		}
		settled = true
		reactive.Batch(func() {
			f.submitting.Set(false)
			if err != nil {
				f.SetError(err)
				return
			}
			for _, commit := range commits {
				if !f.transient {
					commit()
				}
			}
			f.recalc()
		})
		if err != nil {
			focusFirst(f.invalidFields())
		}
	})
}

// ClearError takes away the message of the last failed submission, for
// instance when the user goes back to a step. The values and the messages
// of the fields stay; Reset clears everything.
func (f *Form) ClearError() { f.err.Set("") }

// SetError shows err as Submit does for a failed submission.
func (f *Form) SetError(err error) {
	var fields map[string]string
	if fe, ok := err.(interface{ FieldErrors() map[string]string }); ok {
		fields = fe.FieldErrors()
	}
	if len(fields) == 0 {
		f.err.Set(err.Error())
		return
	}
	var rest []string
	matched := map[string]bool{}
	for _, fld := range f.fields {
		if msg, ok := fields[fld.fieldName()]; ok {
			fld.setServerError(msg)
			matched[fld.fieldName()] = true
		}
	}
	for name, msg := range fields {
		if !matched[name] {
			rest = append(rest, msg)
		}
	}
	if len(rest) > 0 {
		// Map order is random; a stable message is easier to read and test.
		for i := 1; i < len(rest); i++ {
			for j := i; j > 0 && rest[j] < rest[j-1]; j-- {
				rest[j], rest[j-1] = rest[j-1], rest[j]
			}
		}
		f.err.Set(strings.Join(rest, "; "))
	}
}

// View returns the <form> element. Submitting it, by the submit button or
// by Enter in a field, runs Submit(onSubmit). The form error, when there is
// one, is shown above children.
func (f *Form) View(onSubmit func(done func(error)), children ...Component) *html.Element {
	banner := html.Div(html.TextOf(f.err)).Class("sopro-alert", "sopro-alert--danger", "sopro-form-error").
		Attr("role", "alert").
		Use(func(ctx *core.Context, n dom.Node) {
			reactive.NewEffect(ctx.Scope(), func() {
				if f.err.Get() == "" {
					n.SetAttr("hidden", "")
				} else {
					n.RemoveAttr("hidden")
				}
			}, f.err)
		})
	return html.Form(banner).Add(children...).Class("sopro-form").
		Attr("novalidate", ""). // validation and its messages are ours, not the browser's
		On("submit", func(e dom.Event) {
			e.PreventDefault()
			f.Submit(onSubmit)
		})
}

// SubmitButton returns the primary button that submits form. It is disabled
// while the form is being submitted.
func SubmitButton(form *Form, label string) *ButtonEl {
	b := Button(label).Variant(Primary).Attr("type", "submit").Disabled(form.submitting)
	steady(b, true)
	return b
}

func (f *Form) recalc() {
	dirty := false
	for _, fld := range f.fields {
		if fld.isDirty() {
			dirty = true
			break
		}
	}
	f.dirty.Set(dirty)
}

// Field is one typed value of a form, with its validation state. It is a
// reactive.Value, so it can be a dependency of effects and computed values.
type Field[T any] struct {
	form       *Form
	name       string
	value      *reactive.Signal[T]
	equal      func(a, b T) bool
	initial    T
	validators []func(T) string
	touched    bool
	server     string
	prefix     *string // of the row of a FieldList, when the field is in one
	asyncMsg   string  // the answer of CheckAsync for the current value
	onChange   func()  // set by CheckAsync
	check      *asyncCheck
	ruleDeps   []reactive.Source
	ruleStops  []func()
	checking   *reactive.Signal[bool]
	shown      *reactive.Signal[string] // the message on screen
	node       dom.Node                 // the mounted control, for focus
	disabled   reactive.Value[bool]     // of the mounted control, if any
}

// NewField adds a field to form. name identifies it in server-side
// validation errors. Each validator returns a message, or "" when the value
// is acceptable; the first message is the one shown.
func NewField[T comparable](form *Form, name string, initial T, validators ...func(T) string) *Field[T] {
	return NewFieldFunc(form, name, initial, func(a, b T) bool { return a == b }, validators...)
}

// NewFieldFunc is NewField for values that cannot be compared with ==, such
// as slices: equal tells whether two values are the same, which is what
// decides if the field is dirty.
func NewFieldFunc[T any](form *Form, name string, initial T, equal func(a, b T) bool, validators ...func(T) string) *Field[T] {
	f := &Field[T]{
		form:       form,
		name:       name,
		value:      reactive.NewSignalFunc(initial, equal),
		equal:      equal,
		initial:    initial,
		validators: validators,
		shown:      reactive.NewSignal(""),
		prefix:     form.rowPrefix,
	}
	form.fields = append(form.fields, f)
	return f
}

// NewListField adds a field whose value is a list, as MultiSelect needs.
// Two lists are the same when they have the same items in the same order.
func NewListField[T comparable](form *Form, name string, initial []T, validators ...func([]T) string) *Field[[]T] {
	return NewFieldFunc(form, name, initial, func(a, b []T) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}, validators...)
}

// NotEmpty rejects an empty list.
func NotEmpty[T any](message string) func([]T) string {
	return func(v []T) string {
		if len(v) == 0 {
			return message
		}
		return ""
	}
}

// Get returns the current value.
func (f *Field[T]) Get() T { return f.value.Get() }

// Subscribe implements reactive.Source.
func (f *Field[T]) Subscribe(notify func()) (cancel func()) { return f.value.Subscribe(notify) }

// Set changes the value, as the user would by editing the control.
func (f *Field[T]) Set(v T) {
	reactive.Batch(func() {
		f.value.Set(v)
		f.server = ""
		if f.onChange != nil {
			f.onChange()
		}
		f.refresh()
		f.form.recalc()
	})
}

// Init sets the value and makes it the initial one, for example when the
// record being edited arrives from the server. The field becomes pristine.
func (f *Field[T]) Init(v T) {
	f.initial = v
	f.touched = false
	f.Set(v)
}

// Error is the validation message currently shown for the field, or "".
// A field shows its message after the user leaves it or tries to submit.
func (f *Field[T]) Error() reactive.Value[string] { return f.shown }

// Touch marks the field as visited, which lets its message show.
func (f *Field[T]) Touch() {
	f.touched = true
	f.refresh()
}

func (f *Field[T]) message() string {
	if f.server != "" {
		return f.server
	}
	if msg := f.syncMessage(); msg != "" {
		return msg
	}
	return f.asyncMsg
}

// syncMessage is the message of the validators that answer at once.
func (f *Field[T]) syncMessage() string {
	v := f.value.Get()
	for _, validate := range f.validators {
		if msg := validate(v); msg != "" {
			return msg
		}
	}
	return ""
}

func (f *Field[T]) refresh() {
	if f.touched {
		f.shown.Set(f.message())
	} else {
		f.shown.Set("")
	}
}

// Remove takes the field out of its form: it is no longer validated,
// submitted as dirty or given server errors. Call it when the part of the
// form that owns the field goes away for good, for instance from the
// cleanup of a wizard step that creates its fields on every visit. Hiding a
// control does not need it.
func (f *Field[T]) Remove() { f.form.remove(f) }

func (f *Field[T]) unbind() {
	for _, stop := range f.ruleStops {
		stop()
	}
	f.ruleStops = nil
}

// bind is for a field that comes back to its form, as the rows of a list
// do when the form is reset.
func (f *Field[T]) bind() {
	if f.ruleStops == nil {
		for _, d := range f.ruleDeps {
			f.ruleStops = append(f.ruleStops, d.Subscribe(f.refresh))
		}
	}
	if f.check == nil {
		return
	}
	for _, a := range f.form.async {
		if a.owner == formField(f) {
			return
		}
	}
	f.form.async = append(f.form.async, *f.check)
}

func (f *Field[T]) fieldName() string {
	if f.prefix != nil {
		return *f.prefix + f.name
	}
	return f.name
}

// Name returns the name of the field as the server sees it: the one given
// to NewField, after the position of its row when it is in a FieldList
// ("items.2.price").
func (f *Field[T]) Name() string { return f.fieldName() }

func (f *Field[T]) isDirty() bool  { return !f.equal(f.value.Get(), f.initial) }
func (f *Field[T]) hasError() bool { return f.shown.Get() != "" }

func (f *Field[T]) snapshot() func() {
	sent := f.value.Get()
	return func() { f.initial = sent }
}

func (f *Field[T]) isDisabled() bool { return f.disabled != nil && f.disabled.Get() }

func (f *Field[T]) validate() bool {
	if f.isDisabled() {
		f.shown.Set("")
		return true
	}
	f.Touch()
	return f.shown.Get() == ""
}

func (f *Field[T]) setServerError(msg string) {
	f.server = msg
	f.Touch()
}

func (f *Field[T]) reset() {
	f.touched, f.server = false, ""
	f.value.Set(f.initial)
	if f.onChange != nil {
		f.onChange()
	}
	f.refresh()
}

func (f *Field[T]) focus() bool {
	if f.node.Valid() && !f.isDisabled() {
		f.node.Focus()
		return true
	}
	return false
}

// ---- Validators ----

// Required rejects the zero value of T: an empty string, false, 0.
// Strings made only of spaces are rejected too.
func Required[T comparable](message string) func(T) string {
	return func(v T) string {
		var zero T
		if s, ok := any(v).(string); ok && strings.TrimSpace(s) == "" || v == zero {
			return message
		}
		return ""
	}
}

// MinLen rejects non-empty strings shorter than n characters. Combine it
// with Required to reject the empty string as well.
func MinLen(n int, message string) func(string) string {
	return func(v string) string {
		if v != "" && utf8.RuneCountInString(v) < n {
			return message
		}
		return ""
	}
}

// MaxLen rejects strings longer than n characters.
func MaxLen(n int, message string) func(string) string {
	return func(v string) string {
		if utf8.RuneCountInString(v) > n {
			return message
		}
		return ""
	}
}

// Email rejects non-empty strings that do not look like an e-mail address.
// It is a plausibility check; only the server can tell if an address works.
func Email(message string) func(string) string {
	return func(v string) string {
		if v == "" {
			return ""
		}
		at := strings.LastIndexByte(v, '@')
		domain := v[at+1:]
		dot := strings.LastIndexByte(domain, '.')
		if at < 1 || dot < 1 || dot == len(domain)-1 || strings.ContainsAny(v, " \t\r\n") ||
			strings.Count(v, "@") != 1 {
			return message
		}
		return ""
	}
}

// Check adapts any predicate into a validator.
func Check[T any](ok func(T) bool, message string) func(T) string {
	return func(v T) string {
		if ok(v) {
			return ""
		}
		return message
	}
}
