//go:build js && wasm

package main

import "github.com/soproui/sopro/json"

// Customer mirrors the resource of the example API. Its JSON codecs are
// written by hand: Sopro does not use reflection (see docs/adr/0004-async-data-json-and-forms.md).
type Customer struct {
	ID         int
	Name       string
	Email      string
	Plan       string
	Channel    string
	Notes      string
	Active     bool
	Newsletter bool
}

// DecodeJSON implements json.Unmarshaler.
func (c *Customer) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "id":
			c.ID = d.Int()
		case "name":
			c.Name = d.String()
		case "email":
			c.Email = d.String()
		case "plan":
			c.Plan = d.String()
		case "channel":
			c.Channel = d.String()
		case "notes":
			c.Notes = d.String()
		case "active":
			c.Active = d.Bool()
		case "newsletter":
			c.Newsletter = d.Bool()
		}
	})
}

// EncodeJSON implements json.Marshaler.
func (c Customer) EncodeJSON(e *json.Encoder) {
	e.Object(func() {
		e.Key("name").String(c.Name)
		e.Key("email").String(c.Email)
		e.Key("plan").String(c.Plan)
		e.Key("channel").String(c.Channel)
		e.Key("notes").String(c.Notes)
		e.Key("active").Bool(c.Active)
		e.Key("newsletter").Bool(c.Newsletter)
	})
}
