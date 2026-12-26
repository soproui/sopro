package reactive

import (
	"slices"
	"testing"
)

// Subscribing and canceling while the subscribers are being told: the ones
// there when it began are told, in the order they came, except the ones
// canceled before their turn; the ones that come during it wait for the next.
func TestSubscribersChangeDuringNotification(t *testing.T) {
	s := NewSignal(0)
	var told []string
	var cancelB, cancelD func()
	s.Subscribe(func() {
		told = append(told, "a")
		cancelB()
		if cancelD == nil {
			cancelD = s.Subscribe(func() { told = append(told, "d") })
		}
	})
	cancelB = s.Subscribe(func() { told = append(told, "b") })
	s.Subscribe(func() { told = append(told, "c") })

	s.Set(1)
	if want := []string{"a", "c"}; !slices.Equal(told, want) {
		t.Fatalf("first change: told %v, want %v", told, want)
	}
	if s.Observers() != 3 {
		t.Fatalf("observers = %d, want 3", s.Observers())
	}
	told = nil
	s.Set(2)
	if want := []string{"a", "c", "d"}; !slices.Equal(told, want) {
		t.Fatalf("second change: told %v, want %v", told, want)
	}
	cancelB() // twice is safe
	if s.Observers() != 3 {
		t.Fatalf("observers after canceling twice = %d", s.Observers())
	}
}

// A subscriber that sets the signal again starts a notification inside the
// first, and one that cancels itself there must not be swept under either.
func TestSubscriberSetsItsOwnSignal(t *testing.T) {
	s := NewSignal(0)
	var seen []int
	var cancels []func()
	for i := 0; i < 4; i++ {
		var cancel func()
		cancel = s.Subscribe(func() {
			seen = append(seen, s.Get())
			if s.Get() == 1 {
				s.Set(2)
				cancel()
			}
		})
		cancels = append(cancels, cancel)
	}
	witness := 0
	s.Subscribe(func() { witness++ })
	s.Set(1)
	// The first is told of 1 and sets 2, of which all four are told at once;
	// the three after it then take their turn of the first round, and see 2.
	if want := []int{1, 2, 2, 2, 2, 2, 2, 2}; !slices.Equal(seen, want) {
		t.Fatalf("seen %v, want %v", seen, want)
	}
	if s.Observers() != 4 || witness != 2 {
		t.Fatalf("observers = %d (want 4), the last one was told %d times (want 2)", s.Observers(), witness)
	}
	for _, c := range cancels {
		c()
	}
	if s.Observers() != 1 {
		t.Fatalf("observers = %d, want 1", s.Observers())
	}
}

// A panic in a subscriber leaves the list usable.
func TestSubscriberPanics(t *testing.T) {
	s := NewSignal(0)
	cancel := s.Subscribe(func() { panic("boom") })
	func() {
		defer func() { _ = recover() }()
		s.Set(1)
	}()
	cancel()
	told := 0
	s.Subscribe(func() { told++ })
	s.Set(2)
	if told != 1 || s.Observers() != 1 || s.subs.notifying != 0 || batchDepth != 0 {
		t.Fatalf("told %d, observers %d, notifying %d, batch %d", told, s.Observers(), s.subs.notifying, batchDepth)
	}
}

// Canceled subscribers are let go: the list does not keep more than twice
// what is alive, and nothing when nobody is left.
func TestSubscribersAreSwept(t *testing.T) {
	s := NewSignal(0)
	cancels := make([]func(), 1000)
	for i := range cancels {
		cancels[i] = s.Subscribe(func() {})
	}
	for i, c := range cancels {
		c()
		if alive := len(cancels) - i - 1; s.Observers() != alive || len(s.subs.list) > 2*alive {
			t.Fatalf("after %d cancels: %d observers, a list of %d", i+1, s.Observers(), len(s.subs.list))
		}
	}
	if s.subs.list != nil {
		t.Fatal("an empty list must be released")
	}
}

// The cost of many subscribers on one signal is in proportion to them. With
// a list copied on every change, ten thousand of them allocated 850 MB.
func TestManySubscribersCostInProportion(t *testing.T) {
	const n = 10_000
	perSubscriber := testing.AllocsPerRun(5, func() {
		s := NewSignal(0)
		cancels := make([]func(), n)
		for i := range cancels {
			cancels[i] = s.Subscribe(func() {})
		}
		s.Set(1)
		for i := len(cancels) - 1; i >= 0; i-- { // as a scope disposes: the last first
			cancels[i]()
		}
	}) / n
	if perSubscriber > 4 {
		t.Fatalf("%.1f allocations per subscriber", perSubscriber)
	}
}

func BenchmarkSubscribe10k(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		s := NewSignal(0)
		cancels := make([]func(), 10_000)
		for j := range cancels {
			cancels[j] = s.Subscribe(func() {})
		}
		for _, c := range cancels {
			c()
		}
	}
}
