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

Start with the [wiki](wiki/getting-started.md): it explains the parts of the project and the reasons behind them. Open the folder in Obsidian or read the files as they are.

## What a change needs

- **Tests.** Behavior is tested natively on the in-memory DOM; anything that depends on layout, focus or a browser API also gets a check in `tests/browser/scenarios`.
- **The tutor.** A new method of a component needs an example on its page (`go test ./docs/site/indexer` fails without one), and new text needs Spanish and Brazilian Portuguese: `go run ./docs/site/indexer -missing es`.
- **TinyGo first.** The code must build with the pinned TinyGo. Reflection, `fmt` and `encoding/json` stay out of the packages an application imports.
- **Size.** `scripts/check-budgets.sh` must pass. If a change grows an example, say by how much and why.
- **No JavaScript dependencies.** The bridge is plain JavaScript written here. `sopro audit` enforces this on every build.
- **Accessibility.** Prefer native elements. New interactive components need keyboard behavior and a place in the audit; see [docs/accessibility.md](docs/accessibility.md).
- **English** in code, comments and documentation. The design files are in Portuguese.
- **Wiki.** A change that makes a note of `wiki/` untrue corrects the note in the same pull request.
- **Design.** Improvements to [docs/design-system](docs/design-system) are welcome: open an issue with the proposal first.
- **Original work.** Do not copy code, icons or text from other projects. A new dependency needs a justification and an entry in `THIRD-PARTY-NOTICES.md`.

Contributions are accepted under the MIT license of the project.
