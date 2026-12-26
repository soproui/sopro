package network

import (
	"errors"
	"testing"
	"time"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

type request struct {
	req     dom.Request
	done    func(dom.Response, error)
	aborted bool
}

func setup(t *testing.T) *[]*request {
	t.Helper()
	dom.Reset()
	online = nil
	sent := &[]*request{}
	dom.SetFetch(func(req dom.Request, done func(dom.Response, error)) func() {
		r := &request{req: req, done: done}
		*sent = append(*sent, r)
		return func() { r.aborted = true }
	})
	return sent
}

func TestOnlineFollowsTheBrowser(t *testing.T) {
	setup(t)
	on := Online()
	if !on.Get() {
		t.Fatal("online at the start")
	}
	seen := 0
	sc := reactive.NewScope()
	reactive.NewEffect(sc, func() { seen++ }, on)
	dom.SetOnline(false)
	if on.Get() || seen != 2 {
		t.Fatalf("offline: %v, effect ran %d times", on.Get(), seen)
	}
	dom.SetOnline(true)
	if !on.Get() || Online() != on {
		t.Fatal("back online, and the same value each time")
	}
}

func TestWatchAsksOnceAndWhenTheNetworkComesBack(t *testing.T) {
	sent := setup(t)
	sc := reactive.NewScope()
	api := Watch(sc, "/api/health")
	if api.State().Get() != Unknown || len(*sent) != 0 {
		t.Fatal("nothing is known, and nothing asked, before the first turn")
	}
	dom.Advance(0)
	if len(*sent) != 1 {
		t.Fatalf("requests = %d, want 1", len(*sent))
	}
	if r := (*sent)[0].req; r.URL != "/api/health" || !r.NoStore {
		t.Fatalf("request = %+v", r)
	}
	api.Check() // one is on its way
	if len(*sent) != 1 {
		t.Fatal("a second check while the first is on its way")
	}
	(*sent)[0].done(dom.Response{Status: 204}, nil)
	if api.State().Get() != Reachable {
		t.Fatalf("state = %v", api.State().Get())
	}
	dom.Advance(3600000)
	if len(*sent) != 1 {
		t.Fatal("asked on a schedule nobody gave")
	}

	dom.SetOnline(false)
	if api.State().Get() != Unreachable {
		t.Fatal("no network, no service")
	}
	api.Check()
	if len(*sent) != 1 {
		t.Fatal("asked without a network")
	}
	dom.SetOnline(true)
	if len(*sent) != 2 {
		t.Fatal("not asked when the network came back")
	}
	(*sent)[1].done(dom.Response{Status: 503}, nil)
	if api.State().Get() != Unreachable {
		t.Fatal("a 503 is not an answer")
	}
	api.Check()
	(*sent)[2].done(dom.Response{}, errors.New("refused"))
	if api.State().Get() != Unreachable {
		t.Fatal("an error is not an answer")
	}
	api.Check()
	(*sent)[3].done(dom.Response{Status: 200}, nil)
	if api.State().Get() != Reachable {
		t.Fatal("reachable again")
	}

	sc.Dispose()
	api.Check()
	dom.SetOnline(false)
	dom.SetOnline(true)
	if len(*sent) != 4 {
		t.Fatal("asked after the scope ended")
	}
	if dom.LiveCallbacks() != 0 {
		t.Fatalf("callbacks left: %d", dom.LiveCallbacks())
	}
}

func TestWatchOnAScheduleAndWithATimeout(t *testing.T) {
	sent := setup(t)
	sc := reactive.NewScope()
	api := Watch(sc, "/health").Every(time.Minute).Timeout(2 * time.Second)
	dom.Advance(0)
	dom.Advance(2000)
	if !(*sent)[0].aborted || api.State().Get() != Unreachable {
		t.Fatalf("after the timeout: aborted %v, state %v", (*sent)[0].aborted, api.State().Get())
	}
	dom.Advance(58000)
	if len(*sent) != 2 {
		t.Fatalf("requests after a minute = %d, want 2", len(*sent))
	}
	(*sent)[1].done(dom.Response{Status: 200}, nil)
	if api.State().Get() != Reachable {
		t.Fatal("reachable")
	}

	dom.Hide = true
	dom.Advance(60000)
	if len(*sent) != 2 {
		t.Fatal("asked while the page was out of sight")
	}
	dom.Hide = false
	dom.SetOnline(false)
	dom.Advance(60000)
	if len(*sent) != 2 {
		t.Fatal("asked without a network")
	}
	dom.SetOnline(true)
	(*sent)[2].done(dom.Response{Status: 200}, nil)
	dom.Advance(60000)
	if len(*sent) != 4 {
		t.Fatalf("requests = %d, want 4", len(*sent))
	}

	sc.Dispose()
	dom.Advance(600000)
	if len(*sent) != 4 || !(*sent)[3].aborted {
		t.Fatal("the scope ended: nothing more, and the check on its way let go")
	}
	if dom.LiveCallbacks() != 0 {
		t.Fatalf("callbacks left: %d", dom.LiveCallbacks())
	}
}
