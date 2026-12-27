// Package network tells an application whether it can reach the world: what
// the browser knows of the network, as a reactive value, and, when asked,
// whether one address answers.
//
// The two are different things. The browser only knows that the machine
// has no network at all; with one, the way out may still be closed and the
// server may still be down. Watch asks the server itself, and does so
// sparingly: once, again when the network comes back, and on a schedule
// only when given one.
package network

import (
	"time"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

var online *reactive.Signal[bool]

// Online follows the browser: false while it knows there is no network,
// true while there may be one.
//
//	core.If(network.Online(), nil, ui.Alert(ui.Warning, html.Text("You are offline.")))
func Online() reactive.Value[bool] {
	if online == nil {
		online = reactive.NewSignal(dom.Online())
		dom.OnOnline(online.Set)
	}
	return online
}

// State is what is known of an address being watched.
type State int

const (
	// Unknown is the state before the first answer.
	Unknown State = iota
	// Reachable means the last check got an answer with a 2xx status.
	Reachable
	// Unreachable means the last check got another status, no answer in
	// time or no answer at all, or that the browser has no network.
	Unreachable
)

// Service is an address being watched; see Watch.
type Service struct {
	url     string
	state   *reactive.Signal[State]
	timeout time.Duration
	every   time.Duration
	abort   func() // the check on its way
	late    func() // its timeout
	next    func() // the scheduled one
	closed  bool
}

// Watch asks url, with a GET that no cache answers, whether it is there,
// and keeps the answer as a reactive State. It asks once at the start and
// again each time the browser finds a network; Every adds a schedule and
// Check asks now. It stops with the scope.
//
// The address should be a cheap one that says the API is up, as a health
// endpoint is:
//
//	api := network.Watch(sc, "/api/health").Every(time.Minute)
func Watch(sc *reactive.Scope, url string) *Service {
	s := &Service{url: url, state: reactive.NewSignal(Unknown), timeout: 5 * time.Second}
	off := dom.OnOnline(func(on bool) {
		if on {
			s.Check()
		} else {
			s.drop()
			s.state.Set(Unreachable)
		}
	})
	// The first check waits for the lines right after Watch, which may
	// still change how it is made.
	s.next = dom.SetTimeout(0, s.tick)
	if sc != nil { // without a scope it watches for as long as the page lives
		sc.OnCleanup(func() {
			s.closed = true
			off()
			s.drop()
			if s.next != nil {
				s.next()
			}
		})
	}
	return s
}

// Every has the address asked again each time this long has passed, while
// the page is in sight and the browser has a network. Without it, nothing
// is asked on a schedule.
func (s *Service) Every(d time.Duration) *Service {
	s.every = d
	return s
}

// Timeout is how long a check may take, five seconds unless set.
func (s *Service) Timeout(d time.Duration) *Service {
	s.timeout = d
	return s
}

// State is what the last check found.
func (s *Service) State() reactive.Value[State] { return s.state }

// Check asks now, unless a check is already on its way. Without a network
// it answers Unreachable without asking.
func (s *Service) Check() {
	if s.closed || s.abort != nil {
		return
	}
	if !dom.Online() {
		s.state.Set(Unreachable)
		return
	}
	answered := false
	abort := dom.Fetch(dom.Request{URL: s.url, NoStore: true}, func(res dom.Response, err error) {
		answered = true
		s.abort = nil
		s.drop()
		if err == nil && res.Status >= 200 && res.Status <= 299 {
			s.state.Set(Reachable)
		} else {
			s.state.Set(Unreachable)
		}
	})
	if answered {
		return // at once: there is nothing to stop and nothing to wait for
	}
	s.abort = abort
	s.late = dom.SetTimeout(int(s.timeout/time.Millisecond), func() {
		s.late = nil
		s.drop()
		s.state.Set(Unreachable)
	})
}

// tick is the scheduled check and the scheduling of the next one.
func (s *Service) tick() {
	s.next = nil
	if !dom.Hidden() {
		s.Check()
	}
	if s.every > 0 {
		s.next = dom.SetTimeout(int(s.every/time.Millisecond), s.tick)
	}
}

// drop lets go of the check on its way.
func (s *Service) drop() {
	if s.abort != nil {
		s.abort()
		s.abort = nil
	}
	if s.late != nil {
		s.late()
		s.late = nil
	}
}
