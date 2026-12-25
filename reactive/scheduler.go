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
)

// Batch runs fn and defers every effect triggered inside it until fn returns.
// An effect scheduled several times within the batch runs once. Batches nest;
// effects run when the outermost batch ends.
func Batch(fn func()) {
	batchDepth++
	defer endBatch()
	fn()
}

func endBatch() {
	batchDepth--
	if batchDepth == 0 && !flushing {
		flush()
	}
}

func enqueue(e *Effect) {
	if e.disposed || e.queued {
		return
	}
	e.queued = true
	queue = append(queue, e)
	if batchDepth == 0 && !flushing {
		flush()
	}
}

func flush() {
	flushing = true
	flushGen++
	defer func() {
		// Also reached when an effect panics: leave the scheduler usable.
		for _, e := range queue {
			e.queued = false
		}
		clear(queue)
		queue = queue[:0]
		flushing = false
	}()
	// Effects may enqueue more effects while running, so len(queue) is
	// re-read on every iteration.
	for i := 0; i < len(queue); i++ {
		e := queue[i]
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
