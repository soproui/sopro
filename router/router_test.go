package router_test

import (
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/router"
)

func page(name string) func(router.Params) core.Component {
	return func(p router.Params) core.Component {
		text := name
		if id := p.Get("id"); id != "" {
			text += " id=" + id
		}
		if tab := p.Query("tab"); tab != "" {
			text += " tab=" + tab
		}
		if path := p.Get("path"); path != "" {
			text += " " + path
		}
		return html.P(html.Text(text))
	}
}

func setup(t *testing.T, start string) (*router.Router, func() string) {
	t.Helper()
	dom.Reset()
	dom.ReplaceState(start)
	r := router.New(
		router.Route("/", page("home")),
		router.Route("/customers", page("list")),
		router.Route("/customers/new", page("new")),
		router.Route("/customers/:id", page("edit")),
		router.Route("/customers/:id/orders/:order", func(p router.Params) core.Component {
			return html.P(html.Text("order " + p.Get("id") + "/" + p.Get("order")))
		}),
		router.Redirect("/home", "/"),
		router.Redirect("/a", "/b"),
		router.Redirect("/b", "/a"),
		router.NotFound(page("404")),
	)
	h := core.Mount(dom.Body(), r.Outlet())
	t.Cleanup(func() {
		h.Unmount()
		r.Close()
		if dom.LiveCallbacks() != 0 {
			t.Errorf("LiveCallbacks = %d after Close", dom.LiveCallbacks())
		}
	})
	return r, func() string { return dom.Body().Text() }
}

func TestRoutingAndHistory(t *testing.T) {
	r, shown := setup(t, "/customers/7?tab=notes")
	if shown() != "edit id=7 tab=notes" {
		t.Fatalf("deep link shows %q", shown())
	}

	r.Navigate("/customers")
	if shown() != "list" || dom.URL() != "/customers" || r.Path().Get() != "/customers" {
		t.Fatalf("after Navigate: %q at %s", shown(), dom.URL())
	}
	r.Navigate("/customers/new") // a static segment wins over :id because it comes first
	if shown() != "new" {
		t.Fatalf("static route shows %q", shown())
	}
	r.Navigate("/customers/a%20b/orders/9/")
	if shown() != "order a b/9" || dom.URL() != "/customers/a%20b/orders/9" {
		t.Fatalf("params: %q at %s", shown(), dom.URL())
	}
	r.Navigate("/nope/deeper")
	if shown() != "404 /nope/deeper" {
		t.Fatalf("not found shows %q", shown())
	}

	dom.Back()
	dom.Back()
	if shown() != "new" || r.Location().Get().Path != "/customers/new" {
		t.Fatalf("after two Back: %q", shown())
	}

	r.Replace("/")
	dom.Back()
	if shown() != "list" {
		t.Fatalf("Replace must not add a history entry; Back shows %q", shown())
	}
}

func TestQueryChangeDoesNotRemountThePage(t *testing.T) {
	r, _ := setup(t, "/customers")
	before := dom.Body().ChildNodes()[0]
	r.Navigate("/customers?page=2")
	if !dom.Body().ChildNodes()[0].Equal(before) {
		t.Fatal("the page was remounted for a query-only change")
	}
	if r.Location().Get().Query != "page=2" || dom.URL() != "/customers?page=2" {
		t.Fatalf("location = %+v", r.Location().Get())
	}
	r.Navigate("/customers/3")
	if dom.Body().ChildNodes()[0].Equal(before) {
		t.Fatal("the page was not replaced for a different route")
	}
}

func TestRedirectsAndGuards(t *testing.T) {
	r, shown := setup(t, "/home")
	if shown() != "home" || dom.URL() != "/" {
		t.Fatalf("redirect on start: %q at %s", shown(), dom.URL())
	}

	// A redirect loop settles instead of hanging.
	r.Navigate("/a")
	if got := dom.URL(); got != "/a" && got != "/b" {
		t.Fatalf("redirect loop ended at %s", got)
	}

	loggedIn := false
	r.Navigate("/")
	r.Guard(func(to router.Location) string {
		if !loggedIn && to.Path != "/" {
			return "/?next=" + router.Escape(to.Path)
		}
		return ""
	})
	r.Navigate("/customers/5")
	if shown() != "home" || dom.URL() != "/?next=%2Fcustomers%2F5" {
		t.Fatalf("guarded: %q at %s", shown(), dom.URL())
	}
	if got := router.QueryValue(r.Location().Get().Query, "next"); got != "/customers/5" {
		t.Fatalf("next = %q", got)
	}
	loggedIn = true
	r.Navigate("/customers/5")
	if shown() != "edit id=5" {
		t.Fatalf("allowed: %q", shown())
	}
}

func TestLink(t *testing.T) {
	dom.Reset()
	r := router.New(router.Route("/", page("home")), router.Route("/x", page("x")))
	defer r.Close()
	h := core.Mount(dom.Body(), html.Div(r.Link("/x", html.Text("go")), r.Outlet()))
	defer h.Unmount()
	link := dom.Body().ChildNodes()[0].ChildNodes()[0]

	prevented := false
	link.Dispatch("click", dom.Event{Shift: true, DefaultPrevented: &prevented})
	if prevented || dom.URL() != "/" {
		t.Fatal("a modified click must be left to the browser")
	}
	link.Dispatch("click", dom.Event{DefaultPrevented: &prevented})
	if !prevented || dom.URL() != "/x" || link.Attr("href") != "/x" {
		t.Fatalf("click: prevented = %v, url = %s", prevented, dom.URL())
	}
}

func TestEscaping(t *testing.T) {
	for _, s := range []string{"", "plain-text_1.~", "a b&c=d/é?#%", "100%", "+"} {
		if got := router.Unescape(router.Escape(s)); got != s {
			t.Errorf("round trip of %q = %q (escaped %q)", s, got, router.Escape(s))
		}
	}
	for in, want := range map[string]string{"a+b": "a b", "%zz": "%zz", "%4": "%4", "%41%": "A%"} {
		if got := router.Unescape(in); got != want {
			t.Errorf("Unescape(%q) = %q, want %q", in, got, want)
		}
	}
	if got := router.QueryValue("q=ana+lima&page=2&q=x", "q"); got != "ana lima" {
		t.Errorf("QueryValue = %q", got)
	}
	if got := router.Parse("customers/?a=1#frag"); got != (router.Location{Path: "/customers", Query: "a=1"}) {
		t.Errorf("Parse = %+v", got)
	}
}

// Under a base path the application keeps working with its own paths; only
// the addresses written into links carry the base.
func TestLinkUnderABasePath(t *testing.T) {
	dom.Reset()
	dom.SetBase("/docs")
	defer dom.SetBase("")
	r := router.New(router.Route("/", page("home")), router.Route("/x", page("x")))
	defer r.Close()
	h := core.Mount(dom.Body(), html.Div(r.Link("/x", html.Text("go")), r.Outlet()))
	defer h.Unmount()
	link := dom.Body().ChildNodes()[0].ChildNodes()[0]
	if link.Attr("href") != "/docs/x" {
		t.Fatalf("href under a base: %q", link.Attr("href"))
	}
	prevented := false
	link.Dispatch("click", dom.Event{DefaultPrevented: &prevented})
	if dom.Path() != "/x" || r.Path().Get() != "/x" {
		t.Fatalf("path after the click: dom %q, router %q", dom.Path(), r.Path().Get())
	}
	for in, want := range map[string]string{"/": "/docs/", "https://example.com/x": "https://example.com/x", "//cdn/x": "//cdn/x", "#top": "#top"} {
		if got := dom.Href(in); got != want {
			t.Errorf("Href(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBlock(t *testing.T) {
	r, text := setup(t, "/customers/new")
	dirty := true
	var proceed func()
	asked := ""
	remove := r.Block(func(to router.Location, p func()) bool {
		if !dirty {
			return false
		}
		asked, proceed = to.Path, p
		return true
	})

	r.Navigate("/customers")
	if text() != "new" || dom.URL() != "/customers/new" || asked != "/customers" {
		t.Fatalf("a held navigation changes nothing: %q %q, asked %q", text(), dom.URL(), asked)
	}
	proceed()
	proceed() // only once
	if text() != "list" || dom.URL() != "/customers" {
		t.Fatalf("proceed completes it: %q %q", text(), dom.URL())
	}

	// The back button: the browser moves first, and the address is put back.
	dom.Back()
	if text() != "list" || dom.URL() != "/customers" || asked != "/customers/new" {
		t.Fatalf("back while blocked: %q %q, asked %q", text(), dom.URL(), asked)
	}
	proceed()
	if text() != "new" || dom.URL() != "/customers/new" {
		t.Fatalf("back, confirmed: %q %q", text(), dom.URL())
	}

	dirty = false
	r.Navigate("/")
	if text() != "home" {
		t.Fatal("nothing to lose: the navigation goes")
	}
	dirty = true
	remove()
	r.Navigate("/customers")
	if text() != "list" {
		t.Fatal("a removed blocker is not asked")
	}
}
