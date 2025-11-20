package loadtester
/*
	total requests
	successes
	failures

	pseudocode:

	struct Metrics {
		mu sync.Mutex
		total int
		success int
		fail int
	}

	func (m *Metrics) Success() {
		lock, update counters, unlock
	}

	func (m *Metrics) Fail() { ... }

	func (m *Metrics) PrintSummary() {
		print totals
	}

*/