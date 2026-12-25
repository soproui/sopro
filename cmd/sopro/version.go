package main

import (
	"fmt"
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

func cmdVersion() {
	from := "built from a checkout"
	if v := releaseVersion(); v != "" {
		from = "release " + v
	}
	fmt.Printf("sopro %s (%s)\n%s %s/%s; builds with TinyGo %s and Binaryen %s\n",
		Version, from, runtime.Version(), runtime.GOOS, runtime.GOARCH,
		toolchain.TinyGoVersion, toolchain.BinaryenVersion)
}
