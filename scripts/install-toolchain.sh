#!/bin/sh
# Installs the pinned TinyGo and Binaryen (wasm-opt) into .tools/ at the
# repository root. Nothing is installed system-wide. Archives are verified
# against the SHA-256 digests published with each release.
set -eu

TINYGO_VERSION=0.45.0
BINARYEN_VERSION=133

root=$(cd "$(dirname "$0")/.." && pwd)
tools="$root/.tools"
platform="$(uname -s)-$(uname -m)"

case "$platform" in
Darwin-arm64)
	tinygo_url="https://github.com/tinygo-org/tinygo/releases/download/v$TINYGO_VERSION/tinygo$TINYGO_VERSION.darwin-arm64.tar.gz"
	tinygo_sha=3feb25a3f5c0a9f95351724bd587611ff80fba29a6e26100d777ff8fe5c513a7
	binaryen_url="https://github.com/WebAssembly/binaryen/releases/download/version_$BINARYEN_VERSION/binaryen-version_$BINARYEN_VERSION-arm64-macos.tar.gz"
	binaryen_sha=ad66da82ac13f163e424b1643f16c6dfcccc98b5966296b43e52d3cab04f84a8
	;;
Linux-x86_64)
	tinygo_url="https://github.com/tinygo-org/tinygo/releases/download/v$TINYGO_VERSION/tinygo$TINYGO_VERSION.linux-amd64.tar.gz"
	tinygo_sha=a8557e525b8b125b02ca52b6ece5ec3bd9bda8e6d9a04321a3b3a9c5c82bc8a8
	binaryen_url="https://github.com/WebAssembly/binaryen/releases/download/version_$BINARYEN_VERSION/binaryen-version_$BINARYEN_VERSION-x86_64-linux.tar.gz"
	binaryen_sha=2dc9c7813f5375db93d96ead4b78222fcc3e2677bbb832297af4797782a37489
	;;
Linux-aarch64 | Linux-arm64)
	tinygo_url="https://github.com/tinygo-org/tinygo/releases/download/v$TINYGO_VERSION/tinygo$TINYGO_VERSION.linux-arm64.tar.gz"
	tinygo_sha=20884c786bd891a6dc7f195d9fd71ddf2a9554039a039d9d5b986667cfb81576
	binaryen_url="https://github.com/WebAssembly/binaryen/releases/download/version_$BINARYEN_VERSION/binaryen-version_$BINARYEN_VERSION-aarch64-linux.tar.gz"
	binaryen_sha=89c07ea56faf38d0fbecf36ca8ec0721756716185f265b568e133d427f299bf8
	;;
*)
	echo "install-toolchain: no pinned digests for $platform yet." >&2
	echo "Add the release URLs and SHA-256 digests for this platform to $0." >&2
	exit 1
	;;
esac

install() { # name-version url sha256
	dest="$tools/$1"
	if [ -d "$dest" ]; then
		echo "$1 already installed"
		return
	fi
	tmp=$(mktemp -d "$tools/.download.XXXXXX")
	trap 'rm -rf "$tmp"' EXIT
	echo "downloading $1"
	curl -fsSL -o "$tmp/archive.tar.gz" "$2"
	if command -v sha256sum >/dev/null 2>&1; then
		actual=$(sha256sum "$tmp/archive.tar.gz" | cut -d' ' -f1)
	else
		actual=$(shasum -a 256 "$tmp/archive.tar.gz" | cut -d' ' -f1)
	fi
	if [ "$actual" != "$3" ]; then
		echo "install-toolchain: checksum mismatch for $1" >&2
		echo "  expected $3" >&2
		echo "  actual   $actual" >&2
		exit 1
	fi
	mkdir "$tmp/out"
	tar -xzf "$tmp/archive.tar.gz" -C "$tmp/out" --strip-components=1
	mv "$tmp/out" "$dest"
	rm -rf "$tmp"
	trap - EXIT
	echo "installed $dest"
}

mkdir -p "$tools"
install "tinygo-$TINYGO_VERSION" "$tinygo_url" "$tinygo_sha"
install "binaryen-$BINARYEN_VERSION" "$binaryen_url" "$binaryen_sha"
