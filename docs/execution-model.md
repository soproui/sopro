# How Sopro runs

What happens, and in what order, between a value changing and the page showing it. It is the contract the tests of `reactive` and `core` hold the code to; the tutor's page on reactivity teaches the same with examples.

## One thread, and nothing happens later

A Sopro application runs on the browser's main thread. Go code runs when the browser calls it: the start of the program, an event, a timer, the answer of a request. Each of these runs to its end before the next begins, so no two pieces of the application ever run at the same time, and the reactive graph needs no locks. It has none: `reactive` is not safe for use from several threads, and a native test must drive it from one goroutine.

Nothing is deferred to a later moment. `Set` on a signal tells its subscribers before it returns, and by the time the handler of an event returns the page is up to date. There is no frame to wait for and no "next tick".

## A change, step by step

1. `Set` compares the new value with the current one, with `==` or with the function given to `NewSignalFunc`. Equal values stop here: nobody is told.
2. The subscribers are told, in the order they subscribed. Being told does not run an effect: it puts the effect in a queue, once, however many of its sources changed.
3. When the outermost `Set` or `Batch` ends, the queue is run. It is kept in the order of what each effect reads: one that follows only signals comes before one that follows a `Computed` of them, and so on down a chain. Effects at the same depth run in the order they were told. An effect that changes signals puts more effects in the same queue, each at its depth, and the queue runs until it is empty.

`Batch` is step 2 for several changes at once: inside it effects only queue, so an effect that follows three signals changed in a batch runs once, and sees the three new values. Without a batch it would run after each `Set` and see the states in between. When the function given to `Batch` panics, the effects it queued do not run: they would see a part of what it meant to change.

A `Computed` is a signal whose value an effect keeps. It is recalculated in its turn in the queue, and tells its own subscribers only when the result is different, so a chain stops where a value stops changing. Because of the order of the queue, an effect that follows a signal and a computed of it, however long the chain between them, runs once and sees both new: it never sees the signal changed and the computed still to change. The depth comes from the sources given when the effect is created; a source of another kind, written by an application around a computed, counts as a signal.

## Dependencies are declared

An effect follows the sources given to `NewEffect`, and nothing else: reading a signal inside the function does not subscribe to it. The dependencies of an effect are therefore visible where it is created and never change, and a signal read without being declared is a screen that does not update. Nothing detects that.

## Loops

An effect that changes one of its own sources would run forever and freeze the tab. One effect may run 100 times in the same flush; after that the scheduler panics with a message that names the cause, and stays usable.

## Changing who follows, while they are told

Subscribing or canceling inside a notification is allowed, and is what happens when an effect mounts or unmounts part of the page. The rule: the subscribers there when the notification began are told, in order, except the ones canceled before their turn; one that subscribes during it is told from the next change on.

Subscribing and canceling cost the same however many subscribers a signal has. A canceled subscriber is marked and let go of at once; its place in the list is reclaimed when the canceled are more than half of it.

## What owns what

Every mounted component has a scope. Effects, computed values, event listeners, timers and requests register their cleanup in it, and unmounting the component disposes the scope: the cleanups run in the reverse of the order they were registered, the scopes of the children first. Disposing twice is safe, and a cleanup registered after the disposal runs at once. An effect waiting in the queue when its scope is disposed does not run. Disposing is a batch: an effect that a cleanup triggers runs when everything was released, and `NewEffect` in a scope already disposed does not run its function.

`OnMount` runs once the nodes are in the document, which is when focus can be moved and sizes read; it does not run for a component unmounted before that.

What is created outside a scope (a signal in a package variable, an effect created with a nil scope) lives as long as the program.

## Goroutines and the stack

Under TinyGo the handler of an event runs on a goroutine with a stack of fixed size, 320 KB in `sopro build` ([ADR 0006](adr/0006-reference-application-session-and-callback-stack.md), [ADR 0007](adr/0007-mount-methods-are-not-inlined.md), [ADR 0008](adr/0008-the-callback-stack-is-320-kb.md)). Mounting is recursive, and a recursion without limit overflows that stack without a message.

A goroutine the application starts shares the one thread: it runs when the current one waits. It may read and set signals, and what it does between two waits is as indivisible as a handler.

## What can be measured

- `Signal.Observers()` and `Computed.Observers()`: how many follow a value.
- `dom.LiveCallbacks()` and `dom.PendingFetches()`: listeners and timers not yet released, and requests in flight.
- The reference application has a hidden probe that reports these and the heap after a collection; its browser test goes through every page and layout six times and requires the listeners and the elements of the page to end where they started, and the heap not to grow.
