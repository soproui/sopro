---
type: meta
title: "Getting started"
updated: 2026-12-27
---

# Getting started

A reading path and the commands to work on Sopro. The commands come from `CONTRIBUTING.md`, the scripts and earlier sessions; they were **not run** while this page was written.

Open the folder `wiki/` as a vault in [Obsidian](https://obsidian.md), or read the Markdown files in any editor. Coding agents start at [[hot]].

## Read in this order

1. [[overview]] and [[glossary]]
2. [[domains/reactive-engine]] and [[flows/a-change-reaches-the-page]]
3. [[domains/rendering-core]], then `examples/counter` and `examples/crud`
4. [[meta/architecture.canvas|The architecture canvas]]
5. [[flows/building-an-application]] and [[domains/testing]]
6. [[design/design-system]], before any visual change
7. [[troubleshooting]], [[decisions/architecture-decision-records]], [[meta/review-queue]]

## Prerequisites

Go 1.27, Chrome, and the `brotli` tool for the budgets. Firefox and Safari for the full matrix. macOS arm64 is where it was developed; Linux runs in CI; Windows is not supported by the script.

## Setup

```sh
./scripts/install-toolchain.sh          # TinyGo and Binaryen into .tools/
go build -o .tools/sopro ./cmd/sopro    # again after changing Go or CSS
```

## Run locally

```sh
.tools/sopro dev ./docs/site            # the tutor, rebuilt on change
```

`dev` reloads the whole page and loses its state. The owner uses port 8082; see `-addr` for another.

## Run the tests

See [[domains/testing]]. No command touches a database.

## A good first change

Fix one item of `docs/limitations.md` that has a test nearby, following [[flows/changing-the-tutor]] if a page changes. Read [[hot]] first: it has the rules that cannot be broken.
