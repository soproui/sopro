package ui

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
)

// Theme is a set of design token values. Tokens are CSS custom properties
// named --sopro-<token>; applying a theme only writes those properties, so
// the look changes at runtime without touching the WebAssembly binary. The
// same tokens can be set from any stylesheet instead.
type Theme struct{ vars []Prop }

// NewTheme returns an empty theme: every token keeps its default.
func NewTheme() *Theme { return &Theme{} }

// Set sets any token by name, without the --sopro- prefix, to a CSS value.
// The named methods below cover the common tokens.
func (t *Theme) Set(token, value string) *Theme {
	name := "--sopro-" + token
	for i := range t.vars {
		if t.vars[i].name == name {
			t.vars[i].value = value
			return t
		}
	}
	t.vars = append(t.vars, Prop{name, value})
	return t
}

// Unset takes a token out of the theme: its default is used again.
func (t *Theme) Unset(token string) *Theme {
	name := "--sopro-" + token
	for i := range t.vars {
		if t.vars[i].name == name {
			t.vars = append(t.vars[:i], t.vars[i+1:]...)
			break
		}
	}
	return t
}

// Get returns the value the theme sets for a token, if it sets one.
func (t *Theme) Get(token string) (string, bool) {
	for _, v := range t.vars {
		if v.name == "--sopro-"+token {
			return v.value, true
		}
	}
	return "", false
}

// FontWeights sets the weights used for emphasis: medium for labels and
// buttons, bold for headings and strong text.
func (t *Theme) FontWeights(medium, bold int) *Theme {
	return t.Set("font-weight-medium", strconv.Itoa(medium)).Set("font-weight-bold", strconv.Itoa(bold))
}

// Primary sets the brand color used by primary actions and active states.
// Its other shades follow it in the stylesheet: the one under the pointer,
// the pressed one, the tints of a selection and their border, and the color
// it has where it is text or a line. PrimaryText sets that last one apart.
func (t *Theme) Primary(color string) *Theme { return t.Set("primary", color) }

// PrimaryText sets the brand color where it is text or a line: links, the
// focus ring, the mark of the active item. Call it after Primary.
func (t *Theme) PrimaryText(color string) *Theme { return t.Set("primary-text", color) }

// PrimaryForeground sets the text color used on top of the primary color.
func (t *Theme) PrimaryForeground(color string) *Theme {
	return t.Set("primary-foreground", color)
}

// Background sets the page background.
func (t *Theme) Background(color string) *Theme { return t.Set("background", color) }

// Surface sets the background of cards, bars, menus and dialogs.
func (t *Theme) Surface(color string) *Theme { return t.Set("surface", color) }

// Foreground sets the main text color.
func (t *Theme) Foreground(color string) *Theme { return t.Set("foreground", color) }

// Muted sets the secondary text color.
func (t *Theme) Muted(color string) *Theme { return t.Set("muted", color) }

// Border sets the color of borders and dividers.
func (t *Theme) Border(color string) *Theme { return t.Set("border", color) }

// Danger sets the color of destructive actions and errors, as text and as
// the background of a destructive button.
func (t *Theme) Danger(color string) *Theme { return t.Set("danger", color) }

// Success sets the color of positive states.
func (t *Theme) Success(color string) *Theme { return t.Set("success", color) }

// Warning sets the color of cautionary states.
func (t *Theme) Warning(color string) *Theme { return t.Set("warning", color) }

// FontFamily sets the font stack.
//
// A font that is not in the device is declared in a stylesheet of the
// application, with @font-face, and named here.
func (t *Theme) FontFamily(family string) *Theme { return t.Set("font-family", family) }

// FontMono sets the font stack of code, logs and keys.
func (t *Theme) FontMono(family string) *Theme { return t.Set("font-mono", family) }

// FontSize sets the base font size, in pixels.
func (t *Theme) FontSize(px int) *Theme { return t.Set("font-size", strconv.Itoa(px)+"px") }

// BorderRadius sets the medium corner radius, in pixels. The small and large
// radii are derived from it.
func (t *Theme) BorderRadius(px int) *Theme { return t.Set("radius-md", strconv.Itoa(px)+"px") }

// BorderWidth sets the width of borders, in pixels.
func (t *Theme) BorderWidth(px int) *Theme { return t.Set("border-width", strconv.Itoa(px)+"px") }

// Density is how tightly controls are packed: the height of a control, its
// padding, the height of a row of data and the rhythm of a form follow it.
// The size of the text does not change.
type Density string

// Densities, by the height of a control of one line.
const (
	// AutoDensity leaves the choice to the device: controls of 36px where
	// the pointer is a mouse and of 44px where it is a finger, with the
	// same space between things. It is what an application gets when it
	// chooses nothing.
	AutoDensity Density = ""
	// Compact is 32px: screens of intensive work and auxiliary tools.
	Compact Density = "0.8889"
	// Standard is 36px: a desktop.
	Standard Density = "1"
	// Comfortable is 44px: touch.
	Comfortable Density = "1.2223"
	// Spacious is the name Comfortable had before v0.4.
	Spacious = Comfortable
)

// Density sets how tightly controls are packed, whatever the device. With
// AutoDensity the device decides again: a density the theme had is taken
// out of it, and its other tokens stay.
func (t *Theme) Density(d Density) *Theme {
	if d == AutoDensity {
		return t.Unset("density").Unset("control-base")
	}
	return t.Set("density", string(d)).Set("control-base", "36px")
}

// The names of the tokens SetTheme wrote. The names and not the theme: a
// theme may be changed and applied again, and what it no longer sets has
// to leave the document.
var applied []string

// SetTheme applies the theme to the whole document, replacing the one
// applied before. A nil theme restores every default. A theme that was
// changed is applied again by another call.
func SetTheme(t *Theme) {
	bothThemes, dressPart = nil, nil
	for _, part := range schemed {
		part.wrote = dress(part.node, nil, part.wrote)
	}
	schemed = nil
	writeTheme(t)
}

func writeTheme(t *Theme) {
	root := dom.Root()
	for _, name := range applied {
		root.SetStyle(name, "")
	}
	applied = applied[:0]
	if t != nil {
		for _, v := range t.vars {
			root.SetStyle(v.name, v.value)
			applied = append(applied, v.name)
		}
	}
}

// Scheme selects the light or dark set of color tokens.
type Scheme string

// Color schemes. System follows the operating system preference.
const (
	Light  Scheme = "light"
	Dark   Scheme = "dark"
	System Scheme = "system"
)

// SetScheme selects the color scheme of the whole document. The default is
// Light.
func SetScheme(s Scheme) {
	dom.Root().SetAttr("data-sopro-scheme", string(s))
	if bothThemes != nil {
		bothThemes()
	}
}

// bothThemes, set by SetThemes, writes the theme of the scheme in use.
var bothThemes func()

// followingSystem is whether SetThemes already listens to the system.
var followingSystem bool

// SetThemes applies one theme while the document is light and another while
// it is dark, and changes from one to the other with SetScheme and, in the
// System scheme, with the preference of the user. It is for the colors of a
// brand, which are rarely the same over white and over black. SetTheme takes
// its place, and a nil theme is the identity of Sopro.
//
// A part of the page with a Scheme of its own, as a sidebar that is always
// dark, gets the theme of that scheme too; what it sets with its own Theme
// wins. Call SetThemes before mounting the application.
//
// A color that is the one the document already has is not written, so that
// the shades that go with it stay as they are.
//
//	ui.SetThemes(ui.NewTheme().Primary("#0b5cad"), ui.NewTheme().Primary("#5aa9f5"))
func SetThemes(light, dark *Theme) {
	const query = "(prefers-color-scheme: dark)"
	of := func(s Scheme) *Theme {
		if s == Dark || s == System && dom.MatchMedia(query) {
			return dark
		}
		return light
	}
	bothThemes = func() {
		applied = dress(dom.Root(), of(Scheme(dom.Root().Attr("data-sopro-scheme"))), applied)
		for _, part := range schemed {
			part.wrote = dress(part.node, of(part.scheme), part.wrote)
		}
	}
	dressPart = func(ctx *core.Context, n dom.Node, s Scheme) {
		ctx.OnMount(func() { // its own theme has been written
			part := &schemedPart{node: n, scheme: s}
			part.wrote = dress(n, of(s), nil)
			schemed = append(schemed, part)
			ctx.OnCleanup(func() {
				for i, p := range schemed {
					if p == part {
						schemed = append(schemed[:i:i], schemed[i+1:]...)
						return
					}
				}
			})
		})
	}
	bothThemes()
	if !followingSystem {
		followingSystem = true
		dom.OnMediaChange(query, func(bool) {
			if bothThemes != nil {
				bothThemes()
			}
		})
	}
}

// schemedPart is a mounted element with a scheme of its own.
type schemedPart struct {
	node   dom.Node
	scheme Scheme
	wrote  []string
}

var schemed []*schemedPart

// dressPart, set by SetThemes, gives such an element the theme of its scheme.
var dressPart func(ctx *core.Context, n dom.Node, s Scheme)

// dress writes a theme on an element in the place of the tokens written
// before, and returns the names it wrote. What the element sets itself stays,
// and a value it already has is not written: the stylesheet derives shades
// from a color that is.
func dress(n dom.Node, t *Theme, wrote []string) []string {
	for _, name := range wrote {
		n.SetStyle(name, "")
	}
	wrote = wrote[:0]
	if t == nil {
		return wrote
	}
	var fresh []Prop
	for _, v := range t.vars {
		if n.Style(v.name) == "" && !sameColor(n.ComputedStyle(v.name), v.value) {
			fresh = append(fresh, v)
		}
	}
	for _, v := range fresh {
		n.SetStyle(v.name, v.value)
		wrote = append(wrote, v.name)
	}
	return wrote
}

// sameColor compares two values of a token: #FFF is #ffffff.
func sameColor(a, b string) bool {
	long := func(s string) string {
		s = Fold(strings.TrimSpace(s))
		if len(s) == 4 && s[0] == '#' {
			s = string([]byte{'#', s[1], s[1], s[2], s[2], s[3], s[3]})
		}
		return s
	}
	return long(a) == long(b)
}

// Theme applies a theme to this container and its descendants only.
func (l *Layout) Theme(t *Theme) *Layout {
	t.Apply(l.el)
	return l
}

// Apply gives the theme to an element and what is in it, for one that is not
// a Layout.
func (t *Theme) Apply(el *html.Element) {
	el.Class("sopro-theme")
	for _, v := range t.vars {
		if v.value != "" {
			el.Style(v.name, v.value)
		}
	}
}

// Scheme selects the color scheme of this container and its descendants. With
// SetThemes it has the colors of the theme of that scheme.
func (l *Layout) Scheme(s Scheme) *Layout {
	s.Apply(l.el)
	return l
}

// Apply gives the scheme to an element and what is in it, for one that is not
// a Layout.
func (s Scheme) Apply(el *html.Element) {
	el.Attr("data-sopro-scheme", string(s)).Use(func(ctx *core.Context, n dom.Node) {
		if dressPart != nil {
			dressPart(ctx, n, s)
		}
	})
}

// Breakpoint is the minimum viewport width, in pixels, of a responsive tier.
type Breakpoint int

// The breakpoints used by Layout.SM, MD, LG and XL.
const (
	SM Breakpoint = 640
	MD Breakpoint = 768
	LG Breakpoint = 1024
	XL Breakpoint = 1280
)

func (bp Breakpoint) name() string {
	switch bp {
	case SM:
		return "sm"
	case LG:
		return "lg"
	case XL:
		return "xl"
	}
	return "md"
}

// HideBelow hides the container, and takes it out of the tab order and of
// the accessibility tree, on viewports narrower than bp.
func (l *Layout) HideBelow(bp Breakpoint) *Layout { return l.Class("sopro-hide-below-" + bp.name()) }

// HideFrom hides the container on viewports of width bp and wider. With
// HideBelow on a sibling it swaps one arrangement for another in CSS,
// without code running on resize.
func (l *Layout) HideFrom(bp Breakpoint) *Layout { return l.Class("sopro-hide-from-" + bp.name()) }

// ViewportBelow reports whether the viewport is narrower than the breakpoint
// right now. It is meant for one-off decisions in event handlers; layout
// that follows the viewport belongs in the responsive properties.
func ViewportBelow(bp Breakpoint) bool { return dom.MatchMedia(MediaBelow(bp)) }

// MediaBelow returns the media query that matches viewports narrower than
// the breakpoint, the one ViewportBelow evaluates.
func MediaBelow(bp Breakpoint) string {
	return "(max-width: " + strconv.Itoa(int(bp)-1) + ".98px)"
}
