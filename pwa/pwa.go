// Package pwa tells an application about being installed and about its
// versions, when it was built as one that works without a network: with a
// pwa.json beside its main package, for which `sopro build` writes a
// manifest and a service worker.
//
// The worker keeps every file of a build together, and a page only ever
// reads the files of the build it started with. A new build is downloaded
// whole, in the background, while the one in use goes on; when it is ready
// Update says so, and Apply starts using it.
//
// Nothing here is certain to happen: a browser may not offer to install,
// may refuse to keep the files or may discard them later. The values say
// what is known.
package pwa

import (
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

// State is how far the application is from working without a network.
type State int

const (
	// Unknown is the state before the page has heard from its worker, and
	// the one that stays in a browser without service workers or in a
	// build without pwa.json.
	Unknown State = iota
	// Preparing means the files are being kept: Done of Total so far.
	Preparing
	// Ready means every file of this build is kept: the application opens
	// and works without a network.
	Ready
	// Failed means the files could not all be kept; Problem says why. The
	// browser tries again the next time the application is opened.
	Failed
)

// Offline is what is known about working without a network.
type Offline struct {
	State       State
	Done, Total int
	// Problem is what went wrong, when State is Failed. It starts with
	// "quota" when the browser has no room for the files.
	Problem string
}

var (
	started     bool
	send        func(command string)
	offline     = reactive.NewSignal(Offline{})
	installable = reactive.NewSignal(false)
	installed   = reactive.NewSignal(false)
	update      = reactive.NewSignal(false)
	stale       = reactive.NewSignal(false)
	supported   = true
)

func start() {
	if started {
		return
	}
	started = true
	send = dom.PWA(func(kind string, a, b int, text string) {
		switch kind {
		case "unavailable":
			supported = false
		case "installable":
			installable.Set(a == 1)
		case "installed":
			installed.Set(true)
			installable.Set(false)
		case "preparing":
			if offline.Get().State != Ready {
				offline.Set(Offline{State: Preparing, Done: a, Total: b})
			}
		case "failed":
			if offline.Get().State != Ready {
				offline.Set(Offline{State: Failed, Problem: text})
			}
		case "ready":
			offline.Set(Offline{State: Ready})
		case "update":
			update.Set(true)
		case "stale":
			stale.Set(true)
			update.Set(false)
		}
	})
}

// Supported reports whether the page has a service worker to count on: the
// build wrote one and the browser has them. Without it nothing else here
// ever changes.
func Supported() bool { start(); return supported }

// Status follows how far the application is from working without a
// network.
//
//	ui.TextFunc(pwa.Status(), func(o pwa.Offline) string {
//		if o.State == pwa.Ready {
//			return "Available offline"
//		}
//		return ""
//	})
func Status() reactive.Value[Offline] { start(); return offline }

// Installable is true while the browser offers to install the application
// and waits for it to ask. Only some browsers do: in the others, Safari
// among them, the user installs from the menu of the browser, and this
// stays false.
func Installable() reactive.Value[bool] { start(); return installable }

// Install asks the browser to install the application, which asks the
// user. Call it from something the user did, such as a click, and only
// while Installable is true: a browser allows one question for each offer.
func Install() { start(); send("install") }

// Installed is true when the page runs as an installed application, in a
// window of its own, or was installed just now. A browser does not tell a
// page that it is installed while it is open in a tab.
func Installed() reactive.Value[bool] { start(); return installed }

// Update is true when a newer build is whole and waits to be used. It is
// used on its own once every window of the application is closed; Apply
// does not wait for that.
func Update() reactive.Value[bool] { start(); return update }

// Apply starts using the build that waits: this page is loaded again, with
// it. Other pages of the application that are open go on with the build
// they have, and Stale tells them.
func Apply() { start(); send("apply") }

// Stale is true when a newer build is in use by another page: this one
// goes on with the files it started with, and gets the new ones when it is
// loaded again.
func Stale() reactive.Value[bool] { start(); return stale }

// Check asks the browser to look for a newer build now. It does so on its
// own when the application is opened, and from time to time.
func Check() { start(); send("check") }

// AutoUpdate keeps the application on its newest build without asking the
// user: a build that is ready is applied, which loads the page again, as
// soon as safe reports that nothing would be lost, such as when no form has
// changes. It also looks for a build every half hour, for a page that stays
// open for days. A nil safe is always safe.
//
//	pwa.AutoUpdate(func() bool { return !form.Dirty().Get() })
//
// Call it once, when the application starts. Without it a new build waits
// until every window of the application is closed, or for Apply.
func AutoUpdate(safe func() bool) {
	start()
	waiting, left := false, false
	var try func()
	try = func() {
		waiting = false
		if left || !update.Get() && !stale.Get() {
			return
		}
		if safe != nil && !safe() {
			waiting = true
			dom.SetTimeout(2000, try)
			return
		}
		if stale.Get() {
			left = true
			dom.Reload()
			return
		}
		Apply()
	}
	reactive.NewEffect(nil, func() {
		if !waiting {
			try()
		}
	}, update, stale)
	var look func()
	look = func() {
		Check()
		dom.SetTimeout(30*60*1000, look)
	}
	dom.SetTimeout(30*60*1000, look)
}
