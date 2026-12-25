# Contributing

Sopro is a research project maintained in spare time. Issues and pull requests are welcome; answers may take a while.

## Before a pull request

Open an issue first for anything larger than a fix: the API is not stable and a design may already be planned or rejected (see [docs/backlog.md](docs/backlog.md) and the [decision records](docs/adr)).

```sh
./scripts/install-toolchain.sh                   # pinned TinyGo and Binaryen into .tools/
gofmt -l .                                       # must print nothing
go vet ./... && GOOS=js GOARCH=wasm go build ./...
go test ./...
go test -tags browser ./tests/browser -v         # needs Chrome
./scripts/check-budgets.sh                       # needs the brotli tool
```

CI runs the same commands.

## What a change needs

- **Tests.** Behavior is tested natively on the in-memory DOM; anything that depends on layout, focus or a browser API also gets a check in `tests/browser/scenarios`.
- **TinyGo first.** The code must build with the pinned TinyGo. Reflection, `fmt` and `encoding/json` stay out of the packages an application imports.
- **Size.** `scripts/check-budgets.sh` must pass. If a change grows an example, say by how much and why.
- **No JavaScript dependencies.** The bridge is plain JavaScript written here. `sopro audit` enforces this on every build.
- **Accessibility.** Prefer native elements. New interactive components need keyboard behavior and a place in the audit; see [docs/accessibility.md](docs/accessibility.md).
- **English** in code, comments and documentation.
- **Original work.** Do not copy code, icons or text from other projects. A new dependency needs a justification and an entry in `THIRD-PARTY-NOTICES.md`.

Contributions are accepted under the MIT license of the project.
