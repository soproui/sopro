package json_test

import (
	stdjson "encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/soproui/sopro/json"
)

type address struct {
	City string `json:"city"`
	Zip  *int   `json:"zip"`
}

func (a *address) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "city":
			a.City = d.String()
		case "zip":
			if !d.Null() {
				n := d.Int()
				a.Zip = &n
			}
		}
	})
}

func (a address) EncodeJSON(e *json.Encoder) {
	e.Object(func() {
		e.Key("city").String(a.City)
		if a.Zip == nil {
			e.Key("zip").Null()
		} else {
			e.Key("zip").Int(*a.Zip)
		}
	})
}

type customer struct {
	ID      int       `json:"id"`
	Name    string    `json:"name"`
	Active  bool      `json:"active"`
	Balance float64   `json:"balance"`
	Tags    []string  `json:"tags"`
	Places  []address `json:"places"`
}

func (c *customer) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "id":
			c.ID = d.Int()
		case "name":
			c.Name = d.String()
		case "active":
			c.Active = d.Bool()
		case "balance":
			c.Balance = d.Float()
		case "tags":
			c.Tags = json.Slice(d, (*json.Decoder).String)
		case "places":
			c.Places = json.SliceOf[address](d)
		}
	})
}

func (c customer) EncodeJSON(e *json.Encoder) {
	e.Object(func() {
		e.Key("id").Int(c.ID)
		e.Key("name").String(c.Name)
		e.Key("active").Bool(c.Active)
		e.Key("balance").Float(c.Balance)
		e.Key("tags").Array(func() {
			for _, t := range c.Tags {
				e.String(t)
			}
		})
		e.Key("places").Array(func() {
			for _, p := range c.Places {
				e.Value(p)
			}
		})
	})
}

func TestDecodeMatchesStandardLibrary(t *testing.T) {
	inputs := []string{
		`{"id":7,"name":"Ana","active":true,"balance":-12.5e1,"tags":["a","b"],"places":[{"city":"Recife","zip":50000},{"city":"X","zip":null}]}`,
		` { "name" : "tab\there \"quoted\" \\ \/ \u00e9 \ud83d\ude00 \n" , "unknown" : { "deep" : [ 1 , [ 2 , { "x" : null } ] , "s" ] } , "id" : 0 } `,
		`{"tags":[],"places":[],"extra":[true,false,null,1.5,"x"]}`,
		`{"tags":null,"places":null}`,
		`{}`,
		`{"name":"lone surrogate \ud83d end"}`,
	}
	for _, in := range inputs {
		var want, got customer
		if err := stdjson.Unmarshal([]byte(in), &want); err != nil {
			t.Fatalf("bad test input %s: %v", in, err)
		}
		if err := json.Unmarshal(in, &got); err != nil {
			t.Errorf("Unmarshal(%s): %v", in, err)
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Unmarshal(%s)\n got: %+v\nwant: %+v", in, got, want)
		}
	}
}

func TestEncodeMatchesStandardLibrary(t *testing.T) {
	zip := 123
	values := []customer{
		{Tags: []string{}, Places: []address{}}, // nil slices are written as [], not null
		{ID: -3, Name: "quote \" slash \\ newline \n tab \t bell \a é 😀 </script>", Active: true, Balance: 0.1,
			Tags: []string{"", "x"}, Places: []address{{City: "A", Zip: &zip}, {City: "B"}}},
	}
	for _, v := range values {
		got := json.Marshal(v)
		var back, want customer
		if err := stdjson.Unmarshal([]byte(got), &back); err != nil {
			t.Fatalf("output is not valid JSON: %v\n%s", err, got)
		}
		std, _ := stdjson.Marshal(v)
		stdjson.Unmarshal(std, &want)
		if !reflect.DeepEqual(back, want) {
			t.Errorf("round trip\n got: %+v\nwant: %+v\njson: %s", back, want, got)
		}
		// And our own decoder reads our own output.
		var own customer
		if err := json.Unmarshal(got, &own); err != nil || !reflect.DeepEqual(own, want) {
			t.Errorf("own round trip: %v\n got: %+v\nwant: %+v", err, own, want)
		}
	}
}

func TestDecodeErrors(t *testing.T) {
	bad := map[string]string{
		``:                            "expected an object",
		`[]`:                          "expected an object",
		`{"id":"7"}`:                  "expected a number",
		`{"id":1.5}`:                  "expected an integer",
		`{"name":7}`:                  "expected a string",
		`{"active":1}`:                "expected a boolean",
		`{"name":"unterminated`:       "unterminated string",
		`{"name":"bad \q escape"}`:    "invalid escape",
		`{"name":"bad \u12G4"}`:       "invalid \\u escape",
		"{\"name\":\"raw\nnewline\"}": "control character",
		`{"id":1,}`:                   "expected a string",
		`{"id":1 "name":"x"}`:         "expected ',' or '}'",
		`{"tags":["a" "b"]}`:          "expected ',' or ']'",
		`{"id":1} trailing`:           "unexpected data after the value",
		`{"x":nul}`:                   "invalid value",
		`{"x":?}`:                     "expected a value",
		`{"id"}`:                      "expected ':'",
	}
	for in, want := range bad {
		var c customer
		err := json.Unmarshal(in, &c)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Unmarshal(%q) error = %v, want one containing %q", in, err, want)
		}
		if err != nil && !strings.Contains(err.Error(), "offset") {
			t.Errorf("error %q does not say where", err)
		}
		if stdjson.Valid([]byte(in)) && want != "expected an object" && !strings.HasPrefix(want, "expected a") {
			t.Errorf("%q is valid JSON but was rejected with %q", in, want)
		}
	}
}

func TestDeepNestingIsRejectedNotOverflowed(t *testing.T) {
	in := `{"x":` + strings.Repeat("[", 100000) + strings.Repeat("]", 100000) + `}`
	var c customer
	if err := json.Unmarshal(in, &c); err == nil || !strings.Contains(err.Error(), "nested too deeply") {
		t.Fatalf("error = %v, want nesting limit", err)
	}
}

func FuzzDecodeRejectsInvalidJSON(f *testing.F) {
	f.Add(`{"id":7,"name":"Ana","tags":["a"],"places":[{"city":"x","zip":1}]}`)
	f.Add(`{"name":"\u00e9\ud83d\ude00","balance":1e3}`)
	f.Fuzz(func(t *testing.T, in string) {
		var got customer
		err := json.Unmarshal(in, &got)
		if !stdjson.Valid([]byte(in)) {
			if err == nil {
				t.Fatalf("accepted invalid JSON: %q", in)
			}
			return
		}
		// Valid JSON may still be rejected for having another shape; values
		// are compared by the table tests, because the standard library
		// matches keys case-insensitively and this package does not.
	})
}
