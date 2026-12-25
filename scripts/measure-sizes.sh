#!/bin/sh
# Builds every size probe in benchmarks/sizes with TinyGo and prints the
# Brotli size of its WebAssembly binary and stylesheet, and what it adds to
# the base probe. Costs overlap: two families used together cost less than
# the sum of their rows, because they share code.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
command -v brotli >/dev/null || { echo "measure-sizes: the brotli tool is required" >&2; exit 1; }
go build -o .tools/sopro ./cmd/sopro
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT

size() { if [ -f "$1" ]; then brotli -q 11 -c "$1" | wc -c | tr -d ' '; else echo 0; fi; }

printf '%-10s %10s %10s %10s\n' probe wasm.br added css.br
base=0
for name in base reactive list layout button display theme dropdown dialog form table toast router json client admin; do
	.tools/sopro build -quiet -o "$out/$name" "./benchmarks/sizes/$name"
	wasm=$(size "$out/$name"/assets/app.*.wasm)
	css=$(size "$out/$name"/assets/styles.*.css)
	[ "$name" = base ] && base=$wasm
	printf '%-10s %10s %10s %10s\n' "$name" "$wasm" "$((wasm - base))" "$css"
done
