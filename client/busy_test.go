package client_test

import (
	"testing"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/dom"
)

func TestBusy(t *testing.T) {
	s := newServer(t)
	api := client.New("/api")
	early := client.Get(api, "/early", func(customer, error) {}) // before anyone asked
	busy := api.Busy()
	if busy.Get() || api.Busy() != busy {
		t.Fatal("busy with nothing it counts")
	}
	client.Get(api, "/1", func(customer, error) {
		if busy.Get() {
			t.Error("still busy when the answer is given")
		}
	})
	cancel := client.Get(api, "/2", func(customer, error) {})
	early()
	if !busy.Get() {
		t.Fatal("not busy")
	}
	cancel()
	cancel()
	if !busy.Get() {
		t.Fatal("one is still on its way")
	}
	s.pending[1].done(dom.Response{Status: 200, Body: "{}"}, nil)
	if busy.Get() {
		t.Fatal("busy with nothing on its way")
	}
}
