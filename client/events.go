package client

import (
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/json"
	"github.com/soproui/sopro/reactive"
)

// Event is one message of a stream of server-sent events.
type Event struct {
	// Name is what the server called it, "message" when it gave no name.
	Name string
	Data string
	// ID is the last one the server gave, and what it is told when the
	// stream is opened again, to go on from there.
	ID string
}

// StreamState is where a Stream is in its life.
type StreamState int

const (
	Connecting StreamState = iota // opening, or waiting to open again
	Open                          // the server is sending
	Ended                         // over: closed, or refused by the server; see Err
)

// Stream is a connection a server sends events through.
type Stream struct {
	client  *Client
	path    string
	on      func(Event)
	state   *reactive.Signal[StreamState]
	err     error
	lastID  string
	wait    int // milliseconds the server or the default ask for
	tries   int // in a row that did not open
	stop    func()
	attempt int
}

const (
	eventsWait = 3000
	eventsMost = 30000
)

// Events opens a stream of server-sent events (text/event-stream) and calls
// on for each one. It is how a server tells a page what changes, without the
// page asking again and again:
//
//	stream := client.Events(api, "/scans/7/progress", func(e client.Event) {
//		var p Progress
//		if json.Unmarshal(e.Data, &p) == nil {
//			progress.Set(p.Percent)
//		}
//	})
//	ctx.OnCleanup(stream.Close)
//
// The request is one of the client, with its OnRequest, so it can carry an
// Authorization header. A connection that falls is opened again by itself,
// after three seconds or what the server asks for, and longer each time it
// does not open, up to half a minute; the server is told the ID of the last
// event. An answer outside 2xx ends the stream, except 502, 503 and 504, and
// so does 204, with which a server says that there is no more.
//
// The Timeout of the client is not for a stream, which is meant to last. A
// browser opens six connections to a server over HTTP/1.1, and each stream
// holds one: serve many of them over HTTP/2.
func Events(c *Client, path string, on func(Event)) *Stream {
	s := &Stream{client: c, path: path, on: on, state: reactive.NewSignal(Connecting), wait: eventsWait}
	s.open()
	return s
}

// State returns where the stream is, as a reactive value.
func (s *Stream) State() reactive.Value[StreamState] { return s.state }

// Err returns why the server refused the stream, when it did.
func (s *Stream) Err() error { return s.err }

// Close ends the stream. Closing twice is safe.
func (s *Stream) Close() {
	if s.state.Get() == Ended {
		return
	}
	s.halt()
	s.state.Set(Ended)
}

func (s *Stream) halt() {
	s.attempt++
	if stop := s.stop; stop != nil {
		s.stop = nil
		stop()
	}
}

func (s *Stream) open() {
	req := s.client.request("GET", s.path)
	req.Headers = [][2]string{{"Accept", "text/event-stream"}}
	req.NoStore = true
	if s.lastID != "" {
		req.Headers = append(req.Headers, [2]string{"Last-Event-ID", s.lastID})
	}
	if s.client.OnRequest != nil {
		s.client.OnRequest(&req)
	}
	s.attempt++
	attempt := s.attempt
	stop := dom.Events(req, func(kind, a, b, c string) {
		if attempt != s.attempt {
			return
		}
		switch kind {
		case "open":
			s.tries = 0
			s.state.Set(Open)
		case "event":
			if c != "" {
				s.lastID = c
			}
			s.on(Event{Name: a, Data: b, ID: s.lastID})
		case "retry":
			if ms, ok := num.Atoi(a); ok {
				s.wait = min(max(ms, 100), eventsMost)
			}
		case "end":
			s.stop = nil
			status, _ := num.Atoi(a)
			s.ended(status, b, c)
		}
	})
	if attempt == s.attempt && s.state.Get() != Ended && s.stop == nil {
		s.stop = stop
	}
}

// ended decides between opening again and giving up.
func (s *Stream) ended(status int, body, problem string) {
	refused := status != 0 && (status < 200 || status > 299) && (status < 502 || status > 504)
	switch {
	case refused:
		se := &StatusError{Status: status, Body: body}
		parsed := *se
		if len(body) > 0 && body[0] == '{' && json.Unmarshal(body, &parsed) == nil {
			se = &parsed
		}
		s.err = se
	case status == 204:
	case problem == "not an event stream":
		s.err = &DecodeError{streamError(problem)}
	default:
		pause := min(s.wait<<min(s.tries, 4), eventsMost)
		s.tries++
		s.stop = dom.SetTimeout(pause, func() {
			s.stop = nil
			s.open()
		})
		s.state.Set(Connecting)
		return
	}
	s.attempt++
	s.state.Set(Ended)
	if s.err != nil && s.client.OnError != nil {
		s.client.OnError(s.err)
	}
}

type streamError string

func (e streamError) Error() string { return string(e) }
