package ui

import (
	"math"
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// ColorPickerEl is a color picker.
type ColorPickerEl struct {
	value    *reactive.Signal[string]
	label    string
	swatches []string
	classes  []string
}

// ColorPicker chooses a color: an area for how light and how vivid it is, a
// bar for its hue, a field for its code and, when given, colors to pick with
// one click. The color is a signal that holds it as #rrggbb, and follows
// every movement, so what is painted with it changes while one chooses.
//
//	brand := reactive.NewSignal("#0f766e")
//	ui.ColorPicker(brand).Label("Brand color").Swatches("#0f766e", "#1d4ed8", "#b91c1c")
//
// It is a panel; put it in a Popover to open it from a button.
func ColorPicker(value *reactive.Signal[string]) *ColorPickerEl {
	return &ColorPickerEl{value: value}
}

// Label names the picker for assistive technology.
func (p *ColorPickerEl) Label(text string) *ColorPickerEl { p.label = text; return p }

// Swatches offers colors to pick with one click, each as #rrggbb.
func (p *ColorPickerEl) Swatches(colors ...string) *ColorPickerEl {
	p.swatches = colors
	return p
}

// Class adds CSS classes to the picker.
func (p *ColorPickerEl) Class(names ...string) *ColorPickerEl {
	p.classes = append(p.classes, names...)
	return p
}

// Mount implements Component.
//
//go:noinline
func (p *ColorPickerEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	// The hue and how vivid a color is are kept beside the color itself: a
	// gray has no hue, and black is not vivid, yet the bar and the mark must
	// stay where the user left them.
	hue := reactive.NewSignal(0)
	vivid := reactive.NewSignal(0)
	light := reactive.NewSignal(0)
	written := ""
	read := func() {
		c := p.value.Get()
		if c == written {
			return
		}
		if r, g, b, ok := ParseColor(c); ok {
			h, s, v := toHSV(r, g, b)
			if s > 0 && v > 0 {
				hue.Set(h)
			}
			if v > 0 {
				vivid.Set(s)
			}
			light.Set(v)
		}
	}
	read()
	reactive.NewEffect(sc, read, p.value)
	write := func() {
		written = FormatColor(fromHSV(hue.Get(), vivid.Get(), light.Get()))
		p.value.Set(written)
	}
	clamp := func(v, hi int) int {
		if v < 0 {
			return 0
		}
		if v > hi {
			return hi
		}
		return v
	}

	var area html.Ref
	var release []func()
	stop := func() {
		for _, r := range release {
			r()
		}
		release = nil
	}
	ctx.OnCleanup(stop)
	at := func(e dom.Event) {
		n, ok := area.Node()
		if !ok {
			return
		}
		x, y := e.Point()
		left, top, width, height := n.Box()
		if width <= 0 || height <= 0 {
			return
		}
		reactive.Batch(func() {
			vivid.Set(clamp((x-left)*100/width, 100))
			light.Set(100 - clamp((y-top)*100/height, 100))
		})
		write()
	}
	percent := func(v reactive.Value[int]) *reactive.Computed[string] {
		return reactive.NewComputed(sc, func() string { return strconv.Itoa(v.Get()) }, v)
	}
	shade := html.Div(html.Span().Class("sopro-color-mark")).Class("sopro-color-area").Ref(&area).
		Attr("role", "slider").Attr("tabindex", "0").Attr("aria-label", locale.ColorShade).
		BindAttr("aria-valuetext", reactive.NewComputed(sc, func() string {
			return strconv.Itoa(vivid.Get()) + "%, " + strconv.Itoa(light.Get()) + "%"
		}, vivid, light)).
		BindAttr("aria-valuenow", percent(vivid)).
		BindStyle("--hue", percent(hue)).
		BindStyle("--x", percent(vivid)).
		BindStyle("--y", percent(light)).
		On("pointerdown", func(e dom.Event) {
			stop()
			at(e)
			doc := dom.Root()
			release = []func(){
				doc.On("pointermove", at),
				doc.On("pointerup", func(dom.Event) { stop() }),
				doc.On("pointercancel", func(dom.Event) { stop() }),
			}
			if n, ok := area.Node(); ok {
				n.Focus()
			}
			e.PreventDefault() // no text selection while dragging
		}).
		On("keydown", func(e dom.Event) {
			step := 1
			if e.ShiftKey() {
				step = 10
			}
			switch e.Key() {
			case "ArrowRight":
				vivid.Set(clamp(vivid.Get()+step, 100))
			case "ArrowLeft":
				vivid.Set(clamp(vivid.Get()-step, 100))
			case "ArrowUp":
				light.Set(clamp(light.Get()+step, 100))
			case "ArrowDown":
				light.Set(clamp(light.Get()-step, 100))
			default:
				return
			}
			e.PreventDefault()
			write()
		})

	bar := html.Input("range").Class("sopro-color-hue").
		Attr("min", "0").Attr("max", "359").Attr("aria-label", locale.ColorHue).
		BindProp("value", percent(hue)).
		On("input", func(e dom.Event) {
			if h, err := strconv.Atoi(e.Value()); err == nil {
				hue.Set(clamp(h, 359))
				write()
			}
		})

	// The field shows the color, and takes one when what was typed is one.
	code := html.Input("text").Class("sopro-input", "sopro-color-code").
		Attr("aria-label", locale.ColorCode).Attr("spellcheck", "false").
		Attr("autocomplete", "off").Attr("maxlength", "7").
		BindProp("value", p.value).
		On("change", func(e dom.Event) {
			if r, g, b, ok := ParseColor(e.Value()); ok {
				p.value.Set(FormatColor(r, g, b))
			}
		})
	sample := html.Span().Class("sopro-color-sample").Attr("aria-hidden", "true").
		BindStyle("background-color", p.value)

	el := html.Div(shade, bar, html.Div(sample, code).Class("sopro-color-row")).
		Class("sopro-color").Class(p.classes...).Attr("role", "group")
	if p.label != "" {
		el.Attr("aria-label", p.label)
	}
	if len(p.swatches) > 0 {
		list := html.Div().Class("sopro-color-swatches")
		for _, c := range p.swatches {
			c := strings.ToLower(c)
			list.Add(html.Button().Class("sopro-color-swatch").Attr("type", "button").
				Attr("aria-label", c).Style("background-color", c).
				BindAttr("aria-pressed", reactive.NewComputed(sc, func() string {
					return strconv.FormatBool(strings.EqualFold(p.value.Get(), c))
				}, p.value)).
				OnClick(func() { p.value.Set(c) }))
		}
		el.Add(list)
	}
	return el.Mount(ctx)
}

// ParseColor reads a color written as #rrggbb or #rgb, with or without the
// sign, into its red, green and blue, each from 0 to 255.
func ParseColor(text string) (r, g, b int, ok bool) {
	text = strings.TrimPrefix(strings.TrimSpace(text), "#")
	if len(text) == 3 {
		text = string([]byte{text[0], text[0], text[1], text[1], text[2], text[2]})
	}
	if len(text) != 6 {
		return 0, 0, 0, false
	}
	n, err := strconv.ParseUint(text, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return int(n >> 16), int(n >> 8 & 0xff), int(n & 0xff), true
}

// FormatColor writes a color as #rrggbb.
func FormatColor(r, g, b int) string {
	const digits = "0123456789abcdef"
	out := []byte{'#', 0, 0, 0, 0, 0, 0}
	for i, v := range [3]int{r, g, b} {
		out[1+2*i], out[2+2*i] = digits[v>>4&0xf], digits[v&0xf]
	}
	return string(out)
}

// ReadableOn returns the text color to use over a background, black or
// white: the one that contrasts more with it.
func ReadableOn(background string) string {
	r, g, b, ok := ParseColor(background)
	if !ok {
		return "#000000"
	}
	// The contrast of white against the color is higher than that of black
	// when its relative luminance is below about 0.18.
	if colorLuminance(r, g, b) < 0.179 {
		return "#ffffff"
	}
	return "#000000"
}

func colorLuminance(r, g, b int) float64 {
	return 0.2126*colorLinear(r) + 0.7152*colorLinear(g) + 0.0722*colorLinear(b)
}

// colorLinear undoes the curve of sRGB.
func colorLinear(v int) float64 {
	c := float64(v) / 255
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// toHSV returns the hue of a color, from 0 to 359, and how vivid and how
// light it is, each from 0 to 100.
func toHSV(r, g, b int) (h, s, v int) {
	hi, lo := max(r, g, b), min(r, g, b)
	d := hi - lo
	v = (hi*100 + 127) / 255
	if hi > 0 {
		s = (d*100 + hi/2) / hi
	}
	if d == 0 {
		return 0, s, v
	}
	switch hi {
	case r:
		h = 60 * (g - b) / d
	case g:
		h = 120 + 60*(b-r)/d
	default:
		h = 240 + 60*(r-g)/d
	}
	return (h + 360) % 360, s, v
}

// fromHSV is the color with a hue, from 0 to 359, that is s vivid and v
// light, each from 0 to 100.
func fromHSV(h, s, v int) (r, g, b int) {
	hi := v * 255                      // times 100
	d := hi * s / 100                  // the distance between the highest and the lowest
	x := d * (60 - abs(h%120-60)) / 60 // how far the middle one is above the lowest
	lo := hi - d
	var r1, g1, b1 int
	switch h / 60 % 6 {
	case 0:
		r1, g1, b1 = d, x, 0
	case 1:
		r1, g1, b1 = x, d, 0
	case 2:
		r1, g1, b1 = 0, d, x
	case 3:
		r1, g1, b1 = 0, x, d
	case 4:
		r1, g1, b1 = x, 0, d
	default:
		r1, g1, b1 = d, 0, x
	}
	return (r1 + lo + 50) / 100, (g1 + lo + 50) / 100, (b1 + lo + 50) / 100
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
