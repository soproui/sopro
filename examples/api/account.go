package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

// The only account of the example. A real backend keeps password hashes in
// its database and limits sign-in attempts; this one does neither.
const (
	DemoEmail    = "ana@example.com"
	DemoPassword = "sopro-demo"
	cookieName   = "sopro_session"
)

// Profile is the signed-in user, served under /api/profile and returned by
// /api/session.
type Profile struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	Phone       string `json:"phone"`
	Bio         string `json:"bio"`
	NotifyEmail bool   `json:"notify_email"`
}

// Notification is one entry of /api/notifications.
type Notification struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
	Date  string `json:"date"`
	Read  bool   `json:"read"`
}

func (s *Server) resetAccount() {
	s.profile = Profile{Name: "Ana Lima", Email: DemoEmail, Role: "Administrator", Phone: "+55 81 5550-0100", NotifyEmail: true}
	s.notifications = []Notification{
		{1, "Order SO-1140 is waiting for payment", "Hugo Dias placed an order of 3 items.", "2027-10-11", false},
		{2, "New customer", "Kelly Rocha signed up for the Pro plan.", "2027-10-10", false},
		{3, "Weekly report is ready", "Sales grew compared with the previous week.", "2027-10-09", false},
		{4, "Order SO-1098 was shipped", "The carrier collected the package.", "2027-10-06", true},
		{5, "Maintenance window", "The API will be read-only on Sunday from 02:00 to 03:00.", "2027-10-02", true},
	}
}

func (s *Server) signedIn(r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	return err == nil && s.sessions[c.Value]
}

// session implements sign-in, sign-out and "who am I":
//
//	POST   /api/session  {"email": "...", "password": "..."}
//	GET    /api/session
//	DELETE /api/session
func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !s.signedIn(r) {
			writeError(w, http.StatusUnauthorized, "Not signed in", nil)
			return
		}
		writeJSON(w, http.StatusOK, s.profile)
	case http.MethodPost:
		var in struct{ Email, Password string }
		if !readJSON(w, r, &in) {
			return
		}
		fields := map[string]string{}
		if strings.TrimSpace(in.Email) == "" {
			fields["email"] = "Enter your e-mail address"
		}
		if in.Password == "" {
			fields["password"] = "Enter your password"
		}
		if len(fields) > 0 {
			writeError(w, http.StatusUnprocessableEntity, "Some fields are invalid", fields)
			return
		}
		// Compare both before answering, in constant time, and say the same
		// thing whichever one is wrong.
		emailOK := subtle.ConstantTimeCompare([]byte(strings.ToLower(strings.TrimSpace(in.Email))), []byte(s.profile.Email))
		passOK := subtle.ConstantTimeCompare([]byte(in.Password), []byte(DemoPassword))
		if emailOK&passOK != 1 {
			writeError(w, http.StatusUnauthorized, "Wrong e-mail or password", nil)
			return
		}
		raw := make([]byte, 24)
		rand.Read(raw)
		token := hex.EncodeToString(raw)
		s.sessions[token] = true
		// HttpOnly keeps the token away from scripts, so nothing in the
		// WebAssembly application ever sees or stores it.
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/api",
			HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil})
		writeJSON(w, http.StatusOK, s.profile)
	case http.MethodDelete:
		if c, err := r.Cookie(cookieName); err == nil {
			delete(s.sessions, c.Value)
		}
		http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/api", MaxAge: -1,
			HttpOnly: true, SameSite: http.SameSiteStrictMode})
		w.WriteHeader(http.StatusNoContent)
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
	}
}

// profileRoute implements GET and PUT /api/profile.
func (s *Server) profileRoute(w http.ResponseWriter, r *http.Request, rest []string) {
	switch {
	case len(rest) != 0:
		writeError(w, http.StatusNotFound, "No such endpoint", nil)
	case r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, s.profile)
	case r.Method == http.MethodPut:
		p := s.profile
		if !readJSON(w, r, &p) {
			return
		}
		p.Name, p.Email, p.Phone = strings.TrimSpace(p.Name), strings.ToLower(strings.TrimSpace(p.Email)), strings.TrimSpace(p.Phone)
		p.Role = s.profile.Role // nobody promotes themselves
		fields := map[string]string{}
		if len([]rune(p.Name)) < 3 {
			fields["name"] = "Name must have at least 3 characters"
		}
		if !validEmail(p.Email) {
			fields["email"] = "Enter a valid e-mail address"
		} else if slices.ContainsFunc(s.customers, func(c Customer) bool { return strings.EqualFold(c.Email, p.Email) }) {
			fields["email"] = "This e-mail belongs to a customer"
		}
		if strings.ContainsFunc(p.Phone, func(r rune) bool { return !strings.ContainsRune("+0123456789 -()", r) }) {
			fields["phone"] = "Use digits, spaces, +, - and parentheses only"
		}
		if len([]rune(p.Bio)) > 280 {
			fields["bio"] = "Use at most 280 characters"
		}
		if len(fields) > 0 {
			writeError(w, http.StatusUnprocessableEntity, "Some fields are invalid", fields)
			return
		}
		s.profile = p
		writeJSON(w, http.StatusOK, p)
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
	}
}

// notificationsRoute implements:
//
//	GET  /api/notifications
//	POST /api/notifications/read-all
//	POST /api/notifications/{id}/read
//
// Each answers with the whole list and the number of unread entries.
func (s *Server) notificationsRoute(w http.ResponseWriter, r *http.Request, rest []string) {
	switch {
	case len(rest) == 0 && r.Method == http.MethodGet:
	case len(rest) == 1 && rest[0] == "read-all" && r.Method == http.MethodPost:
		for i := range s.notifications {
			s.notifications[i].Read = true
		}
	case len(rest) == 2 && rest[1] == "read" && r.Method == http.MethodPost:
		id, _ := strconv.Atoi(rest[0])
		i := slices.IndexFunc(s.notifications, func(n Notification) bool { return n.ID == id })
		if i < 0 {
			writeError(w, http.StatusNotFound, "Notification not found", nil)
			return
		}
		s.notifications[i].Read = true
	default:
		writeError(w, http.StatusNotFound, "No such endpoint", nil)
		return
	}
	unread := 0
	for _, n := range s.notifications {
		if !n.Read {
			unread++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": s.notifications, "unread": unread})
}
