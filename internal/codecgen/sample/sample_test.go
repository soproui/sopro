package sample

import (
	"reflect"
	"testing"

	"github.com/soproui/sopro/json"
)

func TestAccountGoesThroughJSONAndBack(t *testing.T) {
	limit := 7
	sent := Account{
		Audit: Audit{CreatedBy: "ana", Version: 3}, ID: 9, Name: "Açaí \"Ltd\"", HTTPStatus: 200,
		Balance: 12.5, Rate: 0.25, Level: 3, Status: "open", Active: true, Password: "secret",
		Tags: []string{"a", "b"}, Scores: []int{1, 2, 3},
		Home: Address{"Rua A", "Recife", "50000"}, Work: &Address{"Rua B", "Olinda", "53000"},
		Limit: &limit, Others: []Address{{City: "Natal"}}, Matrix: [][]int{{1}, {2, 3}},
		Secret: "kept here", Line2: "x", Line: "y",
	}
	text := json.Marshal(sent)
	want := `{"created_by":"ana","name":"Açaí \"Ltd\"","http_status":200,"balance":12.5,"rate":0.25,"level":3,` +
		`"status":"open","active":true,"password":"secret","tags":["a","b"],"scores":[1,2,3],` +
		`"home":{"street":"Rua A","city":"Recife","zip":"50000"},"work":{"street":"Rua B","city":"Olinda","zip":"53000"},` +
		`"limit":7,"others":[{"street":"","city":"Natal","zip":""}],"matrix":[[1],[2,3]],"line2":"x","line":"y"}`
	if text != want {
		t.Fatalf("written:\n%s\nwant:\n%s", text, want)
	}
	var got Account
	if err := json.Unmarshal(text, &got); err != nil {
		t.Fatal(err)
	}
	// What is not sent does not come back; what is only sent is not read.
	expect := sent
	expect.ID, expect.Audit.Version, expect.Password, expect.Secret = 0, 0, "", ""
	if !reflect.DeepEqual(got, expect) {
		t.Fatalf("read back:\n%+v\nwant:\n%+v", got, expect)
	}
}

func TestWhatTheServerSends(t *testing.T) {
	var a Account
	err := json.Unmarshal(`{"id":41,"version":2,"password":"x","unknown":{"deep":[1,2]},"work":null,"limit":null,
		"tags":null,"scores":[],"page":{"items":[{"city":"Natal"}],"total":1,"page":1,"page_size":10},"name":"Ana"}`, &a)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != 41 || a.Audit.Version != 2 || a.Password != "" || a.Work != nil || a.Limit != nil || a.Tags != nil ||
		a.Scores == nil || len(a.Scores) != 0 || a.Name != "Ana" || a.Page.Total != 1 || a.Page.Items[0].City != "Natal" {
		t.Fatalf("read: %+v", a)
	}
	// Empty values marked omitempty are left out, and nil is null or [].
	if got, want := json.Marshal(Account{}), `{"created_by":"","name":"","http_status":0,"balance":0,"rate":0,"level":0,"status":"","active":false,`+
		`"password":"","scores":[],"home":{"street":"","city":"","zip":""},"work":null,"others":[],"matrix":[],"line2":"","line":""}`; got != want {
		t.Fatalf("an empty account:\n%s\nwant:\n%s", got, want)
	}
	var totals Totals
	if err := json.Unmarshal(`{"count":2,"total_cents":1050}`, &totals); err != nil || totals != (Totals{2, 1050}) {
		t.Fatalf("totals = %+v, %v", totals, err)
	}
	if got := json.Marshal(Login{"a@b.c", "p"}); got != `{"email":"a@b.c","password":"p"}` {
		t.Fatalf("login = %s", got)
	}
	var empty Empty
	if err := json.Unmarshal(`{"anything":1}`, &empty); err != nil || json.Marshal(empty) != `{}` {
		t.Fatalf("empty: %v, %s", err, json.Marshal(empty))
	}
	// Only what was asked for is written.
	if _, ok := any(&Login{}).(json.Unmarshaler); ok {
		t.Fatal("a type marked encode can be decoded")
	}
	if _, ok := any(Totals{}).(json.Marshaler); ok {
		t.Fatal("a type marked decode can be encoded")
	}
}

func TestMapsAndNull(t *testing.T) {
	sent := Rules{
		Labels: map[string]string{"b": "2", "a": "1"}, Levels: map[Status]Level{"open": 3},
		Paths: map[string][]Address{"/x": {{City: "Natal"}}}, Homes: map[string]*Address{"ana": {City: "Recife"}, "rui": nil},
		Nested: map[string]map[string]int{"n": {"m": 1}}, Hidden: []string{},
	}
	text := json.Marshal(sent)
	want := `{"labels":{"a":"1","b":"2"},"levels":{"open":3},"paths":{"/x":[{"street":"","city":"Natal","zip":""}]},` +
		`"homes":{"ana":{"street":"","city":"Recife","zip":""},"rui":null},"nested":{"n":{"m":1}},"hidden":[]}`
	if text != want {
		t.Fatalf("written:\n%s\nwant:\n%s", text, want)
	}
	var got Rules
	if err := json.Unmarshal(text, &got); err != nil || !reflect.DeepEqual(got, sent) {
		t.Fatalf("read back: %+v, %v", got, err)
	}
	if got := json.Marshal(Rules{}); got != `{"labels":{},"paths":null,"nested":{},"hidden":null}` {
		t.Fatalf("empty: %s", got)
	}
	got = sent
	if err := json.Unmarshal(`{"labels":null,"hidden":null}`, &got); err != nil || got.Labels != nil || got.Hidden != nil {
		t.Fatalf("null: %+v, %v", got, err)
	}
}
