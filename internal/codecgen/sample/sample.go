// Package sample is a package with types marked for `sopro generate
// codec`. Its file of codecs is the one the generator writes, which the
// tests of codecgen check, and its own tests send each type through JSON
// and back.
package sample

import "github.com/soproui/sopro/client"

// Status is a named string.
type Status string

// Level is a named number.
type Level uint8

// Address is a struct inside another.
//
//sopro:json
type Address struct {
	Street, City string
	ZIPCode      string `json:"zip"`
}

// Audit is embedded: its fields are members of the object it is in.
type Audit struct {
	CreatedBy string
	Version   int `json:",decode"`
}

// Account has a field of every kind the generator writes.
//
//sopro:json
type Account struct {
	Audit
	ID          int64 `json:",decode"`
	Name        string
	HTTPStatus  int
	Balance     float64
	Rate        float32
	Level       Level
	Status      Status
	Active      bool
	Password    string   `json:",encode"`
	Nickname    string   `json:",omitempty"`
	Tags        []string `json:",omitempty"`
	Scores      []int
	Home        Address
	Work        *Address
	Limit       *int `json:",omitempty"`
	Others      []Address
	Matrix      [][]int
	Page        client.Page[Address] `json:",decode"`
	Secret      string               `json:"-"`
	unexported  string
	Line2, Line string
}

// Rules has maps, and lists where nil says something else than empty.
//
//sopro:json
type Rules struct {
	Labels map[string]string
	Levels map[Status]Level     `json:",omitempty"`
	Paths  map[string][]Address `json:",null"`
	Homes  map[string]*Address  `json:",omitempty"`
	Nested map[string]map[string]int
	Hidden []string `json:",null"`
}

// Totals is only read.
//
//sopro:json decode
type Totals struct {
	Count      int
	TotalCents int
}

// Login is only written.
//
//sopro:json encode
type Login struct{ Email, Password string }

// Empty has nothing to read or write.
//
//sopro:json
type Empty struct{}

func (a Account) keep() string { return a.unexported } // the field is used
