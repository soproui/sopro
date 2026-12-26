//go:build js && wasm

package main

import "strconv"

//go:generate sopro generate codec

// The types below mirror the resources of the example API
// (docs/reference-api.md). Their JSON codecs are in models_json.go, written
// by `sopro generate codec` from the marks above each type: Sopro does not
// use reflection.

// Profile is the signed-in user. The role is the server's to say.
//
//sopro:json
type Profile struct {
	Name, Email string
	Role        string `json:",decode"`
	Phone, Bio  string
	NotifyEmail bool
}

// credentials is the body of POST /session. It exists only for the time of
// the request: the password is never kept, logged or stored.
//
//sopro:json encode
type credentials struct{ Email, Password string }

// Customer is one entry of /customers.
//
//sopro:json
type Customer struct {
	ID                                int `json:",decode"`
	Name, Email, Plan, Channel, Notes string
	Active, Newsletter                bool
}

// Order is one entry of /orders. Money is an integer number of cents.
//
//sopro:json decode
type Order struct {
	ID, CustomerID, Items, TotalCents int
	Number, Customer, Date, Status    string
}

// Line is one line of an order.
//
//sopro:json decode
type Line struct {
	Description         string
	Quantity, UnitCents int
}

// OrderDetail is what /orders/{id} returns: the order and its lines.
//
//sopro:json decode
type OrderDetail struct {
	Order
	Lines []Line
}

// statusChange is the body of POST /orders/{id}/status.
//
//sopro:json encode
type statusChange struct{ Status string }

// Notification is one entry of /notifications.
//
//sopro:json decode
type Notification struct {
	ID                int
	Title, Body, Date string
	Read              bool
}

// Inbox is what every /notifications endpoint returns.
//
//sopro:json decode
type Inbox struct {
	Items  []Notification
	Unread int
}

// Document is a file kept by /files; its content is asked for apart.
//
//sopro:json decode
type Document struct {
	ID, Size int
	Name     string
}

// Documents is what /files returns.
//
//sopro:json decode
type Documents struct{ Items []Document }

// Summary is what /dashboard returns.
//
//sopro:json decode
type Summary struct {
	Customers, ActiveCustomers, Orders, OpenOrders, RevenueCents int
	Recent                                                       []Order `json:"recent_orders"`
}

// ReportRow is one row of /reports/sales.
//
//sopro:json decode
type ReportRow struct {
	Label              string
	Orders, TotalCents int
}

// Report is what /reports/sales returns.
//
//sopro:json decode
type Report struct {
	Rows  []ReportRow
	Total ReportRow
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
