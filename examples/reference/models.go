//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/json"
)

// The types below mirror the resources of the example API
// (docs/reference-api.md). Their JSON codecs are written by hand: Sopro
// does not use reflection.

// Profile is the signed-in user.
type Profile struct {
	Name, Email, Role, Phone, Bio string
	NotifyEmail                   bool
}

func (p *Profile) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "name":
			p.Name = d.String()
		case "email":
			p.Email = d.String()
		case "role":
			p.Role = d.String()
		case "phone":
			p.Phone = d.String()
		case "bio":
			p.Bio = d.String()
		case "notify_email":
			p.NotifyEmail = d.Bool()
		default:
			d.Skip()
		}
	})
}

func (p Profile) EncodeJSON(e *json.Encoder) {
	e.Object(func() {
		e.Key("name").String(p.Name)
		e.Key("email").String(p.Email)
		e.Key("phone").String(p.Phone)
		e.Key("bio").String(p.Bio)
		e.Key("notify_email").Bool(p.NotifyEmail)
	})
}

// credentials is the body of POST /session. It exists only for the time of
// the request: the password is never kept, logged or stored.
type credentials struct{ Email, Password string }

func (c credentials) EncodeJSON(e *json.Encoder) {
	e.Object(func() {
		e.Key("email").String(c.Email)
		e.Key("password").String(c.Password)
	})
}

// Customer is one entry of /customers.
type Customer struct {
	ID                                int
	Name, Email, Plan, Channel, Notes string
	Active, Newsletter                bool
}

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
		default:
			d.Skip()
		}
	})
}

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

// Order is one entry of /orders. Money is an integer number of cents.
type Order struct {
	ID, CustomerID, Items, TotalCents int
	Number, Customer, Date, Status    string
}

func (o *Order) field(d *json.Decoder, key string) bool {
	switch key {
	case "id":
		o.ID = d.Int()
	case "customer_id":
		o.CustomerID = d.Int()
	case "items":
		o.Items = d.Int()
	case "total_cents":
		o.TotalCents = d.Int()
	case "number":
		o.Number = d.String()
	case "customer":
		o.Customer = d.String()
	case "date":
		o.Date = d.String()
	case "status":
		o.Status = d.String()
	default:
		return false
	}
	return true
}

func (o *Order) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		if !o.field(d, key) {
			d.Skip()
		}
	})
}

// Line is one line of an order.
type Line struct {
	Description         string
	Quantity, UnitCents int
}

func (l *Line) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "description":
			l.Description = d.String()
		case "quantity":
			l.Quantity = d.Int()
		case "unit_cents":
			l.UnitCents = d.Int()
		default:
			d.Skip()
		}
	})
}

// OrderDetail is what /orders/{id} returns: the order and its lines.
type OrderDetail struct {
	Order
	Lines []Line
}

func (o *OrderDetail) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch {
		case key == "lines":
			o.Lines = json.SliceOf[Line](d)
		case !o.Order.field(d, key):
			d.Skip()
		}
	})
}

// statusChange is the body of POST /orders/{id}/status.
type statusChange string

func (s statusChange) EncodeJSON(e *json.Encoder) {
	e.Object(func() { e.Key("status").String(string(s)) })
}

// Notification is one entry of /notifications.
type Notification struct {
	ID                int
	Title, Body, Date string
	Read              bool
}

func (n *Notification) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "id":
			n.ID = d.Int()
		case "title":
			n.Title = d.String()
		case "body":
			n.Body = d.String()
		case "date":
			n.Date = d.String()
		case "read":
			n.Read = d.Bool()
		default:
			d.Skip()
		}
	})
}

// Inbox is what every /notifications endpoint returns.
type Inbox struct {
	Items  []Notification
	Unread int
}

func (i *Inbox) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "items":
			i.Items = json.SliceOf[Notification](d)
		case "unread":
			i.Unread = d.Int()
		default:
			d.Skip()
		}
	})
}

// Document is a file kept by /files; its content is asked for apart.
type Document struct {
	ID, Size int
	Name     string
}

func (f *Document) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "id":
			f.ID = d.Int()
		case "name":
			f.Name = d.String()
		case "size":
			f.Size = d.Int()
		default:
			d.Skip()
		}
	})
}

// Documents is what /files returns.
type Documents struct{ Items []Document }

func (l *Documents) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "items":
			l.Items = json.SliceOf[Document](d)
		default:
			d.Skip()
		}
	})
}

// Summary is what /dashboard returns.
type Summary struct {
	Customers, ActiveCustomers, Orders, OpenOrders, RevenueCents int
	Recent                                                       []Order
}

func (s *Summary) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "customers":
			s.Customers = d.Int()
		case "active_customers":
			s.ActiveCustomers = d.Int()
		case "orders":
			s.Orders = d.Int()
		case "open_orders":
			s.OpenOrders = d.Int()
		case "revenue_cents":
			s.RevenueCents = d.Int()
		case "recent_orders":
			s.Recent = json.SliceOf[Order](d)
		default:
			d.Skip()
		}
	})
}

// ReportRow is one row of /reports/sales.
type ReportRow struct {
	Label              string
	Orders, TotalCents int
}

func (r *ReportRow) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "label":
			r.Label = d.String()
		case "orders":
			r.Orders = d.Int()
		case "total_cents":
			r.TotalCents = d.Int()
		default:
			d.Skip()
		}
	})
}

// Report is what /reports/sales returns.
type Report struct {
	Rows  []ReportRow
	Total ReportRow
}

func (r *Report) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "rows":
			r.Rows = json.SliceOf[ReportRow](d)
		case "total":
			r.Total.DecodeJSON(d)
		default:
			d.Skip()
		}
	})
}

// money formats an amount in cents, such as 1234550, as "$12,345.50". It
// works on integers from end to end, so no amount is ever rounded.
func money(cents int) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	whole := strconv.Itoa(cents / 100)
	var b []byte
	for i := 0; i < len(whole); i++ {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b = append(b, ',')
		}
		b = append(b, whole[i])
	}
	frac := strconv.Itoa(cents % 100)
	if len(frac) < 2 {
		frac = "0" + frac
	}
	return sign + "$" + string(b) + "." + frac
}

// count formats n with its noun: "1 order", "3 orders".
func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}
