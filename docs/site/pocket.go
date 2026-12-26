//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/i18n"
	"github.com/soproui/sopro/network"
	"github.com/soproui/sopro/pwa"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// The tutor as the Sopro Pocket Guide: an application that is installed and
// read without a network. What is here is its interface, which never gets
// in the way of reading: an invitation that is dismissed for good, an
// action at the top, a line that says when the guide is whole on the
// device, and the news of a version that waits.

// inviteKey is where the answer to the invitation is kept.
const inviteKey = "sopro-docs-install"

var (
	// invited is false once the reader said "not now", in this visit or in
	// one before.
	invited = reactive.NewSignal(true)
	// howTo is the dialog that says how to install where the browser does
	// not ask.
	howTo = reactive.NewSignal(false)
	// later is true once the reader put a new version off, for this visit.
	later = reactive.NewSignal(false)
)

func startPocket() {
	if kept, _ := dom.StorageGet(inviteKey); kept != "" {
		invited.Set(false)
	}
	// A new version is looked for when the network comes back, which is
	// when one that was published meanwhile can arrive.
	online := network.Online()
	reactive.NewEffect(reactive.NewScope(), func() {
		if online.Get() {
			pwa.Check()
		}
	}, online)
}

// install asks the browser to install the guide, where it offers to; where
// it does not, the reader is told how to do it.
func install() {
	if pwa.Installable().Get() {
		pwa.Install()
		return
	}
	howTo.Set(true)
}

func dismissInvite() {
	invited.Set(false)
	dom.StorageSet(inviteKey, "later")
}

// canInstall is true while installing makes sense: the page has a service
// worker and is not the installed guide itself.
func canInstall(sc *reactive.Scope) reactive.Value[bool] {
	installed := pwa.Installed()
	return reactive.NewComputed(sc, func() bool { return pwa.Supported() && !installed.Get() }, installed)
}

// installAction is the button at the top of every page.
func installAction() core.Component {
	return core.Func(func(ctx *core.Context) core.Component {
		return core.If(canInstall(ctx.Scope()),
			ui.IconButton(icons.Download()).Label(tr("Install the Sopro Pocket Guide")).Variant(ui.Ghost).
				Class("doc-pocket-action").Attr("data-testid", "pocket-install").OnClick(install), nil)
	})
}

// offlineLine says, under the version, how far the guide is from being
// read without a network. It says it is available only when every file is.
func offlineLine() core.Component {
	return core.Func(func(ctx *core.Context) core.Component {
		sc := ctx.Scope()
		status, online := pwa.Status(), network.Online()
		state := reactive.NewComputed(sc, func() pwa.State { return status.Get().State }, status)
		return html.Div(
			core.Switch(i18n.Language(), func(string) core.Component {
				return core.Switch(state, func(s pwa.State) core.Component {
					switch s {
					case pwa.Preparing:
						return html.Span(html.Text(tr("Preparing the guide for use offline")+" "), html.TextFunc(status, func(o pwa.Offline) string {
							if o.Total == 0 {
								return ""
							}
							return strconv.Itoa(o.Done*100/o.Total) + "%"
						})).Attr("data-state", "preparing")
					case pwa.Ready:
						return html.Span(icons.Check(), html.Text(tr("Guide available offline"))).Class("doc-pocket-ready").Attr("data-state", "ready")
					case pwa.Failed:
						return html.Span(html.TextFunc(status, func(o pwa.Offline) string {
							if len(o.Problem) >= 5 && o.Problem[:5] == "quota" {
								return tr("No room on this device to keep the guide for use offline")
							}
							return tr("The guide could not be kept for use offline; it will be tried again")
						})).Attr("data-state", "failed")
					}
					return nil
				})
			}),
			core.Switch(i18n.Language(), func(string) core.Component {
				return core.If(online, nil, html.Span(html.Text(tr("You are offline"))).Class("doc-pocket-off"))
			}),
			// On a phone the bar at the top has no room for the action, so
			// it is here, in the menu.
			core.Switch(i18n.Language(), func(string) core.Component {
				return core.If(canInstall(sc),
					html.El("button", html.Text(tr("Install"))).Attr("type", "button").
						Class("doc-pocket-link").Attr("data-testid", "pocket-install-menu").
						On("click", func(dom.Event) { install() }), nil)
			}),
		).Class("doc-pocket-line", "sopro-sidebar-hide").Attr("data-testid", "pocket-offline").Attr("role", "status")
	})
}

// pocket is what the guide says without being asked: the invitation to
// install it, once, and the news of a version that waits.
func pocket() core.Component {
	return core.Func(func(ctx *core.Context) core.Component {
		sc := ctx.Scope()
		can := canInstall(sc)
		invite := reactive.NewComputed(sc, func() bool { return invited.Get() && can.Get() }, invited, can)
		update, stale := pwa.Update(), pwa.Stale()
		news := reactive.NewComputed(sc, func() int {
			switch {
			case stale.Get():
				return 2
			case update.Get() && !later.Get():
				return 1
			}
			return 0
		}, update, stale, later)
		card := func(id, title, text string, actions ...core.Component) core.Component {
			return html.Div(
				html.P(html.Text(title)).Class("doc-pocket-title"),
				html.P(html.Text(text)).Class("doc-pocket-text"),
				ui.HBox(actions...).Gap(8).Wrap(),
			).Class("doc-pocket-card").Attr("data-testid", id)
		}
		return html.Div(
			core.Switch(i18n.Language(), func(string) core.Component {
				return html.Div(
					core.Switch(news, func(kind int) core.Component {
						switch kind {
						case 1:
							return card("pocket-update", tr("A new version of the documentation is available"),
								tr("It is already on this device. Updating loads this page again."),
								ui.Button(tr("Update now")).Variant(ui.Primary).Size(ui.Small).OnClick(pwa.Apply),
								ui.Button(tr("Later")).Size(ui.Small).OnClick(func() { later.Set(true) }))
						case 2:
							return card("pocket-stale", tr("A newer version is in use in another window"),
								tr("This page goes on with the version it has. Loading it again brings the new one."),
								ui.Button(tr("Load again")).Variant(ui.Primary).Size(ui.Small).OnClick(dom.Reload))
						}
						return nil
					}),
					core.If(invite, core.Func(func(*core.Context) core.Component {
						return card("pocket-invite", tr("Install the Sopro Pocket Guide"),
							tr("Read the documentation, its components and its code examples even without a network."),
							ui.Button(tr("Install")).Variant(ui.Primary).Size(ui.Small).Icon(icons.Download()).OnClick(install),
							ui.Button(tr("Not now")).Size(ui.Small).OnClick(dismissInvite))
					}), nil),
				).Class("doc-pocket").Attr("role", "region").Attr("aria-label", tr("Sopro Pocket Guide"))
			}),
			core.Switch(i18n.Language(), func(string) core.Component {
				return ui.Dialog(howTo, tr("Install the Sopro Pocket Guide"),
					html.P(html.Text(tr("This browser installs from its own menu, not from a button of the page:"))),
					html.Ul(
						html.Li(html.Text(tr("Chrome and Edge: the install icon at the end of the address bar, or Install in the menu."))),
						html.Li(html.Text(tr("Safari on iPhone and iPad: Share, then Add to Home Screen."))),
						html.Li(html.Text(tr("Safari on Mac: File, then Add to Dock."))),
						html.Li(html.Text(tr("Firefox on Android: the menu, then Install. Firefox on a computer does not install applications."))),
					).Class("doc-list"),
					html.P(html.Text(tr("Installed or not, the guide is kept on this device and opens without a network once it says so under its version."))),
				).Footer(ui.Button(tr("Close")).OnClick(func() { howTo.Set(false) }))
			}),
		)
	})
}
