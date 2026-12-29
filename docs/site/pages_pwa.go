//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/pwa"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// pwaState is what this page knows of its own installation, as the
// example of the page that explains it.
func pwaState() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		line := func(id, label string, value core.Component) ui.Component {
			return ui.HBox(ui.Box(said(label)).Class("doc-platform-label"), ui.Box(value).Attr("data-testid", id)).
				Gap(10).Align(ui.AlignCenter).Wrap()
		}
		yes := func(v reactive.Value[bool], on, off string) core.Component {
			return core.If(v, badge(ui.Success, on), badge(ui.Info, off))
		}
		status := pwa.Status()
		offline := core.Switch(reactive.NewComputed(sc, func() pwa.State { return status.Get().State }, status), func(s pwa.State) core.Component {
			switch s {
			case pwa.Ready:
				return badge(ui.Success, tr0("Every file is kept: it works without a network"))
			case pwa.Preparing:
				return ui.HBox(badge(ui.Info, tr0("Keeping the files")), ui.TextFunc(status, func(o pwa.Offline) string {
					return strconv.Itoa(o.Done) + " / " + strconv.Itoa(o.Total)
				})).Gap(8).Align(ui.AlignCenter)
			case pwa.Failed:
				return badge(ui.Danger, tr0("The files could not be kept"))
			}
			if !pwa.Supported() {
				return badge(ui.Warning, tr0("This page has no service worker"))
			}
			return badge(ui.Info, tr0("Not known yet"))
		})
		return ui.VBox(
			line("pwa-offline", tr0("Without a network"), offline),
			line("pwa-installable", tr0("Installing"), yes(pwa.Installable(), tr0("The browser offers to install"), tr0("The browser made no offer"))),
			line("pwa-installed", tr0("Installed"), yes(pwa.Installed(), tr0("Running as an installed application"), tr0("Running in a tab"))),
			line("pwa-update", tr0("Newer build"), yes(pwa.Update(), tr0("One is ready to be used"), tr0("None is waiting"))),
		).Gap(8)
	})
}

// installHere is the button of the page about installing: the same action
// as the one at the top of every page, for whoever put the invitation off.
func installHere() ui.Component {
	return core.Func(func(ctx *core.Context) core.Component {
		installed := pwa.Installed()
		return core.Switch(installed, func(done bool) core.Component {
			switch {
			case !pwa.Supported():
				return note(ui.Info, "This copy of the guide was built without a service worker, so it cannot be installed.")
			case done:
				return note(ui.Info, "You are reading the installed guide.")
			}
			return ui.Button(tr("Install the Sopro Pocket Guide")).Variant(ui.Primary).Icon(icons.Download()).
				Attr("data-testid", "pwa-install-here").OnClick(install)
		})
	})
}

func pwaPage() ui.Component {
	return page("Installing and working offline",
		"An application that can be installed, opens without a network and replaces itself with a newer build, written by the build with no other tool.",
		section("Asking for it",
			codeFile("pwa.json", `{
  "name": "Acme Orders",
  "short_name": "Orders",
  "description": "Orders, customers and stock.",
  "theme_color": "#00726e",
  "background_color": "#f6f8fa",
  "icons": [
    {"src": "static/icon-192.png"},
    {"src": "static/icon-512.png"},
    {"src": "static/icon-maskable-512.png", "purpose": "maskable"}
  ]
}`),
			prose("A file named `pwa.json` beside the main package is all it takes. `sopro build` then writes a manifest, which is what tells a browser the application can be installed, and a service worker, which keeps every file of the build in the browser and answers for them when there is no network. An application without the file gets neither, and does not carry a line of this."),
			list(
				"`name` is required; `short_name` is the name under the icon. The colors are those of the bars of the system and of the screen it shows while the application opens.",
				"The icons are square PNG files under `static/`. Browsers ask for one of 192 pixels and one of 512 before they offer to install. An icon with `purpose` `maskable` is drawn with room around it, so that the system can cut it to its shape.",
				"`display` is `standalone` by default, a window of its own; `skip` lists patterns of files that are left out of what is kept, as in `static/videos/*`.",
				"With `-base /orders/`, the manifest, the worker, the icons and everything kept stay under `/orders/`, and nothing else of the host is touched.",
				"`-pwa none` builds without it. `sopro dev` never writes it, so that a page being worked on is never an old one.",
			),
		),
		section("Install this guide",
			prose("This guide is built that way, so it is the nearest example. The button asks the browser to install it; where a browser does not offer to, it says how to do it by hand."),
			installHere(),
		),
		section("What a page knows",
			example(
				ui.Box(pwaState()).Attr("data-testid", "pwa-state"),
				`
ui.TextFunc(pwa.Status(), func(o pwa.Offline) string {
    switch o.State {
    case pwa.Preparing:
        return fmt.Sprintf("Keeping the files: %d of %d", o.Done, o.Total)
    case pwa.Ready:
        return "Available without a network"
    case pwa.Failed:
        return "Could not be kept: " + o.Problem
    }
    return ""
})

core.If(pwa.Installable(), ui.Button("Install").OnClick(pwa.Install), nil)

core.If(pwa.Update(), ui.Alert(ui.Info,
    ui.Text("A new version is available."),
    ui.Button("Update now").OnClick(pwa.Apply)), nil)`),
			prose("Package `pwa` is how an application follows all this, as reactive values. It is optional: the worker does its part without it, and an application that never asks about its versions is updated the next time it is opened after every one of its windows was closed."),
			props("pwa",
				prop{"Status()", "How far the application is from working without a network: `Preparing`, with how many files of how many, `Ready` or `Failed`, with the problem."},
				prop{"Installable() / Install()", "Whether the browser offers to install, and the question to the user. `Install` is called from a click."},
				prop{"Installed()", "Whether the page runs as an installed application."},
				prop{"Update() / Apply()", "Whether a newer build is whole and waiting, and the start of its use: the page is loaded again with it."},
				prop{"Stale()", "Whether another page started using a newer build while this one goes on with its own."},
				prop{"Check()", "Asks the browser to look for a newer build now."},
				prop{"Supported()", "Whether the page has a service worker to count on."},
			),
		),
		section("Always the newest build",
			code(`
pwa.AutoUpdate(func() bool { return !form.Dirty().Get() })`),
			prose("A new build normally waits until every window of the application is closed. With `AutoUpdate`, called once when the application starts, it is used as soon as the function says that nothing would be lost, and the page loads again."),
			prose("`sopro dev` writes no service worker, and removes the one a build served at the same address before had left there. Chrome may take half a minute to change them, because it waits for the old one to be idle."),
		),
		section("One build at a time",
			prose("The worker keeps a build whole and apart from any other: a page reads the files of the build it started with and of no other, whatever was published since. That is what keeps a page from running the application of one build with the texts of another."),
			list(
				"A newer build is downloaded in the background while the one in use goes on. Each file is checked against the hash the build wrote for it, and the build is offered only when every file is there. A publication caught half way is refused, and tried again later.",
				"`Apply` starts using it in the page that asked, which is loaded again. Other pages that are open go on reading the files of the build they have, and `Stale` tells them. Nothing is loaded again under the hands of a user.",
				"The files of an older build are forgotten when no page reads them any more.",
				"Only what the build wrote is answered by the worker, and only for reading. What the application asks of a server, and anything of another origin, goes to the network as before and is never kept: the answers of one user are not left behind for another.",
			),
			note(ui.Warning, "The first visit needs a network, and a browser may refuse to keep the files or discard them when the device is short of room: `Status` says what happened, it does not promise. Safari and Firefox do not let a page offer to install; there the user installs from the menu of the browser, and `Installable` stays false."),
		),
	)
}
