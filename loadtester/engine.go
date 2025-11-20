package loadtester
/*
	create metrics instance
	start n workers
	wait for all workers to finish

	pseudocode:

	struct Engine {
    users       int
    duration    time.Duration
    url         string
    metrics     *Metrics
	}

	func (e *Engine) Run() {
		record start time
		create waitgroup

		for each user:
			wg.Add(1)
			go worker(e.url, e.duration, e.metrics, start, wg)

		wg.Wait()
	}
*/