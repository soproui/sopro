//go:build js && wasm

// Command json is a size probe: the smallest program that uses one family
// of Sopro's API. scripts/measure-sizes.sh builds every probe and reports
// what each family adds to the empty program.
package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/json"
)

func main() {
	root, _ := dom.Query("#app")
	core.Mount(root, html.Div(html.Text(roundTrip())))
	select {}
}

type item struct {
	ID   int
	Name string
	Tags []string
	Rate float64
}

func (i *item) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "id":
			i.ID = d.Int()
		case "name":
			i.Name = d.String()
		case "tags":
			i.Tags = json.Slice(d, func(d *json.Decoder) string { return d.String() })
		case "rate":
			i.Rate = d.Float()
		}
	})
}

func (i item) EncodeJSON(e *json.Encoder) {
	e.Object(func() {
		e.Key("id").Int(i.ID)
		e.Key("name").String(i.Name)
		e.Key("rate").Float(i.Rate)
	})
}

func roundTrip() string {
	var i item
	if err := json.Unmarshal(`{"id":1,"name":"a","tags":["x"],"rate":1.5}`, &i); err != nil {
		return err.Error()
	}
	return json.Marshal(i)
}
