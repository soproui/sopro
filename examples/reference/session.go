//go:build js && wasm

package main

import (
	"strings"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// authState is what the application knows about the session. The session
// itself is an HttpOnly cookie: no token ever reaches this program, so
// there is nothing to store and nothing a script could steal from it.
type authState int

const (
	checking authState = iota // the first answer of GET /session has not arrived
	signedOut
	signedIn
)

var (
	auth   = reactive.NewSignal(checking)
	user   = reactive.NewSignal(Profile{})
	unread = reactive.NewSignal(0)
)

// restoreSession asks the API who is signed in, once, at startup. Until it
// answers, the application shows neither the login form nor a page.
func restoreSession() {
	client.Get(api, "/session", func(p Profile, err error) {
		if err != nil {
			// Not signed in, or the API is unreachable: the login form says
			// which when the user tries.
			settle(signedOut, Profile{}, "")
			return
		}
		settle(signedIn, p, "")
	})
}

// settle records the session state and goes to url, or stays where the
// browser is when url is empty; the router's guard then moves that to where
// the new state belongs. It all happens in one batch, so no page is ever
// mounted for a state it should not see.
func settle(state authState, p Profile, url string) {
	if url == "" {
		url = app.Location().Get().String()
	}
	reactive.Batch(func() {
		user.Set(p)
		auth.Set(state)
		if state != signedIn {
			unread.Set(0)
		}
		app.Replace(url)
	})
	if state == signedIn {
		refreshUnread()
	}
}

// refreshUnread loads the number shown on the bell. It runs after sign-in
// and after actions that change it; nothing polls.
func refreshUnread() {
	client.Get(api, "/notifications", func(in Inbox, err error) {
		if err == nil && auth.Get() == signedIn {
			unread.Set(in.Unread)
		}
	})
}

// sessionExpired is the client's OnError hook: a 401 while signed in means
// the session ended on the server.
func sessionExpired(err error) {
	if !client.IsStatus(err, 401) || auth.Get() != signedIn {
		return
	}
	// Let the failed request finish delivering its error before the page
	// that made it is unmounted.
	dom.SetTimeout(0, func() {
		if auth.Get() != signedIn {
			return
		}
		toasts.Info("Your session ended. Sign in again to continue.")
		settle(signedOut, Profile{}, "")
	})
}

func signOut() {
	api.Do("DELETE", "/session", nil, func(err error) {
		if err != nil && !client.IsStatus(err, 401) {
			toasts.Error("Could not sign out: " + err.Error())
			return
		}
		if auth.Get() == signedIn {
			settle(signedOut, Profile{}, "/login") // do not come back to the page that was open
		}
	})
}

// safeNext accepts only a path of this application as the place to go
// after signing in, so a crafted link cannot send the user elsewhere.
func safeNext(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/login") ||
		strings.ContainsAny(next, "\\\r\n") {
		return "/"
	}
	return next
}

func loginPage(next string) ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		form := ui.NewForm()
		email := ui.NewField(form, "email", "",
			ui.Required[string]("Enter your e-mail address"), ui.Email("This does not look like an e-mail address"))
		password := ui.NewField(form, "password", "", ui.Required[string]("Enter your password"))

		var cancel func()
		ctx.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
		send := func(done func(error)) {
			cancel = client.Send(api, "POST", "/session", credentials{email.Get(), password.Get()},
				func(p Profile, err error) {
					cancel = nil
					password.Init("") // the password does not outlive the request
					done(err)
					if err == nil {
						settle(signedIn, p, safeNext(next))
					}
				})
		}

		return ui.BoxAs("main",
			ui.VBox(
				ui.HBox(brandMark(), ui.Heading("Sopro Reference").Level(1)).Gap(12).Align(ui.AlignCenter),
				ui.Card(form.View(send,
					ui.Input(email).Label("E-mail").Type("email").Required().
						Attr("autocomplete", "username").Attr(testID("login-email")),
					ui.Input(password).Label("Password").Type("password").Required().
						Attr("autocomplete", "current-password").Attr(testID("login-password")),
					ui.HBox(
						ui.SubmitButton(form, "Sign in").Attr(testID("login-submit")),
						core.If(form.Submitting(), ui.Spinner("Signing in").Size(ui.Small), nil),
					).Gap(8).Align(ui.AlignCenter),
				).Attr(testID("login-form"))),
				ui.Text("Demo account: ana@example.com, password sopro-demo.").Muted(),
			).Gap(20).Width(ui.Pct(100)).MaxWidth(ui.Px(400)),
		).Class("sopro-v").Align(ui.AlignCenter).Justify(ui.JustifyCenter).MinHeight(ui.VH(100)).Padding(16).
			ID("sopro-main").Attr("tabindex", "-1")
	})
}
