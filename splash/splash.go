// Package splash describes the screen an application shows while it loads:
// what `sopro build` writes into the page, before any WebAssembly runs.
//
// An application asks for one with a file named splash.json beside its main
// package, whose fields are those of Config:
//
//	{
//	  "variant": "circular",
//	  "title": "Acme Billing",
//	  "logo": "static/logo.svg",
//	  "accent": "#1d4ed8",
//	  "percent": true,
//	  "status": true
//	}
//
// The package is used by the build and by whatever wants to show the same
// screen, such as the playground of the tutor; an application does not
// import it. The screen is markup and a stylesheet: the script that starts
// the application tells it how the start is going, in attributes and in a
// custom property, which is also what a template of one's own reads.
package splash

import (
	"strconv"
	"strings"
)

// Variants.
const (
	Linear   = "linear"   // a bar that fills
	Circular = "circular" // a ring that closes
	Spinner  = "spinner"  // a ring that turns, with no measure
	Dots     = "dots"     // three dots, with no measure
	Minimal  = "minimal"  // a thin line at the top of the page
	Logo     = "logo"     // the logo and the title, with no indicator
	Terminal = "terminal" // a line of a terminal
)

// Variants lists the variants, the default first.
var Variants = []string{Linear, Circular, Spinner, Dots, Minimal, Logo, Terminal}

// Themes: which colors the screen takes when Colors and Dark give both.
const (
	Auto  = "auto" // those of the system of the reader
	Light = "light"
	Dark  = "dark"
)

// Themes lists the themes, the default first.
var Themes = []string{Auto, Light, Dark}

// Transitions: how the screen leaves when the application is on the page.
// None of them delays the application, which is already there and in use.
const (
	Fade  = "fade"
	Scale = "scale"
	Slide = "slide"
	None  = "none"
)

// Transitions lists the transitions, the default first.
var Transitions = []string{Fade, Scale, Slide, None}

// Colors are the colors of the screen, each a CSS color. An empty one is
// the default of the scheme.
type Colors struct {
	Background string `json:"background,omitempty"`
	Text       string `json:"text,omitempty"`
	Accent     string `json:"accent,omitempty"` // the indicator
	Track      string `json:"track,omitempty"`  // what the indicator fills
	Logo       string `json:"logo,omitempty"`   // an image for this scheme
}

// Texts are the words of the screen in one language. An empty one is the
// text Sopro has for that language.
type Texts struct {
	Loading     string `json:"loading,omitempty"`
	Starting    string `json:"starting,omitempty"`
	Failed      string `json:"failed,omitempty"`
	Unsupported string `json:"unsupported,omitempty"`
	Retry       string `json:"retry,omitempty"`
}

// Config is a splash screen.
type Config struct {
	// Variant is the indicator: one of Variants. Empty is Linear.
	Variant string `json:"variant,omitempty"`
	// Title and Subtitle are shown under the logo. They are not translated:
	// they are names.
	Title    string `json:"title,omitempty"`
	Subtitle string `json:"subtitle,omitempty"`
	// Logo is an image of the application, a path from where it is served
	// such as "static/logo.svg".
	Logo string `json:"logo,omitempty"`
	// Colors are those of the light scheme, and of both when Dark has none.
	Colors
	// Dark are the colors of the dark scheme.
	Dark Colors `json:"dark,omitempty"`
	// Theme is which of the two is used: one of Themes. Empty is Auto.
	Theme string `json:"theme,omitempty"`
	// Transition is how the screen leaves: one of Transitions. Empty is Fade.
	Transition string `json:"transition,omitempty"`
	// Percent shows how much arrived as a number, when it can be known.
	Percent bool `json:"percent,omitempty"`
	// Status shows what is going on in words: loading, starting.
	Status bool `json:"status,omitempty"`
	// LogoSize, IndicatorSize and Thickness are in pixels; zero is the
	// default of each (96, 72 and 4).
	LogoSize      int `json:"logoSize,omitempty"`
	IndicatorSize int `json:"indicatorSize,omitempty"`
	Thickness     int `json:"thickness,omitempty"`
	// Remember is the key of localStorage where the application keeps the
	// language its user chose, such as the Remember of i18n.Config: the
	// screen is in that language when there is one.
	Remember string `json:"remember,omitempty"`
	// Texts replaces words of the screen, by language ("en", "pt-BR").
	Texts map[string]Texts `json:"texts,omitempty"`
	// Template is the name of a file beside splash.json with markup that
	// takes the place of the logo, the titles and the indicator; Styles is
	// one with styles added after those of the screen. See Template in the
	// documentation for what the markup can hold.
	Template string `json:"template,omitempty"`
	Styles   string `json:"styles,omitempty"`
}

// Check reports what is wrong in a configuration, in words for whoever
// wrote it, or "" when nothing is.
func (c Config) Check() string {
	switch {
	case c.Variant != "" && !has(Variants, c.Variant):
		return "variant " + strconv.Quote(c.Variant) + " is not one of " + strings.Join(Variants, ", ")
	case c.Theme != "" && !has(Themes, c.Theme):
		return "theme " + strconv.Quote(c.Theme) + " is not one of " + strings.Join(Themes, ", ")
	case c.Transition != "" && !has(Transitions, c.Transition):
		return "transition " + strconv.Quote(c.Transition) + " is not one of " + strings.Join(Transitions, ", ")
	case c.LogoSize < 0 || c.IndicatorSize < 0 || c.Thickness < 0:
		return "a size cannot be negative"
	}
	for _, v := range []string{c.Background, c.Text, c.Accent, c.Track, c.Dark.Background, c.Dark.Text, c.Dark.Accent, c.Dark.Track} {
		if !safeValue(v) {
			return "color " + strconv.Quote(v) + " has characters a color does not have"
		}
	}
	return ""
}

func has(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// safeValue reports whether v can be written as the value of a custom
// property without ending the declaration it is in.
func safeValue(v string) bool { return !strings.ContainsAny(v, ";{}<>\\\"'\n\r") }

func (c Config) variant() string {
	if c.Variant == "" {
		return Linear
	}
	return c.Variant
}

// Node is a piece of the markup of the screen: an element with attributes,
// in order, and what is inside it; or a text; or, for a template, markup
// written as it is.
type Node struct {
	Tag      string
	Attrs    [][2]string
	Text     string
	Children []Node
	Raw      string
}

// Nodes returns the markup of the screen, given the address its files are
// under ("/", or "/docs/" for an application served from there) and the
// markup of a template when the configuration names one.
//
// The element at the top has data-sopro-splash, and inside it:
// data-sopro-bar marks the progress bar, data-sopro-percent and
// data-sopro-status the texts the start fills in, and data-sopro-retry the
// button shown when it fails.
func (c Config) Nodes(prefix, template string) Node {
	root := Node{Tag: "div", Attrs: [][2]string{
		{"class", "sopro-splash sopro-splash--" + c.variant()},
		{"data-sopro-splash", ""},
		{"data-state", "loading"},
		{"role", "status"},
	}}
	if c.Remember != "" {
		root.Attrs = append(root.Attrs, [2]string{"data-remember", c.Remember})
	}
	if t := c.texts(); t != "" {
		root.Attrs = append(root.Attrs, [2]string{"data-texts", t})
	}
	add := func(n Node) { root.Children = append(root.Children, n) }
	el := func(tag, class string, attrs ...[2]string) Node {
		return Node{Tag: tag, Attrs: append([][2]string{{"class", class}}, attrs...)}
	}
	if template != "" {
		add(Node{Raw: template})
	} else {
		logo := func(src, class string) {
			if src != "" {
				add(el("img", "sopro-splash-logo"+class, [2]string{"src", prefix + strings.TrimPrefix(src, "/")}, [2]string{"alt", ""}))
			}
		}
		if c.Dark.Logo != "" && c.Logo != "" {
			logo(c.Logo, " sopro-splash-logo--light")
			logo(c.Dark.Logo, " sopro-splash-logo--dark")
		} else {
			logo(c.Logo, "")
		}
		if c.Title != "" {
			n := el("p", "sopro-splash-title")
			n.Text = c.Title
			add(n)
		}
		if c.Subtitle != "" {
			n := el("p", "sopro-splash-subtitle")
			n.Text = c.Subtitle
			add(n)
		}
		if v := c.variant(); v != Logo {
			bar := el("div", "sopro-splash-indicator", [2]string{"role", "progressbar"}, [2]string{"data-sopro-bar", ""})
			bar.Children = []Node{{Tag: "span"}}
			add(bar)
		}
		if c.Percent {
			add(el("p", "sopro-splash-percent", [2]string{"data-sopro-percent", ""}, [2]string{"aria-hidden", "true"}))
		}
	}
	// What is going on is always in the page, for who cannot see the
	// indicator; Status only decides whether it is also shown.
	status := "sopro-splash-status"
	if !c.Status && template == "" && c.variant() != Terminal {
		status += " sopro-splash-quiet"
	}
	add(el("p", status, [2]string{"data-sopro-status", ""}))
	add(el("button", "sopro-splash-retry", [2]string{"type", "button"}, [2]string{"data-sopro-retry", ""}, [2]string{"hidden", ""}))
	return root
}

// HTML returns the markup of the screen as text. See Nodes.
func (c Config) HTML(prefix, template string) string {
	var b strings.Builder
	write(&b, c.Nodes(prefix, template))
	return b.String()
}

func write(b *strings.Builder, n Node) {
	if n.Raw != "" {
		b.WriteString(n.Raw)
		return
	}
	if n.Tag == "" {
		b.WriteString(escape(n.Text, false))
		return
	}
	b.WriteString("<" + n.Tag)
	for _, a := range n.Attrs {
		b.WriteString(" " + a[0])
		if a[1] != "" {
			b.WriteString(`="` + escape(a[1], true) + `"`)
		}
	}
	b.WriteString(">")
	if n.Tag == "img" {
		return
	}
	b.WriteString(escape(n.Text, false))
	for _, child := range n.Children {
		write(b, child)
	}
	b.WriteString("</" + n.Tag + ">")
}

func escape(s string, attr bool) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	if attr {
		s = strings.ReplaceAll(s, `"`, "&quot;")
	}
	return s
}

// texts returns the words the configuration replaces, as the JSON the
// script reads, with the languages in a stable order.
func (c Config) texts() string {
	var langs []string
	for lang := range c.Texts {
		langs = append(langs, lang)
	}
	for i := 1; i < len(langs); i++ {
		for j := i; j > 0 && langs[j] < langs[j-1]; j-- {
			langs[j], langs[j-1] = langs[j-1], langs[j]
		}
	}
	var out []string
	for _, lang := range langs {
		t := c.Texts[lang]
		var pairs []string
		for _, p := range [][2]string{
			{"loading", t.Loading}, {"starting", t.Starting}, {"failed", t.Failed},
			{"unsupported", t.Unsupported}, {"retry", t.Retry},
		} {
			if p[1] != "" {
				pairs = append(pairs, quote(p[0])+":"+quote(p[1]))
			}
		}
		if len(pairs) > 0 {
			out = append(out, quote(lang)+":{"+strings.Join(pairs, ",")+"}")
		}
	}
	if len(out) == 0 {
		return ""
	}
	return "{" + strings.Join(out, ",") + "}"
}

// quote writes s as a JSON string.
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r < 0x20:
			b.WriteString(`\u00`)
			b.WriteByte("0123456789abcdef"[r>>4])
			b.WriteByte("0123456789abcdef"[r&0xf])
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// JSON returns the configuration as the text of a splash.json, with only
// the fields that are not the default.
func (c Config) JSON() string {
	var lines []string
	text := func(name, v string) {
		if v != "" {
			lines = append(lines, "  "+quote(name)+": "+quote(v))
		}
	}
	flag := func(name string, v bool) {
		if v {
			lines = append(lines, "  "+quote(name)+": true")
		}
	}
	number := func(name string, v int) {
		if v != 0 {
			lines = append(lines, "  "+quote(name)+": "+strconv.Itoa(v))
		}
	}
	text("variant", c.Variant)
	text("title", c.Title)
	text("subtitle", c.Subtitle)
	text("logo", c.Logo)
	text("background", c.Background)
	text("text", c.Text)
	text("accent", c.Accent)
	text("track", c.Track)
	var dark []string
	for _, p := range [][2]string{{"background", c.Dark.Background}, {"text", c.Dark.Text}, {"accent", c.Dark.Accent}, {"track", c.Dark.Track}, {"logo", c.Dark.Logo}} {
		if p[1] != "" {
			dark = append(dark, quote(p[0])+": "+quote(p[1]))
		}
	}
	if len(dark) > 0 {
		lines = append(lines, "  "+quote("dark")+": {"+strings.Join(dark, ", ")+"}")
	}
	text("theme", c.Theme)
	text("transition", c.Transition)
	flag("percent", c.Percent)
	flag("status", c.Status)
	number("logoSize", c.LogoSize)
	number("indicatorSize", c.IndicatorSize)
	number("thickness", c.Thickness)
	text("remember", c.Remember)
	if t := c.texts(); t != "" {
		lines = append(lines, "  "+quote("texts")+": "+t)
	}
	text("template", c.Template)
	text("styles", c.Styles)
	if len(lines) == 0 {
		return "{}\n"
	}
	return "{\n" + strings.Join(lines, ",\n") + "\n}\n"
}
