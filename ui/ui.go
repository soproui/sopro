// Package ui provides Sopro's layout containers and basic widgets.
//
// Everything here is built on the public html and core packages, so an
// application can build its own components the same way. The package needs
// the stylesheet in ui/styles, which `sopro build` adds automatically to
// applications that import ui.
package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
)

// Component is a piece of UI. It is the same type as core.Component.
type Component = core.Component

// Length is a CSS length, such as "16px" or "100vh".
type Length string

// Auto is the CSS keyword auto.
const Auto Length = "auto"

// Px returns a length in CSS pixels.
func Px(n int) Length { return Length(strconv.Itoa(n) + "px") }

// Pct returns a percentage of the containing block.
func Pct(n int) Length { return Length(strconv.Itoa(n) + "%") }

// VH returns a percentage of the viewport height.
func VH(n int) Length { return Length(strconv.Itoa(n) + "vh") }

// VW returns a percentage of the viewport width.
func VW(n int) Length { return Length(strconv.Itoa(n) + "vw") }

// Align positions children on the cross axis of a container.
type Align string

// Cross-axis alignments.
const (
	AlignStart    Align = "flex-start"
	AlignCenter   Align = "center"
	AlignEnd      Align = "flex-end"
	AlignStretch  Align = "stretch"
	AlignBaseline Align = "baseline"
)

// Justify distributes children on the main axis of a container.
type Justify string

// Main-axis distributions.
const (
	JustifyStart   Justify = "flex-start"
	JustifyCenter  Justify = "center"
	JustifyEnd     Justify = "flex-end"
	JustifyBetween Justify = "space-between"
	JustifyAround  Justify = "space-around"
	JustifyEvenly  Justify = "space-evenly"
)

// Overflow controls what happens to content that does not fit.
type Overflow string

// Overflow behaviors.
const (
	OverflowVisible Overflow = "visible"
	OverflowHidden  Overflow = "hidden"
	OverflowAuto    Overflow = "auto"
	OverflowScroll  Overflow = "scroll"
)

// Prop is a layout property that can vary by breakpoint. Create one with
// Gap, Padding, Columns or Span and pass it to Layout.SM, MD, LG or XL.
type Prop struct{ name, value string }

// Gap is the space between children, in pixels.
func Gap(px int) Prop { return Prop{"--_gap", strconv.Itoa(px) + "px"} }

// Padding is the inner spacing on all sides, in pixels.
func Padding(px int) Prop { return Prop{"--_pad", strconv.Itoa(px) + "px"} }

// Columns is the number of equal-width columns of a Grid.
func Columns(n int) Prop { return Prop{"--_cols", strconv.Itoa(n)} }

// Span is the number of grid columns a container occupies inside a Grid.
func Span(n int) Prop { return Prop{"--_span", strconv.Itoa(n)} }

// Layout is a layout container. Box, HBox, VBox, Grid and Spacer all return
// one, so every container accepts the same properties and any children.
type Layout struct{ el *html.Element }

func newBox(class string, children []Component) *Layout {
	return &Layout{html.Div(children...).Class("sopro-box", class)}
}

// BoxAs returns a generic container rendered with the given tag, such as
// "header", "main" or "section". Use it to build semantic containers that
// keep every Layout property.
func BoxAs(tag string, children ...Component) *Layout {
	l := newBox("", children)
	l.el.As(tag)
	return l
}

// As changes the tag the container is rendered with, for a stack or a row
// that is also a "section" or a "nav":
//
//	ui.VBox(...).Gap(16).As("section")
func (l *Layout) As(tag string) *Layout { l.el.As(tag); return l }

// Fragment returns several components as one, for what takes only one: a
// core.If, a cell. It has no box of its own: they are laid out as children
// of whatever holds it, with its spacing.
//
//	core.If(remote, ui.Fragment(ui.Input(host).Label("Host"), ui.Input(port).Label("Port")), nil)
func Fragment(children ...Component) Component {
	return html.Span(children...).Style("display", "contents")
}

// Box returns a generic block container.
func Box(children ...Component) *Layout { return newBox("", children) }

// HBox lays its children out in a row.
func HBox(children ...Component) *Layout { return newBox("sopro-h", children) }

// VBox lays its children out in a column.
func VBox(children ...Component) *Layout { return newBox("sopro-v", children) }

// Grid lays its children out in equal-width columns; see Columns and Span.
func Grid(children ...Component) *Layout { return newBox("sopro-grid", children) }

// Spacer takes up the free space of an HBox or VBox, pushing its siblings
// apart.
func Spacer() *Layout { return newBox("sopro-spacer", nil) }

// Mount implements Component.
//
//go:noinline
func (b *Layout) Mount(ctx *core.Context) dom.Node { return b.el.Mount(ctx) }

// Element returns the underlying element, as an escape hatch for anything
// Layout does not expose (events, bindings, ARIA attributes).
func (b *Layout) Element() *html.Element { return b.el }

func (b *Layout) set(suffix string, props []Prop) *Layout {
	for _, p := range props {
		b.el.Style(p.name+suffix, p.value)
	}
	return b
}

// Gap sets the space between children, in pixels.
func (b *Layout) Gap(px int) *Layout { return b.set("", []Prop{Gap(px)}) }

// Padding sets the inner spacing on all sides, in pixels.
func (b *Layout) Padding(px int) *Layout { return b.set("", []Prop{Padding(px)}) }

// Columns sets the number of columns of a Grid.
func (b *Layout) Columns(n int) *Layout { return b.set("", []Prop{Columns(n)}) }

// Span sets how many grid columns the box occupies inside a Grid.
func (b *Layout) Span(n int) *Layout { return b.set("", []Prop{Span(n)}) }

// Breakpoints are mobile-first: a value applies from its minimum width up,
// until a larger breakpoint overrides it. They are plain CSS media queries;
// no Go code runs when the window is resized.

// SM applies props from 640px of viewport width.
func (b *Layout) SM(props ...Prop) *Layout { return b.set("-sm", props) }

// MD applies props from 768px of viewport width.
func (b *Layout) MD(props ...Prop) *Layout { return b.set("-md", props) }

// LG applies props from 1024px of viewport width.
func (b *Layout) LG(props ...Prop) *Layout { return b.set("-lg", props) }

// XL applies props from 1280px of viewport width.
func (b *Layout) XL(props ...Prop) *Layout { return b.set("-xl", props) }

// Width sets the width.
func (b *Layout) Width(l Length) *Layout { return b.Style("width", string(l)) }

// Height sets the height.
func (b *Layout) Height(l Length) *Layout { return b.Style("height", string(l)) }

// MinWidth sets the minimum width.
func (b *Layout) MinWidth(l Length) *Layout { return b.Style("min-width", string(l)) }

// MaxWidth sets the maximum width.
func (b *Layout) MaxWidth(l Length) *Layout { return b.Style("max-width", string(l)) }

// MinHeight sets the minimum height.
func (b *Layout) MinHeight(l Length) *Layout { return b.Style("min-height", string(l)) }

// MaxHeight sets the maximum height.
func (b *Layout) MaxHeight(l Length) *Layout { return b.Style("max-height", string(l)) }

// Margin sets the outer spacing on all sides, in pixels.
func (b *Layout) Margin(px int) *Layout { return b.Style("margin", strconv.Itoa(px)+"px") }

// Grow sets how much of the free space the box takes inside an HBox or VBox.
func (b *Layout) Grow(factor int) *Layout { return b.Style("flex-grow", strconv.Itoa(factor)) }

// Shrink sets how much the box gives up when space is short.
func (b *Layout) Shrink(factor int) *Layout { return b.Style("flex-shrink", strconv.Itoa(factor)) }

// Align positions the children on the cross axis.
func (b *Layout) Align(a Align) *Layout { return b.Style("align-items", string(a)) }

// Justify distributes the children on the main axis.
func (b *Layout) Justify(j Justify) *Layout { return b.Style("justify-content", string(j)) }

// Wrap lets the children of an HBox or VBox flow onto more lines.
func (b *Layout) Wrap() *Layout { return b.Style("flex-wrap", "wrap") }

// Overflow sets what happens to content that does not fit.
func (b *Layout) Overflow(o Overflow) *Layout { return b.Style("overflow", string(o)) }

// Class adds CSS classes.
func (b *Layout) Class(names ...string) *Layout { b.el.Class(names...); return b }

// ID sets the id attribute.
func (b *Layout) ID(id string) *Layout { b.el.ID(id); return b }

// Attr sets an attribute.
func (b *Layout) Attr(name, value string) *Layout { b.el.Attr(name, value); return b }

// Style sets one inline style property: the escape hatch to arbitrary CSS.
func (b *Layout) Style(property, value string) *Layout { b.el.Style(property, value); return b }
