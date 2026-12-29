package router_test

import (
	"slices"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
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

func TestSetQueryAndRemountOn(t *testing.T) {
	dom.Reset()
	dom.ReplaceState("/dns?zone=a&page=2&keep=x")
	built := 0
	r := router.New(router.Route("/dns", func(p router.Params) core.Component { built++; return html.P(html.Text(p.Query("zone"))) }).RemountOn("zone"))
	defer r.Close()
	defer core.Mount(dom.Body(), r.Outlet()).Unmount()
	r.SetQuery("page", "3")
	if built != 1 {
		t.Fatalf("built %d times for a parameter it does not name", built)
	}
	changes := 0
	r.Location().Subscribe(func() { changes++ })
	r.SetQuery("zone", "b c", "page", "")
	if got := r.Location().Get().String(); got != "/dns?zone=b%20c&keep=x" || changes != 1 || built != 2 {
		t.Fatalf("at %s after %d changes, built %d times", got, changes, built)
	}
	r.SetQuery("zone", "b c")
	if changes != 1 {
		t.Fatal("nothing changed")
	}
}

func TestPushQuery(t *testing.T) {
	dom.Reset()
	dom.ReplaceState("/files?keep=x")
	r := router.New(router.Route("/files", func(router.Params) core.Component { return html.P() }))
	defer r.Close()
	defer core.Mount(dom.Body(), r.Outlet()).Unmount()
	r.PushQuery("folder", "a b", "page", "")
	r.PushQuery("folder", "a b")
	if got := r.Location().Get().String(); got != "/files?keep=x&folder=a%20b" {
		t.Fatal(got)
	}
	dom.Back()
	if got := r.Location().Get().String(); got != "/files?keep=x" {
		t.Fatal("back goes to the folder before: " + got)
	}
}
