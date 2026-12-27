package core_test

import (
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

type mountedNode struct{ n dom.Node }

func (m mountedNode) Mount(*core.Context) dom.Node { return m.n }

func TestHardeningUnmountPanicsWhenCleanupUpdatesSiblingSwitchSignal(t *testing.T) {
	dom.Reset()
	root := dom.El("main")
	dom.Body().AppendChild(root)

	show := reactive.NewSignal(true)
	comp := core.Func(func(ctx *core.Context) core.Component {
		frag := dom.Fragment()
		frag.AppendChild(core.If(show, html.Span(html.Text("on")), html.Span(html.Text("off"))).Mount(ctx))
		ctx.OnCleanup(func() { show.Set(false) })
		return mountedNode{frag}
	})

	h := core.Mount(root, comp)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Unmount panicked when cleanup updated sibling Switch signal: %v", r)
		}
	}()
	h.Unmount()
}

func TestHardeningSwitchReentrantSetDuringInitialMountCorruptsDOM(t *testing.T) {
	dom.Reset()
	root := dom.El("main")
	dom.Body().AppendChild(root)

	state := reactive.NewSignal("a")
	h := core.Mount(root, core.Switch(state, func(v string) core.Component {
		if v == "a" {
			return core.Func(func(ctx *core.Context) core.Component {
				state.Set("b")
				return html.Span(html.Text("a"))
			})
		}
		return html.Span(html.Text(v))
	}))
	defer h.Unmount()

	if got := root.HTML(); got != "<main><span>b</span><!----></main>" {
		t.Fatalf("corrupted DOM after re-entrant Set during initial Mount: got %s", got)
	}
}

func TestHardeningForReentrantSetDuringInitialMountOrphansNodes(t *testing.T) {
	dom.Reset()
	root := dom.El("main")
	dom.Body().AppendChild(root)

	items := reactive.NewSignalFunc([]int{1}, nil)
	h := core.Mount(root, core.For(items, func(v int) int { return v }, func(v int) core.Component {
		if v == 1 {
			return core.Func(func(ctx *core.Context) core.Component {
				items.Set([]int{2})
				return html.Span(html.Text("1"))
			})
		}
		return html.Span(html.Text("2"))
	}))
	defer h.Unmount()

	if got := root.HTML(); got != "<main><span>2</span><!----></main>" {
		t.Fatalf("For DOM corrupted on re-entrant Set during initial Mount: got %s", got)
	}
}
