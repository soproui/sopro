package core

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

// el is a minimal element component for tests; the real ones live in html.
type el struct {
	tag      string
	id       string
	text     reactive.Value[string]
	onClick  func()
	children []Component
}

func (e el) Mount(ctx *Context) dom.Node {
	n := dom.El(e.tag)
	if e.id != "" {
		n.SetAttr("data-testid", e.id)
	}
	if e.text != nil {
		reactive.NewEffect(ctx.Scope(), func() { n.SetText(e.text.Get()) }, e.text)
	}
	if e.onClick != nil {
		ctx.OnCleanup(n.On("click", func(dom.Event) { e.onClick() }))
	}
	for _, c := range e.children {
		n.AppendChild(MountChild(ctx, c))
	}
	return n
}

func label(s string) Component { return el{tag: "span", text: reactive.NewSignal(s)} }

func mount(t *testing.T, c Component) (dom.Node, *Handle) {
	t.Helper()
	dom.Reset()
	root := dom.El("main")
	dom.Body().AppendChild(root)
	before := dom.LiveCallbacks()
	h := Mount(root, c)
	t.Cleanup(func() {
		h.Unmount()
		if got := root.HTML(); got != "<main></main>" {
			t.Errorf("after Unmount, root = %s", got)
		}
		if got := dom.LiveCallbacks(); got != before {
			t.Errorf("after Unmount, LiveCallbacks = %d, want %d", got, before)
		}
	})
	return root, h
}

func wantHTML(t *testing.T, n dom.Node, want string) {
	t.Helper()
	if got := n.HTML(); got != want {
		t.Fatalf("HTML mismatch\n got: %s\nwant: %s", got, want)
	}
}

func TestMountBindingAndUnmount(t *testing.T) {
	name := reactive.NewSignal("a")
	clicks := 0
	root, h := mount(t, el{tag: "div", children: []Component{
		el{tag: "b", text: name},
		el{tag: "button", id: "btn", onClick: func() { clicks++ }},
		nil,
	}})
	wantHTML(t, root, `<main><div><b>a</b><button data-testid="btn"></button></div></main>`)

	name.Set("<i>x</i>") // markup in data stays text
	wantHTML(t, root, `<main><div><b>&lt;i&gt;x&lt;/i&gt;</b><button data-testid="btn"></button></div></main>`)

	btn, _ := root.Find("btn")
	btn.Click()
	h.Unmount()
	h.Unmount()
	btn.Click()
	if clicks != 1 || name.Observers() != 0 {
		t.Fatalf("clicks = %d, observers = %d; want 1, 0", clicks, name.Observers())
	}
}

func TestFuncGivesEachInstanceItsOwnState(t *testing.T) {
	counter := Func(func(ctx *Context) Component {
		n := reactive.NewSignal(0)
		text := reactive.NewComputed(ctx.Scope(), func() string { return strconv.Itoa(n.Get()) }, n)
		return el{tag: "button", text: text, onClick: func() { n.Set(n.Get() + 1) }}
	})
	root, _ := mount(t, el{tag: "div", children: []Component{counter, counter}})
	root.ChildNodes()[0].ChildNodes()[0].Click()
	wantHTML(t, root, `<main><div><button>1</button><button>0</button></div></main>`)
}

func TestIf(t *testing.T) {
	on := reactive.NewSignal(true)
	text := reactive.NewSignal("yes")
	root, _ := mount(t, el{tag: "div", children: []Component{
		label("before"),
		If(on, el{tag: "b", text: text, onClick: func() {}}, label("no")),
		label("after"),
	}})
	const yes = `<main><div><span>before</span><b>yes</b><!----><span>after</span></div></main>`
	wantHTML(t, root, yes)
	base := dom.LiveCallbacks()

	on.Set(false)
	wantHTML(t, root, `<main><div><span>before</span><span>no</span><!----><span>after</span></div></main>`)
	if text.Observers() != 0 || dom.LiveCallbacks() != base-1 {
		t.Fatalf("hidden branch leaked: observers = %d, callbacks = %d", text.Observers(), dom.LiveCallbacks())
	}
	on.Set(true)
	wantHTML(t, root, yes)
}

func TestIfWithoutElseAndNested(t *testing.T) {
	outer, inner := reactive.NewSignal(false), reactive.NewSignal(true)
	root, _ := mount(t, If(outer, If(inner, label("in"), nil), nil))
	wantHTML(t, root, `<main><!----></main>`)
	outer.Set(true)
	wantHTML(t, root, `<main><span>in</span><!----><!----></main>`)
	inner.Set(false)
	wantHTML(t, root, `<main><!----><!----></main>`)
	inner.Set(true)
	outer.Set(false)
	wantHTML(t, root, `<main><!----></main>`)
	if inner.Observers() != 0 {
		t.Fatalf("inner If still subscribed: %d", inner.Observers())
	}
}

type row struct {
	ID   int
	Name string
}

func rowKey(r row) int { return r.ID }

func TestForKeyedReconciliation(t *testing.T) {
	list := reactive.NewSignalFunc([]row{{1, "a"}, {2, "b"}, {3, "c"}}, nil)
	renders := 0
	root, _ := mount(t, el{tag: "ul", children: []Component{
		For(list, rowKey, func(r row) Component {
			renders++
			return el{tag: "li", text: reactive.NewSignal(r.Name), onClick: func() {}}
		}),
	}})
	ul := root.ChildNodes()[0]
	wantHTML(t, ul, `<ul><li>a</li><li>b</li><li>c</li><!----></ul>`)
	a, b, c := ul.ChildNodes()[0], ul.ChildNodes()[1], ul.ChildNodes()[2]
	base := dom.LiveCallbacks()

	// Reorder: same nodes, no re-render.
	list.Set([]row{{3, "c"}, {1, "a"}, {2, "b"}})
	wantHTML(t, ul, `<ul><li>c</li><li>a</li><li>b</li><!----></ul>`)
	got := ul.ChildNodes()
	if !got[0].Equal(c) || !got[1].Equal(a) || !got[2].Equal(b) || renders != 3 {
		t.Fatalf("reorder did not preserve nodes (renders = %d)", renders)
	}

	// Insert in the middle, append and remove in one update.
	list.Set([]row{{3, "c"}, {4, "d"}, {2, "b"}, {5, "e"}})
	wantHTML(t, ul, `<ul><li>c</li><li>d</li><li>b</li><li>e</li><!----></ul>`)
	got = ul.ChildNodes()
	if !got[0].Equal(c) || !got[2].Equal(b) || renders != 5 {
		t.Fatalf("update did not preserve nodes (renders = %d)", renders)
	}
	if dom.LiveCallbacks() != base+1 {
		t.Fatalf("callbacks = %d, want %d", dom.LiveCallbacks(), base+1)
	}

	// Same key, new value: re-rendered in place; the others are untouched.
	list.Set([]row{{3, "c"}, {4, "D"}, {2, "b"}, {5, "e"}})
	wantHTML(t, ul, `<ul><li>c</li><li>D</li><li>b</li><li>e</li><!----></ul>`)
	got = ul.ChildNodes()
	if !got[0].Equal(c) || !got[2].Equal(b) || renders != 6 {
		t.Fatalf("value change re-rendered the wrong items (renders = %d)", renders)
	}

	list.Set(nil)
	wantHTML(t, ul, `<ul><!----></ul>`)
	if dom.LiveCallbacks() != base-3 {
		t.Fatalf("callbacks after clear = %d, want %d", dom.LiveCallbacks(), base-3)
	}
}

func TestForInsideIfCleansUp(t *testing.T) {
	on := reactive.NewSignal(true)
	list := reactive.NewSignalFunc([]row{{1, "a"}}, nil)
	root, _ := mount(t, If(on, For(list, rowKey, func(r row) Component { return label(r.Name) }), nil))
	list.Set([]row{{1, "a"}, {2, "b"}})
	wantHTML(t, root, `<main><span>a</span><span>b</span><!----><!----></main>`)
	on.Set(false)
	wantHTML(t, root, `<main><!----></main>`)
	if list.Observers() != 0 {
		t.Fatalf("For still subscribed after its branch was hidden: %d", list.Observers())
	}
}

func TestForLeavesOutARepeatedKey(t *testing.T) {
	dom.Reset()
	list := reactive.NewSignalFunc([]row{{1, "a"}, {1, "b"}, {2, "c"}}, nil)
	root, _ := mount(t, For(list, rowKey, func(r row) Component { return label(r.Name) }))
	wantHTML(t, root, `<main><span>a</span><span>c</span><!----></main>`)
	list.Set([]row{{2, "c"}, {1, "a"}, {2, "d"}})
	wantHTML(t, root, `<main><span>c</span><span>a</span><!----></main>`)
}

func TestProvideAndUse(t *testing.T) {
	theme := NewKey[string]("theme")
	other := NewKey[string]("other")
	show := Func(func(ctx *Context) Component {
		v, ok := Use(ctx, theme)
		if _, found := Use(ctx, other); found {
			t.Error("found a value under a key that was never provided")
		}
		return label(v + ":" + strconv.FormatBool(ok))
	})
	on := reactive.NewSignal(true)
	root, _ := mount(t, el{tag: "div", children: []Component{
		show,
		Provide(theme, "dark", el{tag: "p", children: []Component{
			show,
			Provide(theme, "light", If(on, show, nil)), // crosses a child context
		}}),
	}})
	wantHTML(t, root, `<main><div><span>:false</span><p><span>dark:true</span><span>light:true</span><!----></p></div></main>`)
}

func TestSwitch(t *testing.T) {
	page := reactive.NewSignal("a")
	renders := 0
	root, _ := mount(t, Switch(page, func(p string) Component {
		renders++
		if p == "none" {
			return nil
		}
		return label("page " + p)
	}))
	wantHTML(t, root, `<main><span>page a</span><!----></main>`)
	page.Set("b")
	wantHTML(t, root, `<main><span>page b</span><!----></main>`)
	page.Set("none")
	wantHTML(t, root, `<main><!----></main>`)
	if renders != 3 {
		t.Fatalf("renders = %d, want 3", renders)
	}
}

// probe records whether its node was attached to the document when OnMount ran.
type probe struct {
	name string
	log  *[]string
}

func (p probe) Mount(ctx *Context) dom.Node {
	n := dom.El("i")
	ctx.OnMount(func() {
		state := "detached"
		if dom.Body().Contains(n) {
			state = "attached"
		}
		*p.log = append(*p.log, p.name+":"+state)
	})
	return n
}

func TestOnMountRunsAfterAttachment(t *testing.T) {
	var log []string
	outer, inner := reactive.NewSignal(false), reactive.NewSignal(true)
	list := reactive.NewSignalFunc([]row{{1, "a"}}, nil)
	mount(t, el{tag: "div", children: []Component{
		probe{"static", &log},
		If(outer, el{tag: "p", children: []Component{
			If(inner, probe{"nested", &log}, nil),
		}}, nil),
		For(list, rowKey, func(r row) Component {
			return el{tag: "li", children: []Component{probe{"row" + r.Name, &log}}}
		}),
	}})
	outer.Set(true)
	list.Set([]row{{1, "a"}, {2, "b"}})

	// An instance unmounted before attachment never gets its OnMount.
	reactive.Batch(func() {
		outer.Set(false)
		inner.Set(false)
	})

	want := []string{"static:attached", "rowa:attached", "nested:attached", "rowb:attached"}
	if len(log) != len(want) {
		t.Fatalf("log = %v, want %v", log, want)
	}
	for i := range want {
		if log[i] != want[i] {
			t.Fatalf("log = %v, want %v", log, want)
		}
	}
}

func TestLongestIncreasing(t *testing.T) {
	for _, tt := range []struct {
		seq  []int
		want int
	}{
		{nil, 0}, {[]int{-1, -1}, 0}, {[]int{0, 1, 2, 3}, 4}, {[]int{3, 2, 1, 0}, 1},
		{[]int{0, 998, 2, 3, 4, 1, 999}, 5}, {[]int{-1, 0, -1, 1, 5, 2, -1, 3}, 4}, {[]int{2, 0, 1}, 2},
	} {
		in := longestIncreasing(tt.seq)
		n, last := 0, -1
		for i, keep := range in {
			if !keep {
				continue
			}
			if tt.seq[i] <= last {
				t.Errorf("%v: marked elements are not increasing: %v", tt.seq, in)
			}
			last = tt.seq[i]
			n++
		}
		if n != tt.want {
			t.Errorf("%v: kept %d, want %d (%v)", tt.seq, n, tt.want, in)
		}
	}
}

// Random edits must always leave the DOM in the order of the list, and
// items that survive must keep their node.
func TestForRandomEdits(t *testing.T) {
	dom.Reset()
	type item struct{ id, rev int }
	items := reactive.NewSignalFunc[[]item](nil, nil)
	h := Mount(dom.Body(), For(items, func(it item) int { return it.id }, func(it item) Component {
		return el{tag: "li", text: reactive.NewSignal(strconv.Itoa(it.id) + "." + strconv.Itoa(it.rev))}
	}))
	defer h.Unmount()

	rng := rand.New(rand.NewPCG(1, 2))
	var list []item
	nextID := 0
	nodes := map[item]dom.Node{}
	for step := range 400 {
		switch op := rng.IntN(6); {
		case op == 0 || len(list) < 3: // insert a few
			for range 1 + rng.IntN(4) {
				at := rng.IntN(len(list) + 1)
				list = slices.Insert(list, at, item{nextID, 0})
				nextID++
			}
		case op == 1: // remove
			at := rng.IntN(len(list))
			list = slices.Delete(list, at, at+1)
		case op == 2: // swap
			a, b := rng.IntN(len(list)), rng.IntN(len(list))
			list[a], list[b] = list[b], list[a]
		case op == 3: // shuffle
			rng.Shuffle(len(list), func(a, b int) { list[a], list[b] = list[b], list[a] })
		case op == 4: // change a value in place
			list[rng.IntN(len(list))].rev++
		default: // move one to the front
			at := rng.IntN(len(list))
			it := list[at]
			list = slices.Insert(slices.Delete(list, at, at+1), 0, it)
		}
		items.Set(slices.Clone(list))

		var got []dom.Node
		for _, n := range dom.Body().ChildNodes() {
			if n.Tag() == "li" {
				got = append(got, n)
			}
		}
		if len(got) != len(list) {
			t.Fatalf("step %d: %d nodes for %d items", step, len(got), len(list))
		}
		now := map[item]dom.Node{}
		for i, it := range list {
			if want := strconv.Itoa(it.id) + "." + strconv.Itoa(it.rev); got[i].Text() != want {
				t.Fatalf("step %d: position %d shows %q, want %q", step, i, got[i].Text(), want)
			}
			if old, ok := nodes[it]; ok && !old.Equal(got[i]) {
				t.Fatalf("step %d: item %v lost its node", step, it)
			}
			now[it] = got[i]
		}
		nodes = now
	}
}
