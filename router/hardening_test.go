package router_test

import (
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/router"
)

func TestHardeningBlockOnCleanPageCorruptsBackHistoryIntoLoop(t *testing.T) {
	dom.Reset()
	r := router.New(
		router.Route("/a", func(router.Params) core.Component { return html.Text("a") }),
		router.Route("/b", func(router.Params) core.Component { return html.Text("b") }),
	)
	defer r.Close()

	r.Navigate("/a")
	r.Navigate("/b")
	remove := r.Block(func(to router.Location, proceed func()) bool { return false })
	defer remove()

	dom.Back()
	if got := r.Location().Get().Path; got != "/a" {
		t.Fatalf("expected /a after Back, got %s", got)
	}
	dom.Back()
	if got := r.Location().Get().Path; got == "/b" {
		t.Fatal("Back from /a looped back into /b")
	}
}

func TestHardeningMultipleBlockersSecondBypassed(t *testing.T) {
	dom.Reset()
	r := router.New(
		router.Route("/a", func(router.Params) core.Component { return html.Text("a") }),
		router.Route("/b", func(router.Params) core.Component { return html.Text("b") }),
	)
	defer r.Close()

	r.Navigate("/a")
	var proceed1 func()
	r.Block(func(to router.Location, proceed func()) bool { proceed1 = proceed; return true })
	blocker2Called := false
	r.Block(func(to router.Location, proceed func()) bool { blocker2Called = true; return true })

	r.Navigate("/b")
	proceed1()
	if !blocker2Called && r.Location().Get().Path == "/b" {
		t.Fatal("second blocker bypassed when first called proceed()")
	}
}

func TestHardeningPathSegmentCorruptsPlusIntoSpace(t *testing.T) {
	dom.Reset()
	var gotTag string
	r := router.New(router.Route("/tags/:tag", func(p router.Params) core.Component {
		gotTag = p.Get("tag")
		return html.Text(gotTag)
	}))
	defer r.Close()
	h := core.Mount(dom.Body(), r.Outlet())
	defer h.Unmount()

	r.Navigate("/tags/c++")
	if gotTag != "c++" {
		t.Fatalf("got %q, want %q", gotTag, "c++")
	}
}
