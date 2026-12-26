//go:build js && wasm

package main

//go:generate sopro generate codec

// Customer mirrors the resource of the example API. Its JSON codecs are in
// customer_json.go, written by `sopro generate codec`: Sopro does not use
// reflection (see docs/adr/0004-async-data-json-and-forms.md).
//
//sopro:json
type Customer struct {
	ID         int `json:",decode"`
	Name       string
	Email      string
	Plan       string
	Channel    string
	Notes      string
	Active     bool
	Newsletter bool
}
