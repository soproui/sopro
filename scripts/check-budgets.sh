#!/bin/sh
# Builds the reference applications with TinyGo and fails when one exceeds
# its transfer budget (specification, section 12) or when its output holds
# anything Sopro did not generate. CI runs this on every change.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
go build -o .tools/sopro ./cmd/sopro
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT

check() { # package budget-kb
	name=$(basename "$1")
	.tools/sopro build -quiet -o "$out/$name" "./$1"
	total=$(.tools/sopro size -budget-kb "$2" "$out/$name" | tail -1 | awk '{print $NF}')
	.tools/sopro audit "$out/$name" >/dev/null
	printf '%-18s %8s bytes (budget %s KB)\n' "$1" "$total" "$2"
}

check examples/counter 100
check examples/hello 100
check examples/layout 100
check examples/crud 300
check examples/admin 500
check examples/reference 500
check examples/console 500
# The tutor shows every component on one site, so it is the largest thing
# built here and grows with the catalog. Its budget only keeps it from
# growing unnoticed; the ones above are what an application is held to.
# It was 1000 KB up to v0.4.1 and 1500 up to v0.4.6, raised when the catalog
# reached it.
check docs/site 1600
echo "all budgets met; all outputs audited"
