package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// browser is a client that keeps cookies and sends the header a Sopro
// application adds to every request.
type browser struct {
	t       *testing.T
	s       *Server
	cookie  *http.Cookie
	noGuard bool // leave X-Requested-With out, as a foreign page would
}

func (b *browser) do(method, path, body string) (int, map[string]any) {
	b.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if b.cookie != nil {
		req.AddCookie(b.cookie)
	}
	if !b.noGuard {
		req.Header.Set("X-Requested-With", "sopro")
	}
	rec := httptest.NewRecorder()
	b.s.ServeHTTP(rec, req)
	for _, c := range rec.Result().Cookies() {
		if c.Name == cookieName {
			b.cookie = c
			if c.MaxAge < 0 {
				b.cookie = nil
			}
		}
	}
	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			b.t.Fatalf("%s %s: invalid JSON %q", method, path, rec.Body.String())
		}
	}
	return rec.Code, out
}

func signIn(t *testing.T) *browser {
	t.Helper()
	b := &browser{t: t, s: NewSecured()}
	if code, _ := b.do("POST", "/api/session", `{"email":"`+DemoEmail+`","password":"`+DemoPassword+`"}`); code != 200 {
		t.Fatalf("sign in = %d", code)
	}
	return b
}

func TestSession(t *testing.T) {
	b := &browser{t: t, s: NewSecured()}
	for _, path := range []string{"/api/session", "/api/customers", "/api/orders", "/api/profile", "/api/dashboard"} {
		if code, _ := b.do("GET", path, ""); code != 401 {
			t.Fatalf("GET %s without a session = %d, want 401", path, code)
		}
	}
	code, out := b.do("POST", "/api/session", `{"email":" ","password":""}`)
	if fields, _ := out["fields"].(map[string]any); code != 422 || len(fields) != 2 {
		t.Fatalf("empty sign in = %d %v", code, out)
	}
	if code, _ = b.do("POST", "/api/session", `{`); code != 400 {
		t.Fatalf("malformed sign in = %d", code)
	}
	for _, body := range []string{
		`{"email":"` + DemoEmail + `","password":"wrong"}`,
		`{"email":"someone@example.com","password":"` + DemoPassword + `"}`,
	} {
		if code, out = b.do("POST", "/api/session", body); code != 401 || out["message"] != "Wrong e-mail or password" {
			t.Fatalf("wrong credentials = %d %v", code, out)
		}
	}
	if b.cookie != nil {
		t.Fatal("a failed sign in set a cookie")
	}

	code, out = b.do("POST", "/api/session", `{"email":" ANA@example.com ","password":"`+DemoPassword+`"}`)
	if code != 200 || out["name"] != "Ana Lima" || b.cookie == nil {
		t.Fatalf("sign in = %d %v", code, out)
	}
	if !b.cookie.HttpOnly || b.cookie.SameSite != http.SameSiteStrictMode || b.cookie.Path != "/api" || len(b.cookie.Value) != 48 {
		t.Fatalf("session cookie = %+v", b.cookie)
	}
	if code, out = b.do("GET", "/api/session", ""); code != 200 || out["role"] != "Administrator" {
		t.Fatalf("who am I = %d %v", code, out)
	}
	if code, _ = b.do("PATCH", "/api/session", ""); code != 405 {
		t.Fatalf("PATCH session = %d", code)
	}

	// A request that changes state needs the custom header; a read does not.
	b.noGuard = true
	if code, _ = b.do("DELETE", "/api/customers/1", ""); code != 403 {
		t.Fatalf("DELETE without X-Requested-With = %d, want 403", code)
	}
	if code, _ = b.do("GET", "/api/customers/1", ""); code != 200 {
		t.Fatalf("GET without X-Requested-With = %d", code)
	}
	b.noGuard = false

	// An expired session looks like any other missing session.
	b.do("POST", "/api/_test/config?expire_sessions=1", "")
	if code, _ = b.do("GET", "/api/customers", ""); code != 401 {
		t.Fatalf("after expiry = %d", code)
	}

	b = signIn(t)
	if code, _ = b.do("DELETE", "/api/session", ""); code != 204 || b.cookie != nil {
		t.Fatalf("sign out = %d, cookie %v", code, b.cookie)
	}
	if _, stats := b.do("GET", "/api/_test/stats", ""); stats["sessions"].(float64) != 0 {
		t.Fatalf("sessions after sign out = %v", stats["sessions"])
	}
}

func TestProfileAndNotifications(t *testing.T) {
	b := signIn(t)
	code, out := b.do("PUT", "/api/profile", `{"name":"A","email":"ana.lima1@example.com","phone":"call me","bio":"`+strings.Repeat("x", 281)+`"}`)
	fields, _ := out["fields"].(map[string]any)
	if code != 422 || len(fields) != 4 || fields["email"] != "This e-mail belongs to a customer" {
		t.Fatalf("invalid profile = %d %v", code, out)
	}
	if code, out = b.do("PUT", "/api/profile", `{"name":"Ana","email":"nope"}`); code != 422 || out["fields"].(map[string]any)["email"] != "Enter a valid e-mail address" {
		t.Fatalf("invalid e-mail = %d %v", code, out)
	}
	code, out = b.do("PUT", "/api/profile", `{"name":" Ana Souza ","email":"Ana.Souza@example.com","role":"Owner","phone":"+55 (81) 5550-0199","bio":"Hi","notify_email":false}`)
	if code != 200 || out["name"] != "Ana Souza" || out["email"] != "ana.souza@example.com" || out["role"] != "Administrator" || out["notify_email"] != false {
		t.Fatalf("saved profile = %d %v", code, out)
	}
	if _, out = b.do("GET", "/api/profile", ""); out["bio"] != "Hi" {
		t.Fatalf("profile after save = %v", out)
	}
	for _, c := range [][2]string{{"PUT", "/api/profile"}, {"DELETE", "/api/profile"}, {"GET", "/api/profile/x"}} {
		want := map[string]int{"PUT": 400, "DELETE": 405, "GET": 404}[c[0]]
		if code, _ = b.do(c[0], c[1], `{`); code != want {
			t.Fatalf("%s %s = %d, want %d", c[0], c[1], code, want)
		}
	}

	if _, out = b.do("GET", "/api/notifications", ""); out["unread"].(float64) != 3 || len(out["items"].([]any)) != 5 {
		t.Fatalf("notifications = %v", out)
	}
	if code, out = b.do("POST", "/api/notifications/2/read", ""); code != 200 || out["unread"].(float64) != 2 {
		t.Fatalf("mark one = %d %v", code, out)
	}
	if code, _ = b.do("POST", "/api/notifications/99/read", ""); code != 404 {
		t.Fatalf("mark missing = %d", code)
	}
	if code, _ = b.do("GET", "/api/notifications/2/read", ""); code != 404 {
		t.Fatalf("GET on an action = %d", code)
	}
	if _, out = b.do("POST", "/api/notifications/read-all", ""); out["unread"].(float64) != 0 {
		t.Fatalf("mark all = %v", out)
	}
	b.do("POST", "/api/_test/reset", "")
	if _, out = b.do("GET", "/api/notifications", ""); out["unread"].(float64) != 3 {
		t.Fatalf("after reset = %v", out)
	}
}

func TestOrdersDashboardAndReport(t *testing.T) {
	b := signIn(t)
	code, page := b.do("GET", "/api/orders", "")
	items := page["items"].([]any)
	newest := items[0].(map[string]any)
	if code != 200 || page["total"].(float64) != 140 || len(items) != 10 || newest["number"] != "SO-1140" ||
		newest["status"] != "open" || newest["customer"] == "" || newest["total_cents"].(float64) <= 0 {
		t.Fatalf("orders = %d %v", code, page)
	}
	if _, page = b.do("GET", "/api/orders?status=open&page_size=50", ""); page["total"].(float64) != 12 {
		t.Fatalf("open orders = %v", page["total"])
	}
	if _, page = b.do("GET", "/api/orders?q=so-100&sort=total&order=desc", ""); page["total"].(float64) != 9 {
		t.Fatalf("search by number = %v", page["total"])
	}
	_, page = b.do("GET", "/api/orders?sort=customer&page_size=3", "")
	if first := page["items"].([]any)[0].(map[string]any)["customer"].(string); !strings.HasPrefix(first, "Ana") {
		t.Fatalf("sorted by customer, first = %q", first)
	}
	_, page = b.do("GET", "/api/orders?q=ana+lima", "")
	if n := page["total"].(float64); n < 1 || n > 10 {
		t.Fatalf("search by customer = %v", n)
	}
	_, mine := b.do("GET", "/api/customers/1/orders", "")
	for _, o := range mine["items"].([]any) {
		if o.(map[string]any)["customer_id"].(float64) != 1 {
			t.Fatalf("order of another customer in %v", mine)
		}
	}
	if mine["total"].(float64) < 2 {
		t.Fatalf("orders of customer 1 = %v", mine["total"])
	}

	if _, page = b.do("GET", "/api/orders?customer=1", ""); page["total"] != mine["total"] {
		t.Fatalf("orders filtered by customer = %v, want %v", page["total"], mine["total"])
	}
	if _, page = b.do("GET", "/api/orders?from=2027-01-01&to=2027-01-31", ""); page["total"].(float64) != 14 {
		t.Fatalf("orders of January = %v", page["total"])
	}
	if _, page = b.do("GET", "/api/orders?from=2027-10-09", ""); page["total"].(float64) != 1 {
		t.Fatalf("orders from the last day = %v", page["total"])
	}

	code, order := b.do("GET", "/api/orders/140", "")
	sum := 0.0
	for _, l := range order["lines"].([]any) {
		line := l.(map[string]any)
		sum += line["quantity"].(float64) * line["unit_cents"].(float64)
	}
	if code != 200 || sum != order["total_cents"].(float64) || len(order["lines"].([]any)) != int(order["items"].(float64)) {
		t.Fatalf("order detail = %d %v (lines sum %v)", code, order, sum)
	}

	// open -> paid -> shipped; nothing else.
	if code, out := b.do("POST", "/api/orders/140/status", `{"status":"shipped"}`); code != 409 || !strings.Contains(out["message"].(string), "open") {
		t.Fatalf("skipping a step = %d %v", code, out)
	}
	if code, order = b.do("POST", "/api/orders/140/status", `{"status":"paid"}`); code != 200 || order["status"] != "paid" {
		t.Fatalf("pay = %d %v", code, order)
	}
	if code, order = b.do("POST", "/api/orders/140/status", `{"status":"shipped"}`); code != 200 || order["status"] != "shipped" {
		t.Fatalf("ship = %d %v", code, order)
	}
	if code, _ = b.do("POST", "/api/orders/140/status", `{"status":"canceled"}`); code != 409 {
		t.Fatalf("cancel a shipped order = %d", code)
	}
	if code, order = b.do("POST", "/api/orders/139/status", `{"status":"canceled"}`); code != 200 || order["status"] != "canceled" {
		t.Fatalf("cancel = %d %v", code, order)
	}
	for path, want := range map[string]int{"/api/orders/999": 404, "/api/orders/x": 404, "/api/orders/1/lines": 404} {
		if code, _ = b.do("GET", path, ""); code != want {
			t.Fatalf("GET %s = %d, want %d", path, code, want)
		}
	}
	if code, _ = b.do("POST", "/api/orders", `{}`); code != 405 {
		t.Fatalf("POST /orders = %d", code)
	}
	if code, _ = b.do("POST", "/api/orders/1/status", `{`); code != 400 {
		t.Fatalf("malformed status = %d", code)
	}
	if code, _ = b.do("POST", "/api/customers/1/orders", `{}`); code != 405 {
		t.Fatalf("POST customer orders = %d", code)
	}
	if code, _ = b.do("GET", "/api/customers/1/invoices", ""); code != 404 {
		t.Fatalf("unknown customer sub-resource = %d", code)
	}

	// Customer filters, and deletion taking the customer's orders along.
	if _, page = b.do("GET", "/api/customers?plan=pro&active=true", ""); page["total"].(float64) != 14 {
		t.Fatalf("active pro customers = %v", page["total"])
	}
	if _, page = b.do("GET", "/api/customers?active=false", ""); page["total"].(float64) != 14 {
		t.Fatalf("inactive customers = %v", page["total"])
	}
	before := mine["total"].(float64)
	b.do("DELETE", "/api/customers/1", "")
	if _, stats := b.do("GET", "/api/_test/stats", ""); stats["orders"].(float64) != 140-before {
		t.Fatalf("orders after deleting customer 1 = %v, want %v", stats["orders"], 140-before)
	}

	b.do("POST", "/api/_test/reset", "")
	_, dash := b.do("GET", "/api/dashboard", "")
	if dash["customers"].(float64) != 57 || dash["active_customers"].(float64) != 43 || dash["orders"].(float64) != 140 ||
		dash["open_orders"].(float64) != 12 || dash["revenue_cents"].(float64) <= 0 || len(dash["recent_orders"].([]any)) != 5 {
		t.Fatalf("dashboard = %v", dash)
	}
	if code, _ = b.do("GET", "/api/dashboard/x", ""); code != 404 {
		t.Fatalf("dashboard sub-path = %d", code)
	}

	for group, wantRows := range map[string]int{"": 10, "month": 10, "status": 4, "plan": 3} {
		code, rep := b.do("GET", "/api/reports/sales?group="+group, "")
		rows := rep["rows"].([]any)
		orders, cents := 0.0, 0.0
		for _, r := range rows {
			orders += r.(map[string]any)["orders"].(float64)
			cents += r.(map[string]any)["total_cents"].(float64)
		}
		total := rep["total"].(map[string]any)
		if code != 200 || len(rows) != wantRows || orders != 140 || cents != total["total_cents"].(float64) || total["orders"].(float64) != 140 {
			t.Fatalf("report by %q = %d rows, %v orders, %v cents, total %v", group, len(rows), orders, cents, total)
		}
	}
	if code, _ = b.do("GET", "/api/reports/sales?group=color", ""); code != 422 {
		t.Fatalf("unknown group = %d", code)
	}
	if code, _ = b.do("GET", "/api/reports/stock", ""); code != 404 {
		t.Fatalf("unknown report = %d", code)
	}
	if code, _ = b.do("GET", "/api/nothing", ""); code != 404 {
		t.Fatalf("unknown endpoint = %d", code)
	}
}
