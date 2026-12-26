// Package api is the example backend used by examples/crud,
// examples/reference and the browser tests: customers, orders, a profile and
// notifications kept in memory behind a small JSON API that follows Sopro's
// paging and validation-error contracts. docs/reference-api.md describes it
// endpoint by endpoint, so that another backend can implement the same
// contract.
//
// It is an ordinary Go program for the server side, so it uses the standard
// library freely. It is not part of the framework.
//
// It is a demonstration and must not face the internet: the password is
// fixed and compared as text, nothing limits the attempts to sign in,
// sessions never expire, the data is one for everybody and is lost when the
// program stops, and the /api/_test/ endpoints let anyone reset it.
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Customer is the resource served under /api/customers.
type Customer struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Plan       string `json:"plan"`    // free, pro or enterprise
	Channel    string `json:"channel"` // email or phone
	Notes      string `json:"notes"`
	Active     bool   `json:"active"`
	Newsletter bool   `json:"newsletter"`
}

// Server holds the data and the knobs the tests turn.
type Server struct {
	mu        sync.Mutex
	customers []Customer
	nextID    int

	secured       bool // every endpoint but /session needs a session
	sessions      map[string]bool
	profile       Profile
	notifications []Notification
	orders        []Order
	files         []Document
	nextFile      int

	delay    time.Duration   // applied to every API request
	delays   []time.Duration // applied once each, in order, before delay
	failNext int             // how many of the next requests answer 500
	requests int
	canceled int
	recent   []string // the last requests, newest last, for a test to say what it saw
}

// New returns a server with the initial data and no authentication, which
// is what examples/crud uses.
func New() *Server {
	s := &Server{sessions: map[string]bool{}}
	s.reset()
	return s
}

// NewSecured returns a server that answers 401 to everything but /session
// until the client signs in, and refuses state-changing requests that do not
// carry the X-Requested-With header. examples/reference uses it.
func NewSecured() *Server {
	s := New()
	s.secured = true
	return s
}

func (s *Server) reset() {
	first := []string{"Ana", "Bruno", "Carla", "Davi", "Elisa", "Fabio", "Gabi", "Hugo", "Iris", "Joao", "Kelly", "Luis"}
	last := []string{"Lima", "Costa", "Dias", "Rocha", "Melo"}
	plans := []string{"free", "pro", "enterprise"}
	s.customers = nil
	for i := range 57 {
		f, l := first[i%len(first)], last[i%len(last)]
		s.customers = append(s.customers, Customer{
			ID:      i + 1,
			Name:    f + " " + l,
			Email:   strings.ToLower(f+"."+l) + strconv.Itoa(i+1) + "@example.com",
			Plan:    plans[i%len(plans)],
			Channel: "email",
			Active:  i%4 != 3,
		})
	}
	s.nextID = len(s.customers) + 1
	s.resetAccount()
	s.resetOrders()
	s.resetFiles()
	s.delay, s.delays, s.failNext, s.requests, s.canceled, s.recent = 0, nil, 0, 0, 0, nil
}

// ServeHTTP implements http.Handler for everything under /api/.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api")
	if strings.HasPrefix(path, "/_test/") {
		s.testControl(w, r, strings.TrimPrefix(path, "/_test/"))
		return
	}

	s.mu.Lock()
	s.requests++
	if s.recent = append(s.recent, r.Method+" "+r.URL.RequestURI()); len(s.recent) > 8 {
		s.recent = s.recent[1:]
	}
	wait := s.delay
	if len(s.delays) > 0 {
		wait, s.delays = s.delays[0], s.delays[1:]
	}
	fail := s.failNext > 0
	if fail {
		s.failNext--
	}
	s.mu.Unlock()

	// Go notices that a client gave up only once the body of its request
	// has been read, so it is read before the wait.
	if wait > 0 && r.Body != nil {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16*MaxFileSize))
		if err != nil {
			s.mu.Lock()
			s.canceled++
			s.mu.Unlock()
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
	}
	if wait > 0 {
		select {
		case <-time.After(wait):
		case <-r.Context().Done(): // the browser aborted the request
			s.mu.Lock()
			s.canceled++
			s.mu.Unlock()
			return
		}
	}
	if fail {
		writeError(w, http.StatusInternalServerError, "The server failed on purpose", nil)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	seg := strings.Split(strings.Trim(path, "/"), "/")
	if seg[0] == "session" && len(seg) == 1 {
		s.session(w, r)
		return
	}
	if s.secured {
		if !s.signedIn(r) {
			writeError(w, http.StatusUnauthorized, "Sign in to continue", nil)
			return
		}
		// A page of another site can make the browser send a request with
		// the session cookie, but it cannot add a custom header to it.
		if r.Method != http.MethodGet && r.Header.Get("X-Requested-With") == "" {
			writeError(w, http.StatusForbidden, "Missing X-Requested-With header", nil)
			return
		}
	}
	switch seg[0] {
	case "customers":
		s.customersRoute(w, r, seg[1:])
	case "orders":
		s.ordersRoute(w, r, seg[1:])
	case "profile":
		s.profileRoute(w, r, seg[1:])
	case "notifications":
		s.notificationsRoute(w, r, seg[1:])
	case "dashboard":
		s.dashboard(w, r, seg[1:])
	case "reports":
		s.report(w, r, seg[1:])
	case "files":
		s.filesRoute(w, r, seg[1:])
	default:
		writeError(w, http.StatusNotFound, "No such endpoint", nil)
	}
}

func (s *Server) customersRoute(w http.ResponseWriter, r *http.Request, rest []string) {
	switch {
	case len(rest) == 0 && r.Method == http.MethodGet:
		s.list(w, r)
	case len(rest) == 0 && r.Method == http.MethodPost:
		s.save(w, r, 0)
	case len(rest) == 0:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
	default:
		id, err := strconv.Atoi(rest[0])
		i := slices.IndexFunc(s.customers, func(c Customer) bool { return c.ID == id })
		if err != nil || i < 0 || len(rest) > 2 || (len(rest) == 2 && rest[1] != "orders") {
			writeError(w, http.StatusNotFound, "Customer not found", nil)
			return
		}
		switch {
		case len(rest) == 2 && r.Method == http.MethodGet:
			s.listOrders(w, r, id)
		case len(rest) == 2:
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		case r.Method == http.MethodGet:
			writeJSON(w, http.StatusOK, s.customers[i])
		case r.Method == http.MethodPut:
			s.save(w, r, id)
		case r.Method == http.MethodDelete:
			s.customers = slices.Delete(s.customers, i, i+1)
			s.orders = slices.DeleteFunc(s.orders, func(o Order) bool { return o.CustomerID == id })
			w.WriteHeader(http.StatusNoContent)
		default:
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		}
	}
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	term := strings.ToLower(strings.TrimSpace(q.Get("q")))
	var found []Customer
	plan, active := q.Get("plan"), q.Get("active")
	for _, c := range s.customers {
		if term != "" && !strings.Contains(strings.ToLower(c.Name), term) && !strings.Contains(strings.ToLower(c.Email), term) {
			continue
		}
		if (plan != "" && c.Plan != plan) || (active == "true" && !c.Active) || (active == "false" && c.Active) {
			continue
		}
		found = append(found, c)
	}
	field := func(c Customer) string {
		switch q.Get("sort") {
		case "name":
			return strings.ToLower(c.Name)
		case "email":
			return strings.ToLower(c.Email)
		case "plan":
			return c.Plan
		}
		return ""
	}
	slices.SortStableFunc(found, func(a, b Customer) int {
		order := strings.Compare(field(a), field(b))
		if order == 0 {
			order = a.ID - b.ID
		}
		if q.Get("order") == "desc" {
			order = -order
		}
		return order
	})

	writePage(w, r, found)
}

// writePage answers with the requested page of found, following the paging
// contract: {"items": [...], "total": n, "page": p, "page_size": s}.
func writePage[T any](w http.ResponseWriter, r *http.Request, found []T) {
	q := r.URL.Query()
	size, _ := strconv.Atoi(q.Get("page_size"))
	if size < 1 || size > 100 {
		size = 10
	}
	pages := max((len(found)+size-1)/size, 1)
	page, _ := strconv.Atoi(q.Get("page"))
	page = min(max(page, 1), pages) // a page past the end answers with the last one
	start := min((page-1)*size, len(found))
	items := found[start:min(start+size, len(found))]
	if items == nil {
		items = []T{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": len(found), "page": page, "page_size": size,
	})
}

// readJSON decodes the request body into v and reports whether it could;
// when it could not, the 400 response has been written.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error(), nil)
		return false
	}
	return true
}

func validEmail(email string) bool {
	at := strings.IndexByte(email, '@')
	return at >= 1 && strings.Contains(email[at:], ".")
}

func (s *Server) save(w http.ResponseWriter, r *http.Request, id int) {
	var c Customer
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&c); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error(), nil)
		return
	}
	c.ID = id
	c.Name, c.Email = strings.TrimSpace(c.Name), strings.TrimSpace(c.Email)

	// The server validates on its own: the checks in the interface are a
	// convenience for the user, never a guarantee.
	fields := map[string]string{}
	if len([]rune(c.Name)) < 3 {
		fields["name"] = "Name must have at least 3 characters"
	}
	if at := strings.IndexByte(c.Email, '@'); at < 1 || !strings.Contains(c.Email[at:], ".") {
		fields["email"] = "Enter a valid e-mail address"
	} else if slices.ContainsFunc(s.customers, func(o Customer) bool {
		return o.ID != id && strings.EqualFold(o.Email, c.Email)
	}) {
		fields["email"] = "This e-mail is already in use"
	}
	if !slices.Contains([]string{"free", "pro", "enterprise"}, c.Plan) {
		fields["plan"] = "Choose a plan"
	}
	if c.Channel != "email" && c.Channel != "phone" {
		fields["channel"] = "Choose a contact channel"
	}
	if len(fields) > 0 {
		writeError(w, http.StatusUnprocessableEntity, "Some fields are invalid", fields)
		return
	}

	if id == 0 {
		c.ID = s.nextID
		s.nextID++
		s.customers = append(s.customers, c)
		writeJSON(w, http.StatusCreated, c)
		return
	}
	i := slices.IndexFunc(s.customers, func(o Customer) bool { return o.ID == id })
	s.customers[i] = c
	writeJSON(w, http.StatusOK, c)
}

// testControl implements the endpoints the browser tests use to provoke
// slow, failing and out-of-order responses. A real API has nothing like it.
//
//	POST /api/_test/reset
//	POST /api/_test/config?delay_ms=300&delays_ms=600,50&fail_next=1&expire_sessions=1
//	GET  /api/_test/stats
func (s *Server) testControl(w http.ResponseWriter, r *http.Request, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch name {
	case "reset":
		s.reset()
	case "config":
		q := r.URL.Query()
		ms := func(v string) time.Duration {
			n, _ := strconv.Atoi(v)
			return time.Duration(n) * time.Millisecond
		}
		if q.Has("delay_ms") {
			s.delay = ms(q.Get("delay_ms"))
		}
		if q.Has("delays_ms") {
			s.delays = nil
			for _, v := range strings.Split(q.Get("delays_ms"), ",") {
				s.delays = append(s.delays, ms(v))
			}
		}
		if q.Has("fail_next") {
			s.failNext, _ = strconv.Atoi(q.Get("fail_next"))
		}
		if q.Has("expire_sessions") { // what a session timeout looks like to the client
			clear(s.sessions)
		}
	case "stats":
	default:
		writeError(w, http.StatusNotFound, "No such test control", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"requests": s.requests, "canceled": s.canceled, "customers": len(s.customers),
		"orders": len(s.orders), "sessions": len(s.sessions), "files": len(s.files), "recent": s.recent,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		fmt.Fprintln(w, err)
	}
}

func writeError(w http.ResponseWriter, status int, message string, fields map[string]string) {
	body := map[string]any{"message": message}
	if len(fields) > 0 {
		body["fields"] = fields
	}
	writeJSON(w, status, body)
}
