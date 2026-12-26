package storage_test

import (
	"slices"
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/json"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/storage"
)

type filter struct {
	Search string
	Page   int
}

func (f filter) EncodeJSON(e *json.Encoder) {
	e.Object(func() {
		e.Key("search").String(f.Search)
		e.Key("page").Int(f.Page)
	})
}

func (f *filter) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "search":
			f.Search = d.String()
		case "page":
			f.Page = d.Int()
		default:
			d.Skip()
		}
	})
}

func TestBoxesKeepTheirNamespacesApart(t *testing.T) {
	for name, open := range map[string]func(string) *storage.Box{
		"local":   storage.Local,
		"session": storage.Session,
		"memory":  func(string) *storage.Box { return storage.Memory() },
	} {
		t.Run(name, func(t *testing.T) {
			dom.Reset()
			a, b := open("billing"), open("stock")
			if _, ok := a.Get("density"); ok {
				t.Fatal("found in an empty box")
			}
			if err := a.Set("density", "compact"); err != nil {
				t.Fatal(err)
			}
			a.Set("theme", "dark")
			b.Set("density", "roomy")
			if v, ok := a.Get("density"); !ok || v != "compact" {
				t.Fatalf("got %q, %v", v, ok)
			}
			keys := a.Keys()
			slices.Sort(keys)
			if !slices.Equal(keys, []string{"density", "theme"}) {
				t.Fatalf("keys = %v", keys)
			}
			a.Delete("theme")
			if _, ok := a.Get("theme"); ok {
				t.Fatal("still there after Delete")
			}
			a.Clear()
			if len(a.Keys()) != 0 {
				t.Fatalf("keys after Clear = %v", a.Keys())
			}
			if v, _ := b.Get("density"); v != "roomy" {
				t.Fatal("Clear reached another namespace")
			}
		})
	}
}

func TestLocalAndSessionAreDifferentPlaces(t *testing.T) {
	dom.Reset()
	storage.Local("app").Set("k", "local")
	storage.Session("app").Set("k", "session")
	if v, _ := storage.Local("app").Get("k"); v != "local" {
		t.Fatalf("local = %q", v)
	}
	if v, _ := dom.BoxGet(true, "app:k"); v != "session" {
		t.Fatalf("session = %q", v)
	}
}

func TestBoxSaysWhyItDidNotKeep(t *testing.T) {
	dom.Reset()
	box := storage.Local("app")
	box.Set("small", "x")
	dom.BoxRoom = 20
	if err := box.Set("large", "this text does not fit in what is left"); err != storage.ErrFull {
		t.Fatalf("err = %v, want ErrFull", err)
	}
	if v, _ := box.Get("small"); v != "x" {
		t.Fatal("what was there is gone")
	}
	dom.BoxesOff = true
	if err := box.Set("k", "v"); err != storage.ErrUnavailable {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
	if _, ok := box.Get("small"); ok || len(box.Keys()) != 0 {
		t.Fatal("a refused box reads as empty")
	}
}

func TestMigrateRunsOnceForEachOlderLayout(t *testing.T) {
	dom.Reset()
	box := storage.Local("app")
	box.Set("dense", "true")
	var seen []int
	two := func(from int) {
		seen = append(seen, from)
		if v, ok := box.Get("dense"); ok && v == "true" {
			box.Set("density", "compact")
		}
		box.Delete("dense")
	}
	box.Migrate(2, two)
	box.Migrate(2, two)
	if !slices.Equal(seen, []int{0}) {
		t.Fatalf("migrations = %v", seen)
	}
	if v, _ := box.Get("density"); v != "compact" {
		t.Fatalf("density = %q", v)
	}
	if keys := box.Keys(); !slices.Equal(keys, []string{"density"}) {
		t.Fatalf("keys = %v: the version is not one of them", keys)
	}
	box.Clear()
	box.Migrate(3, func(from int) { seen = append(seen, from) })
	storage.Local("app").Migrate(1, func(from int) { t.Fatal("a newer box is left alone") })
	if !slices.Equal(seen, []int{0, 2}) {
		t.Fatalf("migrations = %v: Clear keeps the version", seen)
	}
}

func TestReadAndWriteJSON(t *testing.T) {
	dom.Reset()
	box := storage.Session("list")
	if err := storage.Write(box, "filter", filter{"ana", 3}); err != nil {
		t.Fatal(err)
	}
	got, ok := storage.Read[filter](box, "filter")
	if !ok || got != (filter{"ana", 3}) {
		t.Fatalf("got %+v, %v", got, ok)
	}
	box.Set("filter", "{broken")
	if got, ok := storage.Read[filter](box, "filter"); ok || got != (filter{}) {
		t.Fatalf("broken JSON: got %+v, %v", got, ok)
	}
	if _, ok := storage.Read[filter](box, "absent"); ok {
		t.Fatal("found an absent key")
	}
}

func TestKeepTiesASignalToAKey(t *testing.T) {
	dom.Reset()
	box := storage.Local("app")
	sc := reactive.NewScope()
	density := reactive.NewSignal("comfortable")
	storage.Keep(sc, box, "density", density)
	if _, ok := box.Get("density"); ok {
		t.Fatal("the default was stored before anyone chose")
	}
	density.Set("compact")
	if v, _ := box.Get("density"); v != "compact" {
		t.Fatalf("stored = %q", v)
	}

	again := reactive.NewSignal("comfortable")
	storage.Keep(sc, box, "density", again)
	if again.Get() != "compact" {
		t.Fatalf("a new page starts with %q", again.Get())
	}
	sc.Dispose()
	density.Set("roomy")
	if v, _ := box.Get("density"); v != "compact" {
		t.Fatal("stored after the scope ended")
	}
}

func TestDatabase(t *testing.T) {
	dom.Reset()
	db := storage.Open("drafts")
	var failed error
	fail := func(err error) {
		if err != nil {
			failed = err
		}
	}
	db.Set("invoice/31", "thirty-one", fail)
	db.SetAll([][2]string{{"invoice/7", "seven"}, {"order/2", "two"}}, fail)
	db.Set("note", "n", nil)
	if failed != nil {
		t.Fatal(failed)
	}
	db.Get("invoice/31", func(v string, found bool, err error) {
		if v != "thirty-one" || !found || err != nil {
			t.Fatalf("got %q, %v, %v", v, found, err)
		}
	})
	db.Get("invoice/99", func(v string, found bool, err error) {
		if found || err != nil {
			t.Fatalf("absent: %q, %v, %v", v, found, err)
		}
	})
	db.Keys("invoice/", func(keys []string, err error) {
		if !slices.Equal(keys, []string{"invoice/31", "invoice/7"}) {
			t.Fatalf("keys = %v", keys)
		}
	})
	db.Delete("invoice/7", fail)
	db.Close()
	db.Keys("", func(keys []string, err error) {
		if !slices.Equal(keys, []string{"invoice/31", "note", "order/2"}) {
			t.Fatalf("after Close and Delete: %v", keys)
		}
	})
	storage.Open("other").Keys("", func(keys []string, err error) {
		if len(keys) != 0 {
			t.Fatalf("another database holds %v", keys)
		}
	})
	db.Clear(fail)
	db.Keys("", func(keys []string, err error) {
		if len(keys) != 0 || failed != nil {
			t.Fatalf("after Clear: %v, %v", keys, failed)
		}
	})
}

func TestDatabaseMigrates(t *testing.T) {
	dom.Reset()
	storage.Open("app").Set("name", "ana", nil)

	var seen []int
	open := func(version int) *storage.Database {
		return storage.Open("app").Migrate(version, func(old *storage.Database, from int, done func()) {
			seen = append(seen, from)
			old.Get("name", func(v string, found bool, _ error) {
				if !found {
					done()
					return
				}
				old.SetAll([][2]string{{"person/name", v}}, func(error) { old.Delete("name", func(error) { done() }) })
			})
		})
	}
	var keys []string
	open(1).Keys("", func(k []string, err error) { keys = k })
	if !slices.Equal(seen, []int{0}) || !slices.Equal(keys, []string{"person/name"}) {
		t.Fatalf("migrations %v, keys %v", seen, keys)
	}
	db := open(1)
	db.Clear(nil)
	db.Keys("", func(k []string, err error) { keys = k })
	open(2).Get("x", func(string, bool, error) {})
	if !slices.Equal(seen, []int{0, 1}) || len(keys) != 0 {
		t.Fatalf("migrations %v (Clear keeps the version), keys %v", seen, keys)
	}
}

func TestDatabaseSaysWhyItFailed(t *testing.T) {
	dom.Reset()
	db := storage.Open("app")
	db.Set("k", "v", nil)
	dom.DatabaseError = "QuotaExceededError: no room"
	var got error
	db.Set("k", "large", func(err error) { got = err })
	if got != storage.ErrFull {
		t.Fatalf("err = %v, want ErrFull", got)
	}
	dom.DatabaseError = "SecurityError: denied"
	calls := 0
	closed := storage.Open("blocked")
	closed.Get("k", func(_ string, found bool, err error) {
		calls++
		if err != storage.ErrUnavailable || found {
			t.Fatalf("err = %v", err)
		}
	})
	dom.DatabaseError = ""
	closed.Set("k", "v", func(err error) { got = err })
	closed.Get("k", func(v string, _ bool, err error) {
		calls++
		if v != "v" || err != nil {
			t.Fatalf("after the browser allowed it: %q, %v", v, err)
		}
	})
	if calls != 2 || got != nil {
		t.Fatalf("calls %d, err %v", calls, got)
	}
}

func TestCloseWhileOpeningStillLetsGo(t *testing.T) {
	dom.Reset()
	dom.HoldDatabases = true
	db := storage.Open("app")
	var keys []string
	db.Set("k", "v", nil)
	db.Keys("", func(k []string, err error) { keys = k })
	db.Close() // a page left before the browser opened the database
	dom.OpenHeldDatabases()
	if !slices.Equal(keys, []string{"k"}) {
		t.Fatalf("what was asked before Close was not done: %v", keys)
	}
	if dom.OpenDatabases != 0 {
		t.Fatalf("databases left open: %d", dom.OpenDatabases)
	}
	db.Get("k", func(v string, found bool, err error) {
		if v != "v" || err != nil {
			t.Fatalf("after Close it opens again: %q, %v", v, err)
		}
	})
	db.Close()
	db.Close()
	if dom.OpenDatabases != 0 {
		t.Fatalf("databases left open: %d", dom.OpenDatabases)
	}
}
