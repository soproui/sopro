// Package toolchain locates the pinned compilers used to build Sopro apps.
package toolchain

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// TinyGoVersion is the TinyGo release Sopro is developed and measured against.
const TinyGoVersion = "0.45.0"

// BinaryenVersion is the Binaryen release whose wasm-opt TinyGo is run with.
const BinaryenVersion = "133"

// FindTinyGo returns the tinygo binary to use: $SOPRO_TINYGO, then the pinned
// copy in a .tools directory at or above dir, then PATH.
func FindTinyGo(dir string) (string, error) {
	if p := os.Getenv("SOPRO_TINYGO"); p != "" {
		return p, nil
	}
	if p := findPinned(dir, filepath.Join("tinygo-"+TinyGoVersion, "bin", "tinygo")); p != "" {
		return p, nil
	}
	if p, err := exec.LookPath("tinygo"); err == nil {
		return p, nil
	}
	return "", errors.New("tinygo not found: install TinyGo " + TinyGoVersion + " (https://tinygo.org/getting-started/install/) and put it on PATH or in SOPRO_TINYGO; inside a Sopro checkout, run scripts/install-toolchain.sh")
}

// FindWasmOpt returns the pinned wasm-opt in a .tools directory at or above
// dir, or "" to let TinyGo look it up itself ($WASMOPT, then PATH).
func FindWasmOpt(dir string) string {
	if os.Getenv("WASMOPT") != "" {
		return ""
	}
	return findPinned(dir, filepath.Join("binaryen-"+BinaryenVersion, "bin", "wasm-opt"))
}

// findPinned looks for .tools/<rel> in dir and each of its parents and
// then, for applications that live outside a Sopro checkout, next to the
// Sopro module the application is built against.
func findPinned(dir, rel string) string {
	if p := findAbove(dir, rel); p != "" {
		return p
	}
	if mod := ModuleDir(dir); mod != "" {
		return findAbove(mod, rel)
	}
	return ""
}

// ModuleDir returns the directory of the Sopro module used by the Go module
// at dir, or "" when it cannot be determined.
func ModuleDir(dir string) string {
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/soproui/sopro")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func findAbove(dir, rel string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for d := abs; ; d = filepath.Dir(d) {
		p := filepath.Join(d, ".tools", rel)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		if d == filepath.Dir(d) {
			return ""
		}
	}
}

// Output runs a command and returns its trimmed standard output.
func Output(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	return strings.TrimSpace(string(out)), err
}
