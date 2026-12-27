package reactive_test

import (
	"testing"
	"time"

	"github.com/soproui/sopro/reactive"
)

func TestHardeningScopeDisposePanicCausesParentInfiniteLoop(t *testing.T) {
	parent := reactive.NewScope()
	child := parent.NewChild()
	child.OnCleanup(func() { panic("boom") })

	func() {
		defer func() { _ = recover() }()
		child.Dispose()
	}()

	done := make(chan struct{})
	go func() {
		parent.Dispose()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("parent.Dispose() hung in infinite loop after child cleanup panic")
	}
}

func TestHardeningNewEffectRunsOnDisposedScope(t *testing.T) {
	sc := reactive.NewScope()
	sc.Dispose()
	s := reactive.NewSignal(1)
	ran := 0
	reactive.NewEffect(sc, func() { ran++ }, s)
	if ran != 0 {
		t.Fatalf("NewEffect ran %d time(s) on already-disposed scope", ran)
	}
}

func TestHardeningBatchPanicFlushesInconsistentState(t *testing.T) {
	a, b := reactive.NewSignal(1), reactive.NewSignal(2)
	var seen [][2]int
	reactive.NewEffect(nil, func() {
		seen = append(seen, [2]int{a.Get(), b.Get()})
	}, a, b)

	func() {
		defer func() { _ = recover() }()
		reactive.Batch(func() {
			a.Set(10)
			panic("abort mid-batch")
		})
	}()

	if len(seen) > 1 {
		t.Fatalf("effect flushed during panic unwinding with partial batch state: %v", seen)
	}
}

// An effect never sees a value that is still to be calculated.
func TestHardeningEffectSeesOnlySettledValues(t *testing.T) {
	sc := reactive.NewScope()
	a := reactive.NewSignal(1)
	b := reactive.NewComputed(sc, func() int { return a.Get() * 2 }, a)
	c := reactive.NewComputed(sc, func() int { return b.Get() }, b)
	var seen [][2]int
	reactive.NewEffect(sc, func() { seen = append(seen, [2]int{a.Get(), c.Get()}) }, a, c)
	seen = nil
	a.Set(2)
	if len(seen) != 1 || seen[0] != [2]int{2, 4} {
		t.Fatalf("the effect saw %v, want only [2 4]", seen)
	}
}
