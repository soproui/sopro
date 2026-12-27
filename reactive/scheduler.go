package reactive

// maxRunsPerFlush bounds how many times a single effect may run inside one
// flush. An effect that writes to one of its own dependencies would otherwise
// loop forever and freeze the browser tab.
const maxRunsPerFlush = 100

// The scheduler is package-level state. The reactive graph is single-threaded
// by design: in the browser all Go code runs on the main thread, and native
// tests must drive it from one goroutine.
var (
	batchDepth int
	flushing   bool
	flushGen   uint32
	queue      []*Effect
	cursor     int // while flushing, where in the queue the next effect is
)

// Batch runs fn and defers every effect triggered inside it until fn returns.
// An effect scheduled several times within the batch runs once. Batches nest;
// effects run when the outermost batch ends.
//
// When fn panics the effects it triggered do not run: they would see only
// a part of what fn meant to change.
func Batch(fn func()) {
	batchDepth++
	done := false
	defer func() { leave(done) }()
	fn()
	done = true
}

func endBatch() { leave(true) }

// leave ends a batch. done is false when what was inside it panicked.
func leave(done bool) {
	batchDepth--
	if batchDepth != 0 || flushing {
		return
	}
	if done {
		flush()
		return
	}
	drop()
}

// drop forgets the effects that wait.
func drop() {
	for _, e := range queue {
		e.queued = false
	}
	clear(queue)
	queue = queue[:0]
}

// enqueue puts an effect among those that wait, which are kept in the
// order of their levels: what a value is calculated from runs before what
// reads the value, so no effect sees a value that is still to change.
// Effects of one level run in the order they were triggered.
func enqueue(e *Effect) {
	if e.disposed || e.queued {
		return
	}
	e.queued = true
	i := len(queue)
	queue = append(queue, e)
	for ; i > cursor && queue[i-1].level > e.level; i-- {
		queue[i] = queue[i-1]
	}
	queue[i] = e
	if batchDepth == 0 && !flushing {
		flush()
	}
}

func flush() {
	flushing = true
	flushGen++
	defer func() {
		// Also reached when an effect panics: leave the scheduler usable.
		drop()
		cursor = 0
		flushing = false
	}()
	// Effects may enqueue more effects while running, so len(queue) is
	// re-read on every iteration.
	for cursor = 0; cursor < len(queue); {
		e := queue[cursor]
		cursor++
		e.queued = false
		if e.disposed {
			continue
		}
		if e.gen != flushGen {
			e.gen, e.runs = flushGen, 0
		}
		e.runs++
		if e.runs > maxRunsPerFlush {
			panic("reactive: effect re-triggered itself too many times in one flush (dependency cycle)")
		}
		e.fn()
	}
}
