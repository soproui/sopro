package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/ui"
)

// asker stands for a server that answers when the test says so.
type asker struct {
	asked    []string
	canceled int
	answer   func(string)
}

func (a *asker) check(v string, done func(string)) func() {
	a.asked = append(a.asked, v)
	a.answer = done
	return func() { a.canceled++ }
}

func TestCheckAsyncDebouncesAndCancels(t *testing.T) {
	dom.Reset()
	form := ui.NewForm()
	var srv asker
	name := ui.NewField(form, "name", "", ui.MinLen(3, "Too short")).CheckAsync(300, srv.check)
	name.Set("an")
	dom.Advance(400)
	if len(srv.asked) != 0 {
		t.Fatal("a value the other validators refuse is not asked about")
	}
	name.Set("ana")
	dom.Advance(100)
	name.Set("anab")
	dom.Advance(299)
	if len(srv.asked) != 0 || name.Checking().Get() {
		t.Fatal("the question waits for the user to stop typing")
	}
	dom.Advance(1)
	if strings.Join(srv.asked, ",") != "anab" || !name.Checking().Get() {
		t.Fatalf("asked %v, checking %v", srv.asked, name.Checking().Get())
	}
	// A new value abandons the question; its late answer is ignored.
	late := srv.answer
	name.Set("anabe")
	if srv.canceled != 1 || name.Checking().Get() {
		t.Fatalf("canceled %d", srv.canceled)
	}
	late("This name is taken")
	name.Touch()
	if name.Error().Get() != "" {
		t.Fatal("the answer to an abandoned question must not be shown")
	}
	dom.Advance(300)
	srv.answer("This name is taken")
	if name.Error().Get() != "This name is taken" || name.Checking().Get() {
		t.Fatalf("error %q", name.Error().Get())
	}
	// Back to the initial value: nothing to ask, nothing to show.
	name.Set("")
	dom.Advance(300)
	if len(srv.asked) != 2 || name.Error().Get() != "" {
		t.Fatalf("asked %v, error %q", srv.asked, name.Error().Get())
	}
}

func TestSubmitWaitsForAsyncChecks(t *testing.T) {
	dom.Reset()
	form := ui.NewForm()
	var srv asker
	name := ui.NewField(form, "name", "").CheckAsync(300, srv.check)
	sent := 0
	send := func(done func(error)) { sent++; done(nil) }

	name.Set("ana")
	form.Submit(send) // before the delay: the question is asked at once
	if len(srv.asked) != 1 || sent != 0 || !form.Submitting().Get() {
		t.Fatalf("asked %v, sent %d, submitting %v", srv.asked, sent, form.Submitting().Get())
	}
	srv.answer("This name is taken")
	if sent != 0 || form.Submitting().Get() || name.Error().Get() != "This name is taken" {
		t.Fatal("a refused value must stop the submission and show why")
	}
	name.Set("bia")
	form.Submit(send)
	srv.answer("")
	if sent != 1 || form.Submitting().Get() || form.Dirty().Get() {
		t.Fatalf("sent %d, submitting %v, dirty %v", sent, form.Submitting().Get(), form.Dirty().Get())
	}
	// Nothing pending: the submission goes straight through.
	other := ui.NewField(form, "other", "")
	other.Set("x")
	form.Submit(send)
	if sent != 2 {
		t.Fatalf("sent %d", sent)
	}
	name.Remove()
	if dom.LiveCallbacks() != 0 {
		t.Fatalf("%d callbacks left", dom.LiveCallbacks())
	}
}

func TestRuleBetweenFields(t *testing.T) {
	form := ui.NewForm()
	password := ui.NewField(form, "password", "")
	confirm := ui.NewField(form, "confirm", "")
	confirm.Rule(func() string {
		if confirm.Get() != password.Get() {
			return "The passwords are different"
		}
		return ""
	}, password)
	password.Set("secret")
	confirm.Set("secre")
	if confirm.Error().Get() != "" {
		t.Fatal("no message before the field is visited")
	}
	confirm.Touch()
	if confirm.Error().Get() != "The passwords are different" {
		t.Fatal("the rule must be checked")
	}
	password.Set("secre") // the other field changes: this one follows
	if confirm.Error().Get() != "" {
		t.Fatalf("error %q after the other field changed", confirm.Error().Get())
	}
	password.Set("x")
	if form.Validate() {
		t.Fatal("the rule is part of the validation of the form")
	}
}

type item struct {
	Product *ui.Field[string]
	Qty     *ui.Field[int]
}

type serverErrors map[string]string

func (serverErrors) Error() string                    { return "invalid" }
func (e serverErrors) FieldErrors() map[string]string { return e }

func TestFieldList(t *testing.T) {
	form := ui.NewForm()
	items := ui.NewFieldList(form, "items", func() item {
		return item{
			Product: ui.NewField(form, "product", "", ui.Required[string]("Choose a product")),
			Qty:     ui.NewField(form, "qty", 1),
		}
	}).Min(1, "Add at least one item")

	if form.Validate() || items.Error().Get() != "Add at least one item" {
		t.Fatal("Min")
	}
	a := items.Add()
	b := items.Add()
	if !form.Dirty().Get() || items.Len() != 2 || items.Error().Get() != "" {
		t.Fatal("adding rows makes the form dirty and clears the message")
	}
	if a.Fields.Product.Name() != "items.0.product" || b.Fields.Qty.Name() != "items.1.qty" {
		t.Fatalf("names %q %q", a.Fields.Product.Name(), b.Fields.Qty.Name())
	}
	if form.Validate() {
		t.Fatal("the fields of the rows are validated")
	}
	a.Fields.Product.Set("pen")
	b.Fields.Product.Set("ink")

	// Server errors find rows by their position, and the list by its name.
	form.SetError(serverErrors{"items.1.qty": "Out of stock", "items": "Too many items"})
	if b.Fields.Qty.Error().Get() != "Out of stock" || items.Error().Get() != "Too many items" {
		t.Fatalf("%q %q", b.Fields.Qty.Error().Get(), items.Error().Get())
	}

	items.Move(b, 0)
	if b.Fields.Qty.Name() != "items.0.qty" || a.Fields.Qty.Name() != "items.1.qty" || items.Rows().Get()[0] != b {
		t.Fatal("moving renames the fields")
	}
	items.Remove(b)
	if a.Fields.Product.Name() != "items.0.product" || items.Len() != 1 {
		t.Fatal("removing renames the fields that follow")
	}
	b.Fields.Product.Set("") // no longer part of the form
	if !form.Validate() {
		t.Fatal("the fields of a removed row are not validated")
	}

	// A successful submission makes the rows the initial ones.
	form.Submit(func(done func(error)) { done(nil) })
	if form.Dirty().Get() {
		t.Fatal("pristine after saving")
	}
	c := items.Add()
	a.Fields.Product.Set("pencil")
	items.Remove(a)
	if !form.Dirty().Get() {
		t.Fatal("dirty again")
	}
	form.Reset()
	if rows := items.Rows().Get(); len(rows) != 1 || rows[0] != a || a.Fields.Product.Get() != "pen" || form.Dirty().Get() {
		t.Fatalf("Reset must bring back the saved rows: %d rows, product %q", len(items.Rows().Get()), a.Fields.Product.Get())
	}
	c.Fields.Product.Set("")
	a.Fields.Product.Set("")
	if form.Validate() {
		t.Fatal("the restored row is validated again")
	}

	// Init: the record arrives.
	items.Init(2, func(i int, f item) { f.Product.Init([]string{"pen", "ink"}[i]); f.Qty.Init(i + 1) })
	if form.Dirty().Get() || items.Len() != 2 || items.Rows().Get()[1].Fields.Qty.Get() != 2 || !form.Validate() {
		t.Fatal("Init")
	}
}

func TestLeaveGuard(t *testing.T) {
	dom.Reset()
	form := ui.NewForm()
	name := ui.NewField(form, "name", "")
	root := dom.El("div")
	h := core.Mount(root, ui.LeaveGuard(form.Dirty()))
	if dom.Unload() {
		t.Fatal("nothing to lose yet")
	}
	name.Set("x")
	if !dom.Unload() {
		t.Fatal("the browser must ask while the form is dirty")
	}
	h.Unmount()
	if dom.Unload() || dom.LiveCallbacks() != 0 {
		t.Fatal("the guard goes away with the component")
	}
}
