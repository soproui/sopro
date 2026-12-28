# ADR 0008 — The callback stack is 320 KB

**Date:** 27/12/2026
**Status:** accepted; changes the size decided in ADR 0006 and kept by ADR 0007

## Context

`TestSmallStack` runs the tutor and the reference application with a quarter of the stack `sopro build` gives, so that users keep a margin of four times. With `LogView` in v0.4.5 the tutor stopped passing at 64 KB.

Measured in Chrome with TinyGo, on the tutor:

| Code | 60 KB | 64 KB | 68 KB | 80 KB |
|---|---|---|---|---|
| v0.4.4 | fails | passes | | |
| v0.4.5 | | fails | passes | passes |

Nothing was found wrong in how `LogView` mounts. The function that dispatches `Mount` is on the stack once per level of nesting and holds one call for each component type the program links. Its frame was 1,088 bytes in ADR 0007, 1,952 in v0.4.4 and 1,984 with `LogView` linked. The likely explanation is that the frame grows with the number of types; that was not isolated in a controlled program, and nothing says each new type costs the same. The tutor links every component, which makes it the worst case seen.

## Decision

1. `sopro build` gives TinyGo goroutines a stack of 320 KB.
2. `TestSmallStack` uses 80 KB, still a quarter of it.

## Consequences

- The margin of four times stays for the pages the test loads. An application nested more deeply, or with `Mount` methods of its own, has less.
- Each goroutine reserves 64 KB more of memory. The transfer size does not change in any meaningful way.
- The dispatch is what to look at next, before the limit is raised again: measure its frame against the number of linked types, and try choosing the implementation before mounting begins.

## Alternatives considered

- **Keeping 256 KB and testing with 80 KB.** No change for applications, but the margin the test guards would fall to about three times.
- **Removing levels of nesting from the deepest page of the tutor.** It gains a few kilobytes and the next components spend them.

## Amendment, v0.4.6 (27/12/2026)

v0.4.6 gave every component a page of its own, and the tutor came to link more component types. Opening the page of `Tree` with a click then overflowed an 80 KB stack. In Chrome with TinyGo the scenario of the tutor passed with 112 KB and with 320 KB; it did not finish with 88 KB or 96 KB. The cause was not isolated; the frame of the dispatch described above is the likely one.

The owner decided that `TestSmallStack` runs the tutor with 112 KB, a margin of about 2.9 times. The reference application stays at 80 KB, and the stack `sopro build` gives stays at 320 KB. The dispatch is still what to look at before either number changes again.
