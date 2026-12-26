// Command sopro builds, serves and measures Sopro applications.
package main

import (
	"fmt"
	"os"
)

const usage = `sopro — tooling for Sopro UI

Usage:
  sopro new   [-module path] [-sopro dir] <directory>
  sopro dev   [-addr 127.0.0.1:8080] [-compiler tinygo|go] [-proxy URL] [-proxy-prefix /api/] [package]
  sopro build [-compiler tinygo|go] [-o dist] [-title text] [-lang en] [-base /] [-fallback 404.html] [-precompress] [-flags "..."] [package]
  sopro serve [-addr 127.0.0.1:8080] [-base /] [dir]
  sopro size  [-json] [-budget-kb N] [dir]
  sopro audit [dir]
  sopro generate codec [-check] [package]
  sopro test  [-browser] [go test arguments]
  sopro bench [-compilers tinygo,go] [-browser chrome] [-runs 5] [-o results.json]
  sopro version
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "build":
		err = cmdBuild(os.Args[2:])
	case "new":
		err = cmdNew(os.Args[2:])
	case "dev":
		err = cmdDev(os.Args[2:])
	case "audit":
		err = cmdAudit(os.Args[2:])
	case "test":
		err = cmdTest(os.Args[2:])
	case "bench":
		err = cmdBench(os.Args[2:])
	case "serve":
		err = cmdServe(os.Args[2:])
	case "size":
		err = cmdSize(os.Args[2:])
	case "generate":
		err = cmdGenerate(os.Args[2:])
	case "version", "-v", "--version":
		cmdVersion()
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "sopro: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "sopro:", err)
		os.Exit(1)
	}
}
