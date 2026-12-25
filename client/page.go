package client

import (
	"strconv"

	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/internal/urlenc"
	"github.com/soproui/sopro/json"
)

// Page is one page of a server-side list, as returned by an endpoint that
// follows Sopro's paging contract:
//
//	{"items": [...], "total": 57, "page": 2, "page_size": 10}
type Page[T any] struct {
	Items    []T
	Total    int // items in the whole list, across pages
	Page     int // 1-based
	PageSize int
}

// Pages returns the number of pages, at least 1.
func (p Page[T]) Pages() int { return PageCount(p.Total, p.PageSize) }

// PageCount returns how many pages hold total items, at least 1.
func PageCount(total, pageSize int) int {
	if total <= 0 || pageSize <= 0 {
		return 1
	}
	return (total + pageSize - 1) / pageSize
}

// DecodeJSON implements json.Unmarshaler. *T must implement
// json.Unmarshaler too; otherwise the items are skipped.
func (p *Page[T]) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "items":
			p.Items = json.Slice(d, func(d *json.Decoder) T {
				var v T
				if u, ok := any(&v).(json.Unmarshaler); ok {
					u.DecodeJSON(d)
				} else {
					d.Skip()
				}
				return v
			})
		case "total":
			p.Total = d.Int()
		case "page":
			p.Page = d.Int()
		case "page_size":
			p.PageSize = d.Int()
		}
	})
}

// Query is the request side of the paging contract: which page, how it is
// sorted and what is searched. It is comparable, so it can live in a signal
// and drive a Resource.
type Query struct {
	Page     int    // 1-based; 0 means 1
	PageSize int    // 0 leaves the server default
	Search   string // free text
	Sort     string // field name
	Desc     bool   // descending order
}

// Encode returns the query string, without "?":
// page=2&page_size=10&q=ana&sort=name&order=desc. Zero fields are left out.
func (q Query) Encode() string {
	var b []byte
	add := func(name, value string) {
		if len(b) > 0 {
			b = append(b, '&')
		}
		b = append(append(append(b, name...), '='), urlenc.Escape(value)...)
	}
	if q.Page > 1 {
		add("page", strconv.Itoa(q.Page))
	}
	if q.PageSize > 0 {
		add("page_size", strconv.Itoa(q.PageSize))
	}
	if q.Search != "" {
		add("q", q.Search)
	}
	if q.Sort != "" {
		add("sort", q.Sort)
		if q.Desc {
			add("order", "desc")
		}
	}
	return string(b)
}

// ParseQuery reads a Query from a raw query string, the inverse of Encode.
// It lets a list keep its state in the URL.
func ParseQuery(raw string) Query {
	q := Query{
		Search: urlenc.Value(raw, "q"),
		Sort:   urlenc.Value(raw, "sort"),
		Desc:   urlenc.Value(raw, "order") == "desc",
	}
	q.Page, _ = num.Atoi(urlenc.Value(raw, "page"))
	q.PageSize, _ = num.Atoi(urlenc.Value(raw, "page_size"))
	if q.Page < 1 {
		q.Page = 0
	}
	if q.PageSize < 1 {
		q.PageSize = 0
	}
	return q
}
