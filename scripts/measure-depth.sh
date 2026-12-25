#!/bin/sh
# Finds how many nested components a callback can mount under TinyGo for a
# few goroutine stack sizes (docs/adr/0006). Needs Chrome; prints one line
# per stack size with the deepest nesting that mounted.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
chrome=${SOPRO_CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}
go build -o .tools/sopro ./cmd/sopro
out=$(mktemp -d)
trap 'kill "$server" 2>/dev/null; rm -rf "$out"' EXIT
port=8097

mounts() { # depth -> exit status 0 when the page reports it mounted
	# A page whose program crashed never finishes loading for headless
	# Chrome, so each attempt gets a time limit of its own.
	"$chrome" --headless=new --no-first-run --disable-extensions --user-data-dir="$out/profile" \
		--virtual-time-budget=2000 --dump-dom "http://127.0.0.1:$port/?n=$1" >"$out/dom" 2>/dev/null &
	pid=$!
	tries=0
	while kill -0 "$pid" 2>/dev/null && [ "$tries" -lt 40 ]; do
		sleep 0.25
		tries=$((tries + 1))
	done
	kill "$pid" 2>/dev/null || true
	wait "$pid" 2>/dev/null || true
	grep -q "data-mounted=\"$1\"" "$out/dom"
}

for size in ${SOPRO_STACK_SIZES:-64kb 128kb 256kb 512kb}; do
	.tools/sopro build -quiet -flags "-stack-size=$size" -o "$out/$size" ./benchmarks/depth
	.tools/sopro serve -addr "127.0.0.1:$port" "$out/$size" >/dev/null 2>&1 &
	server=$!
	sleep 1
	lo=0 hi=1
	while mounts "$hi" && [ "$hi" -lt 65536 ]; do lo=$hi hi=$((hi * 2)); done
	while [ $((hi - lo)) -gt 1 ]; do
		mid=$(((lo + hi) / 2))
		if mounts "$mid"; then lo=$mid; else hi=$mid; fi
	done
	printf 'stack %-6s deepest nesting mounted from a callback: %s\n' "$size" "$lo"
	kill "$server" 2>/dev/null
	wait "$server" 2>/dev/null || true
done
