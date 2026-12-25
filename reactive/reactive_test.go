package reactive

import (
	"slices"
	"testing"
)

func TestSignalGetSetUpdate(t *testing.T) {
	s := NewSignal(1)
	s.Set(2)
	s.Update(func(v int) int { return v * 10 })
	if got := s.Get(); got != 20 {
		t.Fatalf("Get() = %d, want 20", got)
	}
}

func TestEffectRunsImmediatelyAndOnChange(t *testing.T) {
	s := NewSignal("a")
	var seen []string
	NewEffect(nil, func() { seen = append(seen, s.Get()) }, s)
	s.Set("b")
	s.Set("b") // equal value: no run
	s.Set("c")
	if want := []string{"a", "b", "c"}; !slices.Equal(seen, want) {
		t.Fatalf("seen = %v, want %v", seen, want)
	}
}

func TestSignalFuncEquality(t *testing.T) {
	runs := 0
	always := NewSignalFunc([]int{1}, nil)
	NewEffect(nil, func() { runs++ }, always)
	always.Set([]int{1})
	if runs != 2 {
		t.Fatalf("nil equal: runs = %d, want 2", runs)
	}

	runs = 0
	byLen := NewSignalFunc([]int{1}, func(a, b []int) bool { return len(a) == len(b) })
	NewEffect(nil, func() { runs++ }, byLen)
	byLen.Set([]int{9})
	byLen.Set([]int{9, 9})
	if runs != 2 {
		t.Fatalf("custom equal: runs = %d, want 2", runs)
	}
}

func TestBatchRunsEffectOnce(t *testing.T) {
	a, b := NewSignal(1), NewSignal(2)
	var sums []int
	NewEffect(nil, func() { sums = append(sums, a.Get()+b.Get()) }, a, b)
	Batch(func() {
		a.Set(10)
		Batch(func() { b.Set(20) })
		a.Set(100)
		if len(sums) != 1 {
			t.Fatalf("effect ran inside batch: %v", sums)
		}
	})
	if want := []int{3, 120}; !slices.Equal(sums, want) {
		t.Fatalf("sums = %v, want %v", sums, want)
	}
}

func TestEffectsRunInScheduleOrderAndChain(t *testing.T) {
	src := NewSignal(1)
	doubled := NewSignal(2)
	var log []string
	NewEffect(nil, func() { doubled.Set(src.Get() * 2); log = append(log, "derive") }, src)
	NewEffect(nil, func() { log = append(log, "render") }, doubled)
	log = nil
	src.Set(5)
	if want := []string{"derive", "render"}; !slices.Equal(log, want) {
		t.Fatalf("log = %v, want %v", log, want)
	}
	if doubled.Get() != 10 {
		t.Fatalf("doubled = %d, want 10", doubled.Get())
	}
}

func TestScopeDisposeReleasesEffects(t *testing.T) {
	s := NewSignal(0)
	sc := NewScope()
	runs := 0
	NewEffect(sc, func() { runs++ }, s)
	NewEffect(sc, func() { runs++ }, s)
	if s.Observers() != 2 {
		t.Fatalf("Observers() = %d, want 2", s.Observers())
	}
	sc.Dispose()
	sc.Dispose()
	if s.Observers() != 0 {
		t.Fatalf("Observers() after dispose = %d, want 0", s.Observers())
	}
	s.Set(1)
	if runs != 2 {
		t.Fatalf("runs = %d, want 2 (no run after dispose)", runs)
	}
	if !sc.Disposed() {
		t.Fatal("Disposed() = false")
	}
}

func TestScopeCleanupOrderAndLateRegistration(t *testing.T) {
	sc := NewScope()
	var order []int
	sc.OnCleanup(func() { order = append(order, 1) })
	sc.OnCleanup(func() { order = append(order, 2) })
	sc.Dispose()
	sc.OnCleanup(func() { order = append(order, 3) })
	if want := []int{2, 1, 3}; !slices.Equal(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

func TestEffectDisposedWhilePendingDoesNotRun(t *testing.T) {
	s := NewSignal(0)
	runs := 0
	e := NewEffect(nil, func() { runs++ }, s)
	Batch(func() {
		s.Set(1)
		e.Dispose()
	})
	if runs != 1 {
		t.Fatalf("runs = %d, want 1", runs)
	}
}

func TestCancelDuringNotification(t *testing.T) {
	s := NewSignal(0)
	var calls []string
	var cancelB func()
	s.Subscribe(func() { calls = append(calls, "a"); cancelB() })
	cancelB = s.Subscribe(func() { calls = append(calls, "b") })
	s.Subscribe(func() { calls = append(calls, "c") })
	s.Set(1)
	s.Set(2)
	if want := []string{"a", "c", "a", "c"}; !slices.Equal(calls, want) {
		t.Fatalf("calls = %v, want %v", calls, want)
	}
	if s.Observers() != 2 {
		t.Fatalf("Observers() = %d, want 2", s.Observers())
	}
}

func TestCyclePanicsAndSchedulerRecovers(t *testing.T) {
	s := NewSignal(0)
	e := NewEffect(nil, func() {
		if s.Get() >= 1000 {
			s.Set(s.Get() + 1)
		}
	}, s)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected a panic for a self-triggering effect")
			}
		}()
		s.Set(1000)
	}()
	e.Dispose()

	other := NewSignal(0)
	runs := 0
	NewEffect(nil, func() { runs++ }, other)
	other.Set(1)
	if runs != 2 {
		t.Fatalf("scheduler did not recover: runs = %d, want 2", runs)
	}
}

func BenchmarkSignalSetWithEffect(b *testing.B) {
	s := NewSignal(0)
	sink := 0
	NewEffect(nil, func() { sink = s.Get() }, s)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		s.Set(i + 1)
	}
	_ = sink
}

func TestComputed(t *testing.T) {
	a, b := NewSignal(1), NewSignal(2)
	sc := NewScope()
	calcs := 0
	sum := NewComputed(sc, func() int { calcs++; return a.Get() + b.Get() }, a, b)
	if sum.Get() != 3 || calcs != 1 {
		t.Fatalf("initial: sum = %d, calcs = %d; want 3, 1", sum.Get(), calcs)
	}
	var seen []int
	NewEffect(sc, func() { seen = append(seen, sum.Get()) }, sum)
	a.Set(10)
	Batch(func() { a.Set(5); b.Set(7) }) // 12: one recalculation
	Batch(func() { a.Set(6); b.Set(6) }) // still 12: dependents not notified
	if want := []int{3, 12}; !slices.Equal(seen, want) {
		t.Fatalf("seen = %v, want %v", seen, want)
	}
	if calcs != 4 {
		t.Fatalf("calcs = %d, want 4", calcs)
	}
	sc.Dispose()
	a.Set(100)
	if sum.Get() != 12 || a.Observers() != 0 || sum.Observers() != 0 {
		t.Fatalf("after dispose: sum = %d, observers = %d/%d", sum.Get(), a.Observers(), sum.Observers())
	}
}

func TestEffectOnSourceAndItsComputedRunsOnceWithFreshValues(t *testing.T) {
	n := NewSignal(1)
	double := NewComputed(nil, func() int { return n.Get() * 2 }, n)
	var seen [][2]int
	NewEffect(nil, func() { seen = append(seen, [2]int{n.Get(), double.Get()}) }, n, double)
	n.Set(4)
	if want := [][2]int{{1, 2}, {4, 8}}; !slices.Equal(seen, want) {
		t.Fatalf("seen = %v, want %v", seen, want)
	}
}

func TestChildScopes(t *testing.T) {
	root := NewScope()
	var order []string
	root.OnCleanup(func() { order = append(order, "root") })
	a, b, c := root.NewChild(), root.NewChild(), root.NewChild()
	a.OnCleanup(func() { order = append(order, "a") })
	b.OnCleanup(func() { order = append(order, "b") })
	c.OnCleanup(func() { order = append(order, "c") })
	grand := a.NewChild()
	grand.OnCleanup(func() { order = append(order, "grand") })

	b.Dispose() // detaches from root; must not run again later
	root.Dispose()
	if want := []string{"b", "c", "grand", "a", "root"}; !slices.Equal(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}

	late := root.NewChild()
	ran := false
	late.OnCleanup(func() { ran = true })
	if !late.Disposed() || !ran {
		t.Fatal("child of a disposed scope must be born disposed")
	}
}

func TestDisposedChildrenDoNotAccumulate(t *testing.T) {
	root := NewScope()
	for range 1000 {
		root.NewChild().Dispose()
	}
	if root.lastChild != nil {
		t.Fatal("disposed children are still linked to the parent")
	}
}
