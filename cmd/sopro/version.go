package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/soproui/sopro"
	"github.com/soproui/sopro/internal/toolchain"
)

// Version is the release this source belongs to.
const Version = sopro.Version

// buildVersion can be set at link time (-ldflags "-X main.buildVersion=v0.1.0")
// by packagers whose builds carry no module information.
var buildVersion string

// releaseVersion returns the module version this binary was installed from,
// such as "v0.1.0", or "" for a build from a checkout.
func releaseVersion() string {
	v := buildVersion
	if v == "" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Path == "github.com/soproui/sopro" {
			v = info.Main.Version
		}
	}
	// A checkout reports "(devel)" or a pseudo-version of a commit that may
	// not exist anywhere else, sometimes marked "+dirty".
	if !strings.HasPrefix(v, "v") || strings.Contains(v, "+") || strings.Count(v, "-") >= 2 {
		return ""
	}
	return v
}

// warnVersion says so when the application asks for another release of Sopro
// than this command is: the styles, the script and the worker it writes are
// those of its own release.
func warnVersion(pkgDir string) {
	mine := releaseVersion()
	if mine == "" {
		return
	}
	list := exec.Command("go", "list", "-m", "-f", "{{if not .Replace}}{{.Version}}{{end}}", "github.com/soproui/sopro")
	list.Dir = pkgDir
	out, err := list.Output()
	if err != nil {
		return
	}
	if warning := versionWarning(mine, strings.TrimSpace(string(out))); warning != "" {
		fmt.Fprintln(os.Stderr, warning)
	}
}

func versionWarning(mine, theirs string) string {
	if theirs == "" || theirs == mine {
		return ""
	}
	return fmt.Sprintf("sopro: warning: this command is %s and the application uses Sopro %s; install the same with\n  go install github.com/soproui/sopro/cmd/sopro@%s", mine, theirs, theirs)
}

func cmdVersion() {
	from := "built from a checkout"
	if v := releaseVersion(); v != "" {
		from = "release " + v
	}
	fmt.Printf("sopro %s (%s)\n%s %s/%s; builds with TinyGo %s and Binaryen %s\n",
		Version, from, runtime.Version(), runtime.GOOS, runtime.GOARCH,
		toolchain.TinyGoVersion, toolchain.BinaryenVersion)
}
