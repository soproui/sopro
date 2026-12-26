package storage

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/dom"
)

// versionKey is where a database keeps the layout it holds. No key of the
// application sorts before it.
const versionKey = "\x00version"

// Database is a store of texts under keys in IndexedDB. Nothing in it makes
// the page wait: every method returns at once and answers through its
// callback, which may be nil when the answer does not matter.
type Database struct {
	name    string
	db      dom.Database
	ready   bool
	opening bool
	closing bool // Close was called while it was opening
	waiting []func(error)
	version int
	change  func(old *Database, from int, done func())
}

// Open returns the database called name. The name is the namespace: one
// database for each application, or part of one, on the origin. It is
// opened, and made when new, by the first thing asked of it.
//
//	drafts := storage.Open("billing-drafts")
//	drafts.Set("invoice/31", text, nil)
func Open(name string) *Database { return &Database{name: name} }

// Migrate is Box.Migrate for a database, and is for the line right after
// Open. change is given the database, the version it holds and a function
// to call when it is done, since what it does takes time; what the
// application asks meanwhile waits.
func (d *Database) Migrate(version int, change func(old *Database, from int, done func())) *Database {
	d.version, d.change = version, change
	return d
}

// run does op with the database open, or tells it why it is not.
func (d *Database) run(op func(err error)) {
	if d.ready {
		op(nil)
		return
	}
	d.waiting = append(d.waiting, op)
	if d.opening {
		return
	}
	d.opening = true
	dom.OpenDatabase(d.name, func(db dom.Database, err error) {
		if err != nil {
			d.flush(ErrUnavailable)
			return
		}
		d.db = db
		if d.change == nil {
			d.flush(nil)
			return
		}
		old := &Database{name: d.name, db: db, ready: true}
		old.Get(versionKey, func(v string, _ bool, err error) {
			from, _ := strconv.Atoi(v)
			if err != nil || from >= d.version {
				d.flush(err)
				return
			}
			d.change(old, from, func() {
				old.Set(versionKey, strconv.Itoa(d.version), d.flush)
			})
		})
	})
}

func (d *Database) flush(err error) {
	d.ready, d.opening = err == nil, false
	waiting := d.waiting
	d.waiting = nil
	for _, op := range waiting {
		op(err)
	}
	if d.closing {
		d.closing = false
		d.Close()
	}
}

func (d *Database) ask(op, key string, put [][2]string, done func([]string, error)) {
	d.run(func(err error) {
		if err != nil {
			done(nil, err)
			return
		}
		d.db.Ask(op, key, put, func(values []string, err error) {
			if err != nil && strings.HasPrefix(err.Error(), "QuotaExceededError") {
				err = ErrFull
			}
			done(values, err)
		})
	})
}

func (d *Database) write(op, key string, put [][2]string, done func(error)) {
	d.ask(op, key, put, func(_ []string, err error) {
		if done != nil {
			done(err)
		}
	})
}

// Get reads the text under key, and reports whether there is one.
func (d *Database) Get(key string, done func(value string, found bool, err error)) {
	d.ask("get", key, nil, func(values []string, err error) {
		if len(values) == 0 {
			done("", false, err)
		} else {
			done(values[0], true, nil)
		}
	})
}

// Set keeps a text under key.
func (d *Database) Set(key, value string, done func(error)) {
	d.write("put", "", [][2]string{{key, value}}, done)
}

// SetAll keeps every pair of key and text, all of them or, when it fails,
// none.
func (d *Database) SetAll(pairs [][2]string, done func(error)) { d.write("put", "", pairs, done) }

// Delete forgets a key.
func (d *Database) Delete(key string, done func(error)) { d.write("delete", key, nil, done) }

// Keys lists, in order, the keys that start with prefix; all of them when
// it is empty. Keys written as paths, "invoice/31", make each kind of
// thing a prefix.
func (d *Database) Keys(prefix string, done func(keys []string, err error)) {
	d.ask("keys", prefix, nil, func(keys []string, err error) {
		if len(keys) > 0 && keys[0] == versionKey {
			keys = keys[1:]
		}
		done(keys, err)
	})
}

// Clear forgets every key.
func (d *Database) Clear(done func(error)) {
	d.Get(versionKey, func(version string, found bool, err error) {
		if err != nil {
			if done != nil {
				done(err)
			}
			return
		}
		d.write("clear", "", nil, func(err error) {
			if err == nil && found {
				d.Set(versionKey, version, done)
			} else if done != nil {
				done(err)
			}
		})
	})
}

// Close lets go of the database, which the browser needs before another
// tab may delete it. What is asked next opens it again.
func (d *Database) Close() {
	if d.ready {
		d.ready = false
		d.db.Close()
	} else if d.opening {
		d.closing = true // once it is open and what waits was asked
	}
}
