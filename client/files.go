package client

import (
	"strings"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/json"
	"github.com/soproui/sopro/reactive"
)

// Transfer is a file on its way to the server.
type Transfer struct {
	progress *reactive.Signal[int]
	fields   [][2]string
	call     call
	start    func() // cancels the start, until the transfer starts
}

// Upload sends a file to path, as the field "file" of a form
// (multipart/form-data, method POST), and calls done when the server has
// answered:
//
//	up := client.Upload(api, "/customers/7/files", file, func(err error) { ... })
//	ui.ProgressBar(up.Progress())
//	ui.Button("Cancel").OnClick(up.Cancel)
//
// The client's OnRequest, OnError and Timeout apply. The transfer starts
// when the code that called Upload has returned, which leaves room for
// Field.
func Upload(c *Client, path string, file dom.File, done func(error)) *Transfer {
	return upload(c, path, file, func(_ string, err error) { done(err) })
}

// UploadTo is Upload for a server that answers with JSON, decoded into a T
// as Send does.
func UploadTo[T any, P interface {
	*T
	json.Unmarshaler
}](c *Client, path string, file dom.File, done func(T, error)) *Transfer {
	return upload(c, path, file, func(text string, err error) {
		var v T
		if err == nil && strings.TrimSpace(text) != "" {
			if derr := json.Unmarshal(text, P(&v)); derr != nil {
				var zero T
				v, err = zero, c.undecoded(derr)
			}
		}
		done(v, err)
	})
}

func upload(c *Client, path string, file dom.File, done func(string, error)) *Transfer {
	t := &Transfer{progress: reactive.NewSignal(0)}
	t.call = call{client: c, abort: func() {}}
	t.call.done = func(body string, err error) {
		if err == nil {
			t.progress.Set(100)
		}
		done(body, err)
	}
	t.start = dom.SetTimeout(0, func() {
		t.start = nil
		req := c.request("POST", path)
		if c.OnRequest != nil {
			c.OnRequest(&req)
		}
		t.call.wait()
		t.call.abort = dom.SendFile(req, t.fields, "file", file, func(sent, total int64) {
			if total > 0 {
				t.progress.Set(int(sent * 100 / total))
			}
			t.call.wait() // it is moving
		}, t.call.answer)
	})
	return t
}

// Field adds a value sent in the form along with the file. It is for the
// lines right after Upload: the form leaves when that code returns.
func (t *Transfer) Field(name, value string) *Transfer {
	t.fields = append(t.fields, [2]string{name, value})
	return t
}

// Progress is how much of the file has left the browser, from 0 to 100. A
// small file can be all gone before the server answers: the file is with
// the server when done is called without an error.
func (t *Transfer) Progress() reactive.Value[int] { return t.progress }

// Cancel stops the transfer; done is not called then. It does nothing once
// the transfer has ended.
func (t *Transfer) Cancel() {
	if t.start != nil {
		t.start()
		t.start = nil
	}
	t.call.cancel()
}

// Download requests path and gives the answer to the user as a file called
// name, through the browser's own downloads:
//
//	client.Download(api, "/reports/sales.pdf", "sales.pdf", func(err error) { ... })
//
// It is for files that need what the client adds to a request, such as an
// Authorization header; a file anyone may fetch is better served by a link.
// The whole file goes through the memory of the page, and the Timeout of
// the client is for all of it.
//
// done is called once, unless the returned cancel function is called first.
func Download(c *Client, path, name string, done func(error)) (cancel func()) {
	req := c.request("GET", path)
	req.Headers = nil
	if c.OnRequest != nil {
		c.OnRequest(&req)
	}
	k := &call{client: c, file: true, done: func(_ string, err error) { done(err) }}
	k.wait()
	k.abort = dom.Save(req, name, k.answer)
	return k.cancel
}
