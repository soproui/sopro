package network_test

import (
	"testing"
	"time"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/network"
	"github.com/soproui/sopro/reactive"
)

func TestHardeningWatchNilScopePanics(t *testing.T) {
	dom.Reset()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Watch(nil, ...) panicked: %v", r)
		}
	}()
	network.Watch(nil, "/health")
}

func TestHardeningWatchSyncFetchFlipsToUnreachableOnTimeout(t *testing.T) {
	dom.Reset()
	dom.SetFetch(func(_ dom.Request, done func(dom.Response, error)) func() {
		done(dom.Response{Status: 200}, nil)
		return func() {}
	})
	sc := reactive.NewScope()
	defer sc.Dispose()
	svc := network.Watch(sc, "/health").Timeout(100 * time.Millisecond)
	dom.Advance(0)
	dom.Advance(200)
	if svc.State().Get() != network.Reachable {
		t.Fatalf("flipped Reachable -> %v", svc.State().Get())
	}
}
