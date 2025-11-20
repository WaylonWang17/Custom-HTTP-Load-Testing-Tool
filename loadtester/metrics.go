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

import (
	"fmt"
	"sync"
)
type Metrics struct{
	mu sync.Mutex //mutual exclusion lock so only one goroutine at a time can update shared data
	total int
	success int
	fail int
}

func (m *Metrics) Success(){
	//increments success and total using lock to avoid race condition
	m.mu.Lock()
	defer m.mu.Unlock()
	m.success++
	m.total++
}

func (m *Metrics) Fail() { 
	//increments fail and total using lock to avoid race condition
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fail++
	m.total++
}

func (m *Metrics) PrintSummary() {
	//prints summary with success, fail, and total
	fmt.Printf("Success: %d | Fail: %d | Total: %d", m.success, m.fail, m.total)
}