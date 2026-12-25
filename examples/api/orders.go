package api

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Order is the resource served under /api/orders. Money is an integer
// number of cents: it never goes through floating point, on either side.
type Order struct {
	ID         int    `json:"id"`
	Number     string `json:"number"`
	CustomerID int    `json:"customer_id"`
	Customer   string `json:"customer"` // the customer's name, filled when the order is served
	Date       string `json:"date"`     // YYYY-MM-DD
	Status     string `json:"status"`   // open, paid, shipped or canceled
	Items      int    `json:"items"`
	TotalCents int    `json:"total_cents"`
}

// Line is one line of an order, served only by /api/orders/{id}.
type Line struct {
	Description string `json:"description"`
	Quantity    int    `json:"quantity"`
	UnitCents   int    `json:"unit_cents"`
}

var products = []struct {
	name  string
	cents int
}{
	{"Notebook stand", 18900}, {"USB-C dock", 42900}, {"Mechanical keyboard", 35900},
	{"Wireless mouse", 12900}, {"Monitor arm", 27900}, {"Webcam", 21900}, {"Desk lamp", 9900},
}

// lines derives the lines of an order from its ID, so they need no storage.
func lines(id, items int) []Line {
	out := make([]Line, items)
	for i := range out {
		p := products[(id+i*3)%len(products)]
		out[i] = Line{p.name, 1 + (id+i)%3, p.cents}
	}
	return out
}

func (s *Server) resetOrders() {
	s.orders = nil
	first := time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)
	settled := []string{"paid", "shipped", "paid", "canceled", "shipped", "paid", "shipped", "paid"}
	for i := range 140 {
		o := Order{
			ID:         i + 1,
			Number:     "SO-" + strconv.Itoa(1001+i),
			CustomerID: (i*7)%57 + 1,
			Date:       first.AddDate(0, 0, i*2).Format("2006-01-02"),
			Status:     settled[i%len(settled)],
			Items:      i%4 + 1,
		}
		if i >= 128 { // the newest orders are still in progress
			o.Status = "open"
		}
		for _, l := range lines(o.ID, o.Items) {
			o.TotalCents += l.Quantity * l.UnitCents
		}
		s.orders = append(s.orders, o)
	}
}

func (s *Server) named(o Order) Order {
	o.Customer = "(removed)"
	if i := slices.IndexFunc(s.customers, func(c Customer) bool { return c.ID == o.CustomerID }); i >= 0 {
		o.Customer = s.customers[i].Name
	}
	return o
}

// ordersRoute implements:
//
//	GET  /api/orders?q=&status=&sort=date|total|number&order=desc&page=&page_size=
//	GET  /api/orders/{id}
//	POST /api/orders/{id}/status  {"status": "paid"}
func (s *Server) ordersRoute(w http.ResponseWriter, r *http.Request, rest []string) {
	if len(rest) == 0 {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
			return
		}
		s.listOrders(w, r, 0)
		return
	}
	id, err := strconv.Atoi(rest[0])
	i := slices.IndexFunc(s.orders, func(o Order) bool { return o.ID == id })
	if err != nil || i < 0 {
		writeError(w, http.StatusNotFound, "Order not found", nil)
		return
	}
	detail := func() {
		o := s.named(s.orders[i])
		writeJSON(w, http.StatusOK, struct {
			Order
			Lines []Line `json:"lines"`
		}{o, lines(o.ID, o.Items)})
	}
	switch {
	case len(rest) == 1 && r.Method == http.MethodGet:
		detail()
	case len(rest) == 2 && rest[1] == "status" && r.Method == http.MethodPost:
		var in struct{ Status string }
		if !readJSON(w, r, &in) {
			return
		}
		// open -> paid -> shipped, and open -> canceled. Anything else is a
		// conflict with the current state, not a malformed request.
		from := s.orders[i].Status
		allowed := (from == "open" && (in.Status == "paid" || in.Status == "canceled")) ||
			(from == "paid" && in.Status == "shipped")
		if !allowed {
			writeError(w, http.StatusConflict, "An order that is "+from+" cannot become "+strconv.Quote(in.Status), nil)
			return
		}
		s.orders[i].Status = in.Status
		detail()
	default:
		writeError(w, http.StatusNotFound, "No such endpoint", nil)
	}
}

// listOrders serves a page of orders, of one customer when customerID is
// not zero. The newest come first unless a sort is requested.
func (s *Server) listOrders(w http.ResponseWriter, r *http.Request, customerID int) {
	q := r.URL.Query()
	term := strings.ToLower(strings.TrimSpace(q.Get("q")))
	status := q.Get("status")
	// Dates are YYYY-MM-DD, which compare as text.
	from, to := q.Get("from"), q.Get("to")
	if customerID == 0 {
		customerID, _ = strconv.Atoi(q.Get("customer"))
	}
	var found []Order
	for _, o := range s.orders {
		o = s.named(o)
		if (customerID != 0 && o.CustomerID != customerID) || (status != "" && o.Status != status) ||
			(from != "" && o.Date < from) || (to != "" && o.Date > to) {
			continue
		}
		if term != "" && !strings.Contains(strings.ToLower(o.Number), term) && !strings.Contains(strings.ToLower(o.Customer), term) {
			continue
		}
		found = append(found, o)
	}
	sort, desc := q.Get("sort"), q.Get("order") == "desc"
	if sort == "" {
		sort, desc = "date", true
	}
	slices.SortStableFunc(found, func(a, b Order) int {
		order := 0
		switch sort {
		case "total":
			order = a.TotalCents - b.TotalCents
		case "customer":
			order = strings.Compare(strings.ToLower(a.Customer), strings.ToLower(b.Customer))
		case "date":
			order = strings.Compare(a.Date, b.Date)
		}
		if order == 0 {
			order = a.ID - b.ID
		}
		if desc {
			order = -order
		}
		return order
	})
	writePage(w, r, found)
}

// dashboard implements GET /api/dashboard: the figures and the newest
// orders shown on the first page.
func (s *Server) dashboard(w http.ResponseWriter, r *http.Request, rest []string) {
	if len(rest) != 0 || r.Method != http.MethodGet {
		writeError(w, http.StatusNotFound, "No such endpoint", nil)
		return
	}
	active, open, revenue := 0, 0, 0
	for _, c := range s.customers {
		if c.Active {
			active++
		}
	}
	for _, o := range s.orders {
		switch o.Status {
		case "open":
			open++
		case "paid", "shipped":
			revenue += o.TotalCents
		}
	}
	recent := []Order{}
	for i := len(s.orders) - 1; i >= 0 && len(recent) < 5; i-- {
		recent = append(recent, s.named(s.orders[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"customers": len(s.customers), "active_customers": active,
		"orders": len(s.orders), "open_orders": open, "revenue_cents": revenue,
		"recent_orders": recent,
	})
}

// report implements GET /api/reports/sales?group=month|status|plan: orders
// counted and summed by month, by status or by the plan of the customer.
// Canceled orders count as orders but add nothing to the amount.
func (s *Server) report(w http.ResponseWriter, r *http.Request, rest []string) {
	if len(rest) != 1 || rest[0] != "sales" || r.Method != http.MethodGet {
		writeError(w, http.StatusNotFound, "No such endpoint", nil)
		return
	}
	group := r.URL.Query().Get("group")
	if group == "" {
		group = "month"
	}
	if !slices.Contains([]string{"month", "status", "plan"}, group) {
		writeError(w, http.StatusUnprocessableEntity, "Some fields are invalid",
			map[string]string{"group": "Group by month, status or plan"})
		return
	}
	type row struct {
		Label      string `json:"label"`
		Orders     int    `json:"orders"`
		TotalCents int    `json:"total_cents"`
	}
	rows := []row{}
	total := row{Label: "Total"}
	for _, o := range s.orders {
		label := o.Status
		switch group {
		case "month":
			label = o.Date[:7]
		case "plan":
			label = "(removed)"
			if i := slices.IndexFunc(s.customers, func(c Customer) bool { return c.ID == o.CustomerID }); i >= 0 {
				label = s.customers[i].Plan
			}
		}
		i := slices.IndexFunc(rows, func(r row) bool { return r.Label == label })
		if i < 0 {
			rows, i = append(rows, row{Label: label}), len(rows)
		}
		amount := o.TotalCents
		if o.Status == "canceled" {
			amount = 0
		}
		rows[i].Orders++
		rows[i].TotalCents += amount
		total.Orders++
		total.TotalCents += amount
	}
	slices.SortFunc(rows, func(a, b row) int { return strings.Compare(a.Label, b.Label) })
	writeJSON(w, http.StatusOK, map[string]any{"group": group, "rows": rows, "total": total})
}
