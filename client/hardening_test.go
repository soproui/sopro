package client_test

import (
	"testing"
	"time"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/json"
)

func TestHardeningHeadPanicsOnSynchronousFetch(t *testing.T) {
	dom.Reset()
	dom.SetFetch(func(_ dom.Request, done func(dom.Response, error)) func() {
		done(dom.Response{Status: 200, Headers: [][2]string{{"content-length", "42"}}}, nil)
		return func() {}
	})
	api := client.New("/api")
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Head panicked: %v", r)
		}
	}()
	api.Head("/file", func(client.Headers, error) {})
}

func TestHardeningRetryFiresAfterCancelOnSync503(t *testing.T) {
	dom.Reset()
	attempts := 0
	dom.SetFetch(func(_ dom.Request, done func(dom.Response, error)) func() {
		attempts++
		done(dom.Response{Status: 503}, nil)
		return func() {}
	})
	api := client.New("/api")
	api.Retry = client.Retry{Times: 2, Wait: 100 * time.Millisecond}

	cancel := api.Do("GET", "/items", nil, func(error) {})
	cancel()
	dom.Advance(500)
	if attempts > 1 {
		t.Fatalf("retry fired %d requests after cancel()", attempts)
	}
}

type sampleObj struct{ Name string }

func (s *sampleObj) DecodeJSON(d *json.Decoder) {
	d.Object(func(k string) {
		if k == "name" {
			s.Name = d.String()
		}
	})
}

func TestHardeningOnErrorNotCalledOnDecodeError(t *testing.T) {
	dom.Reset()
	dom.SetFetch(func(_ dom.Request, done func(dom.Response, error)) func() {
		done(dom.Response{Status: 200, Body: "{bad json"}, nil)
		return func() {}
	})
	api := client.New("/api")
	onErrorCalled := false
	api.OnError = func(error) { onErrorCalled = true }

	client.Get[sampleObj](api, "/bad", func(sampleObj, error) {})
	if !onErrorCalled {
		t.Fatal("Client.OnError not called for DecodeError")
	}
}
