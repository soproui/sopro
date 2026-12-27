//go:build js && wasm

package main

import (
	"slices"
	"strconv"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/chart"
)

// Everything here stands for what a server would answer.

// account is a user, a group or a computer of the directory.
type account struct {
	ID                               int
	Name, Login, Kind, Folder, About string
	Active, Problem, System          bool
	LastLogon                        string
}

var accounts = reactive.NewSignalFunc(makeAccounts(), nil)

func makeAccounts() []account {
	var out []account
	add := func(name, login, kind, folder, about string) {
		id := len(out) + 1
		out = append(out, account{
			ID: id, Name: name, Login: login, Kind: kind, Folder: folder, About: about,
			Active: id%9 != 0, Problem: id%11 == 0, LastLogon: "2026-12-" + strconv.Itoa(10+id%17),
		})
	}
	for _, n := range []string{"Ana Lima", "Bruno Costa", "Carla Dias", "Davi Rocha", "Elisa Nunes", "Fabio Melo", "Gina Prado", "Hugo Reis", "Iris Faria", "Joao Braga", "Karen Luz", "Lucas Paz", "Marta Cruz", "Nuno Sales"} {
		add(n, loginOf(n), "user", "users", "Member of the staff")
	}
	for _, n := range []string{"Domain Admins", "Domain Users", "Accounting", "Backup Operators", "Support"} {
		add(n, loginOf(n), "group", "groups", "Security group")
	}
	for _, n := range []string{"RECEPTION-01", "DESIGN-02", "WAREHOUSE-03"} {
		add(n, n+"$", "computer", "computers", "Workstation")
	}
	add("SRV-MAIN", "SRV-MAIN$", "computer", "controllers", "Primary controller")
	add("Sales Team", "sales", "group", "sales", "Department group")
	add("Paula Vieira", "paula.vieira", "user", "sales", "Sales manager")
	add("Finance Team", "finance", "group", "finance", "Department group")
	add("Rui Castro", "rui.castro", "user", "finance", "Controller")
	add("krbtgt", "krbtgt", "user", "users", "Key distribution account")
	out[len(out)-1].System, out[len(out)-1].Active = true, false
	return out
}

func loginOf(name string) string {
	out := make([]byte, 0, len(name))
	for i := 0; i < len(name); i++ {
		switch c := name[i]; {
		case c == ' ':
			out = append(out, '.')
		case c >= 'A' && c <= 'Z':
			out = append(out, c+'a'-'A')
		default:
			out = append(out, c)
		}
	}
	return string(out)
}

// change applies fn to the account id.
func change(id int, fn func(*account)) {
	next := append([]account(nil), accounts.Get()...)
	for i := range next {
		if next[i].ID == id {
			fn(&next[i])
		}
	}
	accounts.Set(next)
}

// disable turns off the accounts given, in one change. A locked one that
// is disabled is no longer shown as locked.
func disable(ids []int) {
	next := append([]account(nil), accounts.Get()...)
	for i := range next {
		if slices.Contains(ids, next[i].ID) {
			next[i].Active, next[i].Problem = false, false
		}
	}
	accounts.Set(next)
	toasts.Success(itoa(len(ids)) + " disabled")
}

// memberOf are the groups an object of a kind belongs to.
func memberOf(kind string) []string {
	switch kind {
	case "group":
		return []string{"Users"}
	case "computer":
		return []string{"Domain Computers"}
	}
	return []string{"Domain Users", "Support"}
}

func remove(id int) {
	var next []account
	for _, a := range accounts.Get() {
		if a.ID != id {
			next = append(next, a)
		}
	}
	accounts.Set(next)
}

// departments answers the folders inside "Departments", after a while, as a
// server would.
func departments(_ string, done func([]ui.TreeNode, error)) func() {
	return dom.SetTimeout(300, func() {
		done([]ui.TreeNode{{ID: "sales", Label: "Sales", Icon: folderIcon}, {ID: "finance", Label: "Finance", Icon: folderIcon}}, nil)
	})
}

// ---- Readings and the log ----

const readings = 30

var (
	processor = reactive.NewSignalFunc[[]float64](nil, nil)
	memory    = reactive.NewSignalFunc[[]float64](nil, nil)
	network   = reactive.NewSignalFunc[[]float64](nil, nil)
	serverLog = ui.NewLog(500)
	seed      = 7
	clock     = 8 * 3600
)

// roll is a small generator of numbers that are the same on every run.
func roll(n int) int {
	seed = (seed*75 + 74) % 65537
	return seed % n
}

func stamp() string {
	two := func(n int) string {
		if n < 10 {
			return "0" + strconv.Itoa(n)
		}
		return strconv.Itoa(n)
	}
	clock++
	return two(clock/3600%24) + ":" + two(clock/60%60) + ":" + two(clock%60)
}

var events = []ui.LogLine{
	{Text: "smbd: session opened for ana.lima on share Projects"},
	{Text: "smbd: session closed for bruno.costa"},
	{Text: "kdc: ticket issued to RECEPTION-01$"},
	{Text: "dns: zone directory.example reloaded", Level: ui.LogDebug},
	{Text: "backup: snapshot of Accounting finished"},
	{Text: "disk: volume data is 82% full", Level: ui.LogWarning},
	{Text: "auth: wrong password for davi.rocha", Level: ui.LogWarning},
	{Text: "update: repository could not be reached", Level: ui.LogError},
}

func logEvents(n int) {
	lines := make([]ui.LogLine, n)
	for i := range lines {
		lines[i] = events[roll(len(events))]
		lines[i].Time = stamp()
	}
	serverLog.Add(lines...)
}

func read() {
	chart.Push(processor, float64(15+roll(50)), readings)
	chart.Push(memory, float64(55+roll(12)), readings)
	chart.Push(network, float64(5+roll(90)), readings)
}

// start fills the past and goes on reading.
func start(sc *reactive.Scope) {
	for range readings {
		read()
	}
	logEvents(120)
	ui.Every(sc, 2000, read)
	ui.Every(sc, 1500, func() { logEvents(1) })
}
