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

func TestLayouts(t *testing.T) {
	dom.Reset()
	dom.ReplaceState("/customers/7")
	built := map[string]int{}
	shell := func(name string) func(router.Params, core.Component) core.Component {
		return func(p router.Params, outlet core.Component) core.Component {
			built[name]++
			return html.Div(html.Text("["+name+" "+p.Get("id")+p.Query("tab")+": "), outlet, html.Text("]"))
		}
	}
	leaf := func(name string) func(router.Params) core.Component {
		return func(p router.Params) core.Component {
			built[name]++
			return html.Text(name + " " + p.Get("id") + p.Get("line") + p.Get("path"))
		}
	}
	r := router.New(
		router.Route("/", leaf("home")),
		router.Layout("/customers/:id(int)", shell("customer"),
			router.Route("/", leaf("overview")),
			router.Route("/notes", leaf("notes")),
			router.Layout("/orders", shell("orders"),
				router.Route("/", leaf("list")),
				router.Route("/:line", leaf("line")),
			),
			router.Redirect("/old", "/customers/1/notes"),
			router.NotFound(leaf("no such page of a customer:")),
		),
		router.Layout("", shell("account"),
			router.Route("/profile", leaf("profile")),
			router.Route("/preferences", leaf("preferences")),
		),
		router.NotFound(leaf("404")),
	)
	h := core.Mount(dom.Body(), r.Outlet())
	defer func() {
		h.Unmount()
		r.Close()
		if dom.LiveCallbacks() != 0 {
			t.Errorf("LiveCallbacks = %d after Close", dom.LiveCallbacks())
		}
	}()
	shown := func() string { return dom.Body().Text() }
	check := func(url, want string, counts map[string]int) {
		t.Helper()
		if url != "" {
			r.Navigate(url)
		}
		if shown() != want {
			t.Fatalf("%s shows %q, want %q", url, shown(), want)
		}
		for name, n := range counts {
			if built[name] != n {
				t.Fatalf("at %s, %s was built %d times, want %d (%v)", url, name, built[name], n, built)
			}
		}
	}
	check("", "[customer 7: overview 7]", map[string]int{"customer": 1, "overview": 1})
	// Inside the layout only the outlet changes.
	check("/customers/7/notes", "[customer 7: notes 7]", map[string]int{"customer": 1, "notes": 1})
	check("/customers/7/orders", "[customer 7: [orders 7: list 7]]", map[string]int{"customer": 1, "orders": 1, "list": 1})
	check("/customers/7/orders/3", "[customer 7: [orders 7: line 73]]", map[string]int{"customer": 1, "orders": 1, "line": 1})
	check("/customers/7/orders/4", "[customer 7: [orders 7: line 74]]", map[string]int{"customer": 1, "orders": 1, "line": 2})
	// The query is not a reason to build anything again.
	check("/customers/7/orders/4?tab=x", "[customer 7: [orders 7: line 74]]", map[string]int{"customer": 1, "orders": 1, "line": 2})
	check("/customers/7", "[customer 7: overview 7]", map[string]int{"customer": 1, "overview": 2, "orders": 1})
	// Another customer is another layout.
	check("/customers/8/notes", "[customer 8: notes 8]", map[string]int{"customer": 2, "notes": 2})
	// A redirect and a page not found inside the layout.
	check("/customers/8/old", "[customer 1: notes 1]", map[string]int{"customer": 3})
	check("/customers/1/no/such", "[customer 1: no such page of a customer: 1no/such]", map[string]int{"customer": 3})
	// A number is asked for: anything else is not a customer.
	check("/customers/abc", "404 /customers/abc", nil)
	check("/customers/12x/notes", "404 /customers/12x/notes", nil)
	// A layout without a path of its own.
	check("/profile", "[account : profile ]", map[string]int{"account": 1})
	check("/preferences", "[account : preferences ]", map[string]int{"account": 1})
	check("/", "home ", map[string]int{"account": 1})
	// Back goes into a layout again.
	dom.Back()
	check("", "[account : preferences ]", map[string]int{"account": 2})
}

func TestTypedAndRestSegments(t *testing.T) {
	dom.Reset()
	dom.ReplaceState("/files/reports/2026/march.pdf")
	r := router.New(
		router.Route("/customers/new", page("new")),
		router.Route("/customers/:id(int)", func(p router.Params) core.Component {
			n, ok := p.Int("id")
			if !ok || n != p.Number("id") {
				t.Errorf("Int = %d, %v; Number = %d", n, ok, p.Number("id"))
			}
			return html.Text("customer " + p.Get("id"))
		}),
		router.Route("/customers/:slug", page("by name")),
		router.Route("/files/*path", page("file")),
		router.NotFound(page("404")),
	)
	h := core.Mount(dom.Body(), r.Outlet())
	defer func() { h.Unmount(); r.Close() }()
	for _, c := range [][2]string{
		{"", "file reports/2026/march.pdf"},
		{"/files/a%20b/c", "file a b/c"},
		{"/files", "file"},
		{"/customers/new", "new"},
		{"/customers/42", "customer 42"},
		{"/customers/042", "customer 042"},
		{"/customers/-1", "by name"},
		{"/customers/4.5", "by name"},
		{"/customers/ana", "by name"},
		{"/customers/99999999999999999999", "by name"},
		{"/customers/1/2", "404 /customers/1/2"},
	} {
		url, want := c[0], c[1]
		if url != "" {
			r.Navigate(url)
		}
		if got := dom.Body().Text(); got != want {
			t.Errorf("%q shows %q, want %q", url, got, want)
		}
	}
	if (router.Params{}).Number("id") != 0 {
		t.Error("Number of a parameter that is not there is not 0")
	}
}
