package client

import (
	"errors"
	"testing"

	"github.com/soproui/sopro/reactive"
)

func TestRefreshThatTells(t *testing.T) {
	var answers []func(int, error)
	sc := reactive.NewScope()
	dep := reactive.NewSignal(0)
	failed := ""
	r := NewResource(sc, func(done func(int, error)) func() {
		answers = append(answers, done)
		return nil
	}, dep).Quiet().OnRefreshError(func(err error) { failed = err.Error() })
	last := func() func(int, error) { return answers[len(answers)-1] }
	last()(0, errors.New("first"))
	if failed != "" || r.State().Get() != Failed || r.LastError().Get().Error() != "first" {
		t.Fatal("the first load is of the state")
	}
	dep.Set(1) // not Ready: a load as any other
	if r.State().Get() != Loading || r.LastError().Get() != nil {
		t.Fatal("quiet before there is anything to show")
	}
	last()(1, nil)
	dep.Set(2)
	if r.State().Get() != Ready || !r.Refreshing().Get() {
		t.Fatal("a dependency takes away what is shown")
	}

	var ends []string
	r.RefreshThen(func(err error) { ends = append(ends, "a") })
	r.RefreshThen(func(err error) {
		if r.Data().Get() != 3 {
			t.Error("called before the data")
		}
		ends = append(ends, "b")
	})
	if len(ends) != 0 {
		t.Fatal("not answered yet")
	}
	last()(3, nil)
	last()(4, nil) // an answer counts once
	if len(ends) != 2 || r.Data().Get() != 3 {
		t.Fatal(ends)
	}
	var got error
	r.RefreshThen(func(err error) { got = err })
	last()(0, errors.New("gone"))
	if got == nil || failed != "gone" || r.State().Get() != Ready || r.Err().Error() != "gone" {
		t.Fatal(got, failed)
	}
	r.RefreshThen(func(error) { t.Error("called after it was closed") })
	sc.Dispose()
	last()(9, nil)
}
