# Third-party notices

Sopro's own code is under the MIT license (see [LICENSE](LICENSE)). The Go module has no dependencies outside the Go standard library.

## Distributed with every built application

`sopro build` copies one third-party file, unmodified, into the output as `assets/runtime.<hash>.js`:

| File | Origin | License |
|---|---|---|
| `wasm_exec.js` (TinyGo build) | The Go Authors, modified by the TinyGo authors; shipped with TinyGo in `targets/wasm_exec.js` | BSD 3-Clause |
| `wasm_exec.js` (standard Go build) | The Go Authors; shipped with Go in `lib/wasm/wasm_exec.js` | BSD 3-Clause |

The file keeps its copyright header. Applications that redistribute a build should include the Go license text, available at <https://go.dev/LICENSE>.

The compiled `app.<hash>.wasm` contains parts of the Go standard library (BSD 3-Clause) and, in TinyGo builds, of the TinyGo runtime (BSD 3-Clause).

## Used to build, not distributed

| Tool | Version | License | Use |
|---|---|---|---|
| Go | 1.27 | BSD 3-Clause | Compiler, standard library, test runner |
| TinyGo | 0.45.0 | BSD 3-Clause, with LLVM under Apache 2.0 with LLVM exceptions | Production compiler |
| Binaryen (`wasm-opt`) | 133 | Apache 2.0 | Optimizer run by TinyGo |
| Brotli command-line tool | system | MIT | Size measurement and `-precompress` |

`scripts/install-toolchain.sh` downloads TinyGo and Binaryen from their official GitHub releases and verifies each archive against a pinned SHA-256 digest.

## Not used

No JavaScript framework or library, no CSS framework, no icon pack and no font is included. The icons in `ui/icons` are original drawings. `sopro audit` checks a build output for anything else.
