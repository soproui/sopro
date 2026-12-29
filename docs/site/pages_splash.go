//go:build js && wasm

package main

import (
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/internal/highlight"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/splash"
	"github.com/soproui/sopro/ui"
)

// splashState is what the knobs of the playground say.
type splashState struct {
	variant, title, subtitle, accent, theme, transition, lang string
	logo, percent, status                                     bool
}

func (s splashState) config() splash.Config {
	c := splash.Config{
		Title: s.title, Subtitle: s.subtitle,
		Percent: s.percent, Status: s.status,
	}
	// What is the default is left out, as in a file written by hand.
	if s.variant != splash.Linear {
		c.Variant = s.variant
	}
	if s.theme != splash.Auto {
		c.Theme = s.theme
	}
	if s.transition != splash.Fade {
		c.Transition = s.transition
	}
	if s.logo {
		c.Logo = "static/logo.png"
		c.Dark.Logo = "static/logo-dark.png"
	}
	if _, _, _, ok := ui.ParseColor(s.accent); ok {
		c.Accent = s.accent
		c.Dark.Accent = s.accent
	}
	return c
}

// splashNode builds a piece of the markup of a splash as elements.
func splashNode(n splash.Node) core.Component {
	if n.Tag == "" {
		return html.Text(n.Text)
	}
	el := html.El(n.Tag)
	for _, a := range n.Attrs {
		el.Attr(a[0], a[1])
	}
	if n.Text != "" {
		el.Add(html.Text(n.Text))
	}
	for _, child := range n.Children {
		el.Add(splashNode(child))
	}
	return el
}

// The size of the application whose start the playground plays.
const splashBytes = 480000

// splashStage shows the splash of a configuration and plays the start of
// an application in it, with the function that shows the real one.
func splashStage(s splashState) ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		cfg := s.config()
		ctx.OnCleanup(dom.AdoptStyles(cfg.CSS()))
		var screen html.Ref
		playing := reactive.NewSignal("")
		cancel := func() {}
		ctx.OnCleanup(func() { cancel() })
		show := func(state string, loaded, total int, failure string) {
			if n, ok := screen.Node(); ok {
				n.BootPreview(state, loaded, total, failure, s.lang)
			}
		}
		// play is a start in steps: each is some bytes more, after a wait.
		// total is zero for a size that is not known, and failAt is the
		// step that fails, when one does.
		play := func(name string, wait, total, failAt int) func() {
			return func() {
				cancel()
				playing.Set(name)
				const steps = 12
				var step func(i int)
				step = func(i int) {
					switch {
					case i == failAt:
						show("failed", 0, total, "load")
						playing.Set("")
					case i < steps:
						show("loading", splashBytes*i/steps, total, "")
						cancel = dom.SetTimeout(wait, func() { step(i + 1) })
					case i == steps:
						show("starting", total, total, "")
						cancel = dom.SetTimeout(wait*2, func() { step(i + 1) })
					default:
						show("ready", total, total, "")
						playing.Set("")
					}
				}
				step(0)
			}
		}
		ctx.OnMount(func() { show("loading", 0, 0, "") })
		root := cfg.Nodes(strings.TrimSuffix(dom.Href("/static/x"), "static/x"), "")
		return ui.VBox(
			html.Div(
				html.Div(said("The application")).Class("doc-splash-app"),
				splashNode(root).(*html.Element).Ref(&screen),
			).Class("doc-splash-stage").Attr("data-testid", "splash-stage"),
			ui.HBox(
				button("A quick start").Size(ui.Small).OnClick(play("quick", 40, splashBytes, -1)),
				button("A slow connection").Size(ui.Small).OnClick(play("slow", 320, splashBytes, -1)),
				button("A size that is not known").Size(ui.Small).OnClick(play("unknown", 160, 0, -1)),
				button("A failure").Size(ui.Small).OnClick(play("failure", 160, splashBytes, 5)),
			).Gap(8).Wrap().Attr("data-testid", "splash-runs"),
			html.P(said("These starts are played here, with times that were chosen: nothing is being downloaded. The screen is shown by the same function that shows the real one.")).Class("doc-muted"),
		).Gap(10)
	})
}

func splashPage() ui.Component {
	k := newKnobs()
	variant := k.pick("Variant", splash.Variants...)
	title := k.text("Title", "Acme Billing")
	subtitle := k.text("Subtitle", "")
	accent := k.text("Accent", "")
	k.note("A color of CSS, such as #1d4ed8. Anything else is left out.")
	theme := k.pick("Theme", splash.Themes...)
	transition := k.pick("Transition", splash.Transitions...)
	lang := k.pick("Language", "en", "es", "pt-BR")
	k.note("The language of the reader: it is not in the file.")
	logo := k.flag("Logo", true)
	percent := k.flag("Percent", true)
	status := k.flag("Status", true)
	read := func() splashState {
		return splashState{
			variant.Get(), title.Get(), subtitle.Get(), strings.TrimSpace(accent.Get()),
			theme.Get(), transition.Get(), lang.Get(), logo.Get(), percent.Get(), status.Get(),
		}
	}
	play := core.Func(func(ctx *core.Context) ui.Component {
		state := reactive.NewComputed(ctx.Scope(), read, k.sources...)
		src := reactive.NewComputed(ctx.Scope(), func() string {
			return strings.TrimRight(state.Get().config().JSON(), "\n")
		}, state)
		panel := html.El("fieldset", html.El("legend", said("Properties"))).Class("doc-knobs")
		for _, c := range k.controls {
			panel.Add(c)
		}
		return ui.VBox(
			html.Div(
				panel,
				html.Div(core.Switch(state, splashStage)).Class("doc-demo", "doc-stage").Attr("data-testid", "splash-demo"),
			).Class("doc-play"),
			codeBox(highlight.JSON, "splash.json", core.Switch(src, func(code string) core.Component {
				return colored(highlight.JSON, code)
			}), src.Get),
		).Gap(8)
	})

	return page("Splash screen",
		"What an application shows while it loads, written into the page by the build: there before any WebAssembly, in the language of the reader, with the real progress of the download.",
		section("Asking for one",
			prose("An application has a splash screen when a file named `splash.json` is beside its main package. `sopro build` reads it, writes the screen into the page and its styles into a file of their own; `sopro dev` does the same. Without the file, nothing is written and nothing is paid for."),
			prose("The screen lasts as long as the application takes to arrive, and on your own machine that is too little to see. `sopro dev -load-time 4s` makes it arrive slowly, to look at the screen; a build has no such option."),
			codeFile("splash.json", `{
  "variant": "circular",
  "title": "Acme Billing",
  "logo": "static/logo.svg",
  "accent": "#1d4ed8",
  "dark": {"accent": "#7aa7ff", "logo": "static/logo-dark.svg"},
  "percent": true,
  "status": true,
  "remember": "acme-language"
}`),
			list(
				"The screen is in the first response of the server, so it is what the reader sees while the application travels. It leaves when the application is on the page, and not before: `core.Mount` is what says so.",
				"Nothing waits for the screen. An application that starts at once shows it for an instant, or not at all.",
				"The progress is that of the bytes of the application as they arrive, against the size the build wrote in the page. It is the same with and without compression on the way, and it is real when the file comes from a cache: it is just quick.",
				"The words are in the language of the reader before the application runs: the one it keeps under `remember`, then those the browser asks for, in English, Spanish and Portuguese. `texts` replaces them or adds a language.",
				"This tutor opens with one. Reload the page to see it; on a fast connection it is brief.",
			),
		),
		section("Playground",
			prose("The screen below is the one the build would write for the file under it. The buttons play a start of an application in it."),
			play,
		),
		section("When the start fails",
			prose("An application that does not arrive, arrives broken or stops before putting anything on the page leaves the reader with a sentence and a button, not with a blank page. This is so with and without a splash screen."),
			list(
				"The button tries once more, in the same page when nothing ran yet and with a reload otherwise. The page never tries again by itself.",
				"A browser without WebAssembly is told so, with no button: trying again would not help.",
				"The sentence is in the language of the reader, as the rest.",
			),
		),
		section("A screen of one's own",
			prose("The start of an application is told in the page, and a splash screen is anything that reads it. `template` names a file with the markup that takes the place of the logo, the titles and the indicator, and `styles` one with the styles; the script that starts the application stays the one of Sopro."),
			codeFile("splash.html", `<svg class="acme-ring" viewBox="0 0 40 40" role="progressbar" data-sopro-bar>
  <circle cx="20" cy="20" r="16" pathLength="100"/>
</svg>
<p><span data-sopro-percent></span> <span data-sopro-status></span></p>`),
			codeFile("splash.css", `.acme-ring circle {
  fill: none;
  stroke: var(--sopro-splash-accent);
  stroke-width: 4;
  /* A number from 0 to 1, set on the page while the size is known. */
  stroke-dasharray: calc(var(--sopro-load-progress, 0) * 100) 100;
}
/* data-progress is on the screen only while there is a measure. */
.sopro-splash:not([data-progress]) .acme-ring { animation: acme-turn 1s linear infinite; }
@keyframes acme-turn { to { transform: rotate(1turn); } }`),
			props("The start, as the page tells it",
				prop{"data-sopro-boot", "On the root of the page: `loading`, `starting`, `ready` or `failed`. A splash screen has the same in `data-state`."},
				prop{"--sopro-load-progress", "On the root of the page: how much of the application arrived, from 0 to 1. It is not set when that cannot be known."},
				prop{"data-progress", "On the splash screen: the same as a whole percentage, and absent when it cannot be known."},
				prop{"sopro:boot", "An event on the document at each change, with `state`, `loaded`, `total` and `error` in its detail."},
				prop{"data-sopro-bar", "In a template: the element told the value of a progress bar."},
				prop{"data-sopro-percent, data-sopro-status", "In a template: the elements given the percentage and what is going on, in words."},
				prop{"data-sopro-retry", "In a template: the button shown when the start fails. The screen always has one."},
			),
			note(ui.Info, "A template is markup and styles. The policy of the page forbids a script written in it and a style attribute, here as everywhere else."),
		),
		section("Properties",
			props("splash.json",
				prop{"variant", "The indicator: `linear`, `circular`, `spinner`, `dots`, `minimal`, `logo` or `terminal`. The spinner and the dots show no measure."},
				prop{"title, subtitle", "Names shown under the logo. They are not translated."},
				prop{"logo", "An image of the application, under `static/`."},
				prop{"background, text, accent, track", "The colors of the screen. The accent is the indicator and the track is what it fills."},
				prop{"dark", "The same colors, and a logo, for the dark scheme."},
				prop{"theme", "`auto` follows the system of the reader; `light` and `dark` do not."},
				prop{"transition", "How the screen leaves: `fade`, `scale`, `slide` or `none`. None of them is shown to a reader who asked for less motion, and none delays the application."},
				prop{"percent, status", "Show the percentage, when there is one, and what is going on, in words. The words are in the page for a screen reader either way."},
				prop{"logoSize, indicatorSize, thickness", "Sizes in pixels."},
				prop{"remember", "The key of `localStorage` where the application keeps the language its user chose."},
				prop{"texts", "Words of the screen by language: `loading`, `starting`, `failed`, `unsupported` and `retry`."},
				prop{"template, styles", "Files beside `splash.json` with markup and styles of one's own."},
				prop{"sopro build -splash none", "Builds without the screen, whatever the file says."},
			),
			prose("The colors and the sizes are also custom properties, which a stylesheet of the application can set: `--sopro-splash-background`, `--sopro-splash-text`, `--sopro-splash-accent`, `--sopro-splash-track`, `--sopro-splash-logo-size`, `--sopro-splash-indicator-size` and `--sopro-splash-thickness`."),
			note(ui.Info, "This is a screen of the page. The one a phone shows when an installed application opens, before any page exists, comes from the manifest of the application and is another thing."),
		),
	)
}
