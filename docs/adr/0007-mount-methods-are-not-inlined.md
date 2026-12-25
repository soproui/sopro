# ADR 0007 — Mount methods are not inlined

**Date:** 25/12/2026
**Status:** accepted

## Context

ADR 0006 raised the goroutine stack of TinyGo builds to 256 KB after the reference application overflowed the default of 64 KB, and recorded that the relation between nesting depth and stack use was unknown. Adding label positions and adornments to the form controls put one more level of elements around each control, and the grid page of the tutor stopped mounting under TinyGo: `RuntimeError: unreachable`, no message, the page left as it was.

Measured before that change, the same page already needed about 240 KB of the 256 KB. The limit was never far away; nothing had shown how close it was.

## Finding

Components are mounted through the `core.Component` interface. TinyGo compiles a call through an interface into one dispatch function per method (`Component.Mount$invoke`), which switches on the type and calls the implementation. Its optimizer then inlines into that function every implementation that has no other caller — which is almost every `Mount` in the framework.

A WebAssembly function reserves the stack of everything inlined into it for as long as it runs. The disassembled dispatch function reserved **10,336 bytes**, and it is on the stack once per level of nesting, whatever the component at that level is. A page forty levels deep used 400 KB to mount elements that need a few dozen bytes each.

## Decision

1. Every `Mount` method carries `//go:noinline`. The dispatch function then holds only the call, and each level pays for its own component and nothing else.
2. `html.Element.Mount`, the method that recurses most, is split: creating the node and applying its class and attributes is one function (`create`), which returns before the children are mounted. Only a small frame stays on the stack during the recursion.
3. The stack of TinyGo builds stays at 256 KB. What changes is the margin.

| | Before | After |
|---|---|---|
| Frame of `Component.Mount$invoke` | 10,336 bytes | 1,088 bytes |
| Frame of `html.Element.Mount` | inlined | 64 bytes |
| Stack the tutor's grid page needs | about 240 KB | under 48 KB |
| Stack the tutor's form controls page needs | over 64 KB | under 24 KB |

The pages were measured by building the tutor with decreasing `-stack-size` until a page failed to mount.

## Guards

- `tests/conventions` parses the source and fails when a `Mount` method has no `//go:noinline`. The pragma is easy to forget and its absence shows no symptom until a page is deep enough.
- `TestSmallStack` in the browser tests runs the tutor and the reference application under TinyGo with a 64 KB stack, a quarter of what `sopro build` gives them. A change that makes mounting expensive again fails there, with margin left for users.

## Consequences

- Applications that define their own type with a `Mount` method should mark it `//go:noinline` too. Components written as functions (`core.Func`, or a function returning other components), which is what the documentation teaches, need nothing.
- Each mounted component costs one real call instead of an inlined body. The widget benchmark (Chrome, 5 page loads) shows no difference: a form of 100 controls mounts in 7.7 ms against 7.6 ms before, a grid of 1,000 rows in 305 ms against 307 ms.
- The transfer size grows by 0.4 to 1.4 KB per application, measured by building the same source with and without the pragma: `hello` 33,989 to 34,597 bytes, `crud` 127,876 to 129,273, `reference` 219,541 to 220,236, the tutor 323,966 to 324,399.
- The failure is still silent when it happens. A deep recursion written by an application (a tree rendered without limit, for example) can still overflow.

## Alternatives considered

- **Raising the stack to 512 KB or 1 MB.** It hides the cost and every goroutine pays for it; the next catalog growth would meet the limit again.
- **Mounting with an explicit work list instead of recursion.** It removes the limit completely, but every component's `Mount` calls `core.MountChild` itself, so it would change the component contract. Not justified while a page uses a fifth of the stack.
