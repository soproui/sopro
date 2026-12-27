package storage_test

import (
	"slices"
	"testing"

	"github.com/soproui/sopro/storage"
)

func TestHardeningMemoryBoxMigrateLeaksVersionKeyAndResetsOnClear(t *testing.T) {
	box := storage.Memory()
	runs := 0
	box.Migrate(1, func(int) { runs++ })
	if keys := box.Keys(); slices.Contains(keys, "#version") {
		t.Errorf("a: Keys() leaked #version: %v", keys)
	}
	box.Clear()
	box.Migrate(1, func(int) { runs++ })
	if runs != 1 {
		t.Fatalf("b: Clear() wiped version; Migrate ran %d times", runs)
	}
}
