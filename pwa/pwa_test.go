package pwa

import (
	"slices"
	"testing"

	"github.com/soproui/sopro/dom"
)

func TestFollowsThePage(t *testing.T) {
	dom.Reset()
	started = false
	if !Supported() {
		t.Fatal("supported until the page says otherwise")
	}
	if Status().Get() != (Offline{}) || Installable().Get() || Update().Get() || Stale().Get() || Installed().Get() {
		t.Fatal("nothing is known at the start")
	}

	// The files arrive, and then every one is kept.
	dom.PWASay("preparing", 3, 40, "")
	if got := Status().Get(); got != (Offline{State: Preparing, Done: 3, Total: 40}) {
		t.Fatalf("preparing: %+v", got)
	}
	dom.PWASay("failed", 0, 0, "quota: no room")
	if got := Status().Get(); got.State != Failed || got.Problem != "quota: no room" {
		t.Fatalf("failed: %+v", got)
	}
	dom.PWASay("ready", 0, 0, "")
	if Status().Get().State != Ready {
		t.Fatal("ready")
	}
	// What is ready stays ready while the next build arrives or fails.
	dom.PWASay("preparing", 1, 40, "")
	dom.PWASay("failed", 0, 0, "x")
	dom.PWASay("next-preparing", 1, 40, "")
	if Status().Get().State != Ready {
		t.Fatalf("a build in use is not unprepared by the next: %+v", Status().Get())
	}

	// Installing.
	dom.PWASay("installable", 1, 0, "")
	if !Installable().Get() {
		t.Fatal("installable")
	}
	Install()
	dom.PWASay("installed", 1, 0, "")
	if !Installed().Get() || Installable().Get() {
		t.Fatal("installed, and no longer on offer")
	}

	// Versions.
	dom.PWASay("update", 1, 0, "")
	if !Update().Get() {
		t.Fatal("update")
	}
	Apply()
	Check()
	if got := dom.PWAAsked(); !slices.Equal(got, []string{"install", "apply", "check"}) {
		t.Fatalf("asked: %v", got)
	}
	dom.PWASay("stale", 0, 0, "")
	if !Stale().Get() || Update().Get() {
		t.Fatal("a page left behind is stale, with nothing to apply")
	}
	dom.PWASay("unavailable", 0, 0, "")
	if Supported() {
		t.Fatal("unavailable")
	}
}

func TestAutoUpdate(t *testing.T) {
	dom.Reset()
	started = false
	update.Set(false)
	stale.Set(false)
	safe := false
	AutoUpdate(func() bool { return safe })
	applied := func() int {
		n := 0
		for _, asked := range dom.PWAAsked() {
			if asked == "apply" {
				n++
			}
		}
		return n
	}
	dom.PWASay("update", 1, 0, "")
	dom.Advance(10000)
	if applied() != 0 {
		t.Fatal("applied while it was not safe")
	}
	safe = true
	dom.Advance(2000)
	if applied() != 1 {
		t.Fatalf("applied %d times", applied())
	}
	dom.PWASay("stale", 0, 0, "")
	if dom.Reloads != 1 {
		t.Fatalf("a page left behind is loaded again: %d", dom.Reloads)
	}
	dom.Advance(30 * 60 * 1000)
	if !slices.Contains(dom.PWAAsked(), "check") {
		t.Fatal("it looks for a build from time to time")
	}
}
