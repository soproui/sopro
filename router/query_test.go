package router_test

import (
	"slices"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/router"
)

func TestQuerySignals(t *testing.T) {
	r, _ := setup(t, "/customers?tab=notes&x=%41")
	r.Navigate("/customers/7?tab=notes&x=%41")
	sc := reactive.NewScope()
	tab, open := r.Query(sc, "tab"), r.QueryList(sc, "open")
	if tab.Get() != "notes" || open.Get() != nil {
		t.Fatalf("start: %q %v", tab.Get(), open.Get())
	}

	open.Set([]string{"a b", "c,d"})
	if dom.URL() != "/customers/7?tab=notes&x=%41&open=a%20b&open=c%2Cd" {
		t.Fatalf("a list: %s", dom.URL())
	}
	tab.Set("orders") // in the place it was, the others as written
	if dom.URL() != "/customers/7?tab=orders&x=%41&open=a%20b&open=c%2Cd" {
		t.Fatalf("a value: %s", dom.URL())
	}
	tab.Set("")
	if dom.URL() != "/customers/7?x=%41&open=a%20b&open=c%2Cd" {
		t.Fatalf("empty takes it out: %s", dom.URL())
	}

	// The history entry was replaced: back goes to where the page was before.
	dom.Back()
	if dom.URL() != "/customers?tab=notes&x=%41" || tab.Get() != "notes" || open.Get() != nil {
		t.Fatalf("back: %s %q %v", dom.URL(), tab.Get(), open.Get())
	}
	r.Navigate("/customers?open=z")
	if !slices.Equal(open.Get(), []string{"z"}) || tab.Get() != "" {
		t.Fatalf("the address moves the signals: %q %v", tab.Get(), open.Get())
	}

	remove := r.Block(func(router.Location, func()) bool { return true })
	tab.Set("held")
	open.Set(nil)
	if dom.URL() != "/customers?open=z" || tab.Get() != "" || !slices.Equal(open.Get(), []string{"z"}) {
		t.Fatalf("a held change: %s %q %v", dom.URL(), tab.Get(), open.Get())
	}
	remove()

	sc.Dispose()
	r.Navigate("/customers?tab=late")
	if tab.Get() != "" {
		t.Fatalf("followed after its scope: %q", tab.Get())
	}
}
