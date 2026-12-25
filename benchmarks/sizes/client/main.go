//go:build js && wasm

// Command client is a size probe: the smallest program that uses one family
// of Sopro's API. scripts/measure-sizes.sh builds every probe and reports
// what each family adds to the empty program.
package main

import (
	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/json"
	"github.com/soproui/sopro/reactive"
)

func main() {
	root, _ := dom.Query("#app")
	core.Mount(root, load())
	select {}
}

type item struct{ Name string }

func (i *item) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		if key == "name" {
			i.Name = d.String()
		}
	})
}

func load() core.Component {
	api := client.New("/api")
	q := reactive.NewSignal(client.Query{Page: 1})
	r := client.NewResource(nil, func(done func(client.Page[item], error)) func() {
		return client.Get(api, "/items?"+q.Get().Encode(), done)
	}, q)
	return html.Div(html.TextFunc(r.Data(), func(p client.Page[item]) string {
		if len(p.Items) == 0 {
			return ""
		}
		return p.Items[0].Name
	}))
}
