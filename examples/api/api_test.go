package api

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func call(t *testing.T, s *Server, method, path, body string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: invalid JSON %q", method, path, rec.Body.String())
		}
	}
	return rec.Code, out
}

func TestAPI(t *testing.T) {
	s := New()
	code, page := call(t, s, "GET", "/api/customers?page=6&q=&sort=name&order=desc", "")
	if code != 200 || page["total"].(float64) != 57 || len(page["items"].([]any)) != 7 || page["page"].(float64) != 6 {
		t.Fatalf("list = %d %v", code, page)
	}
	if _, page = call(t, s, "GET", "/api/customers?page=99&q=ANA", ""); page["page"].(float64) != 1 || page["total"].(float64) != 5 {
		t.Fatalf("search past the end = %v", page)
	}

	code, bad := call(t, s, "POST", "/api/customers", `{"name":"Al","email":"ana.lima1@example.com","plan":"x","channel":"email"}`)
	fields, _ := bad["fields"].(map[string]any)
	if code != 422 || len(fields) != 3 || fields["email"] != "This e-mail is already in use" {
		t.Fatalf("validation = %d %v", code, bad)
	}
	code, created := call(t, s, "POST", "/api/customers", `{"name":"Zeca Silva","email":"zeca@example.com","plan":"pro","channel":"phone","active":true}`)
	if code != 201 || created["id"].(float64) != 58 {
		t.Fatalf("create = %d %v", code, created)
	}
	if code, got := call(t, s, "PUT", "/api/customers/58", `{"name":"Zeca S.","email":"zeca@example.com","plan":"free","channel":"email"}`); code != 200 || got["name"] != "Zeca S." {
		t.Fatalf("update = %d %v", code, got)
	}
	if code, _ = call(t, s, "DELETE", "/api/customers/58", ""); code != 204 {
		t.Fatalf("delete = %d", code)
	}
	if code, _ = call(t, s, "GET", "/api/customers/58", ""); code != 404 {
		t.Fatalf("get deleted = %d", code)
	}

	call(t, s, "POST", "/api/_test/config?fail_next=1", "")
	if code, _ = call(t, s, "GET", "/api/customers", ""); code != 500 {
		t.Fatalf("fail_next = %d", code)
	}
	if code, _ = call(t, s, "GET", "/api/customers", ""); code != 200 {
		t.Fatalf("after fail_next = %d", code)
	}
	if _, stats := call(t, s, "POST", "/api/_test/reset", ""); stats["requests"].(float64) != 0 || stats["customers"].(float64) != 57 {
		t.Fatalf("reset = %v", stats)
	}
}
