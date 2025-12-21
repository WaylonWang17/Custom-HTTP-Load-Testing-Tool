package loadtester

import (
	"fmt"
	"sync"
	"time"
	"slices"
)
type Metrics struct{
	mu sync.Mutex //mutual exclusion lock so only one goroutine at a time can update shared data
	Total int	`json:"total"`
	Success int `json:"success"`
	Fail int	`json:"fail"`
	latencies []time.Duration //lowercased so its not exported therefore not serialized

	RPS	float64 `json:"rps"`
	AvgMS float64 `json:"avg"`
	MinMS float64 `json:"min"`
	MaxMS float64 `json:"max"`
	P50MS float64 `json:"p50"`
	P90MS float64 `json:"p90"`
	P95MS float64 `json:"p95"`
	P99MS float64 `json:"p99"`
}

func (m *Metrics) Successes(){
	//increments success and total using lock to avoid race condition
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Success++
	m.Total++
}

func (m *Metrics) Fails() { 
	//increments fail and total using lock to avoid race condition
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Fail++
	m.Total++
}

func (m *Metrics) RecordLatency(latency time.Duration){
	//appends latency to latency slice
	m.mu.Lock()
	defer m.mu.Unlock()
	m.latencies = append(m.latencies, latency)
}

func (m *Metrics) ComputeBasicLatencyStats() (avg time.Duration, min time.Duration, max time.Duration){
	//declaring avg, min, max at top of function
	m.mu.Lock()

	//safe copy
	latenciesCopy := append([]time.Duration(nil), m.latencies...)	

	m.mu.Unlock()

	//edge case if slice is empty
	if len(latenciesCopy) == 0{
		return 0,0,0
	}
	
	var sum time.Duration = 0

	for i := 0; i < len(latenciesCopy); i++{
		sum = sum + latenciesCopy[i]
	}

	slices.Sort(latenciesCopy)

	//get avg, min, max for latency
	avg = sum/time.Duration(len(latenciesCopy)) //avg latency
	min = latenciesCopy[0] //fastest latency
	max = latenciesCopy[len(latenciesCopy)-1] //slowest latency

	return avg, min, max
}

func (m *Metrics) ComputeLatencyPercentiles() (p50 time.Duration, p90 time.Duration, p95 time.Duration, p99 time.Duration){
	//computes latency stats (p50 = 50% of requests are faster than this value, p90 = 90% of requests are faster than this value, etc...)
	m.mu.Lock()
	latenciesCopy := append([]time.Duration(nil), m.latencies...)	
	m.mu.Unlock()

	if len(latenciesCopy) == 0{
		return 0, 0, 0, 0
	}

	slices.Sort(latenciesCopy)

	n := len(latenciesCopy)
	
	//get indices
	i50 := int(0.50 * float64(n-1))
	i90 := int(0.90 * float64(n-1))
	i95 := int(0.95 * float64(n-1))
	i99 := int(0.99 * float64(n-1))	

	//assign results
	p50 = latenciesCopy[i50]
	p90 = latenciesCopy[i90]
	p95 = latenciesCopy[i95]
	p99 = latenciesCopy[i99]

	return p50, p90, p95, p99
}

func (m *Metrics) ComputeRPS(duration time.Duration) (RPS float64){
	//calculates rps
	if duration.Seconds() == 0{
		return 0
	}

	RPS = float64(m.Total)/duration.Seconds()
	return RPS
}

func (m *Metrics) PrintSummary(duration time.Duration) {
	//prints summary with success, fail, and total
	avg, min, max := m.ComputeBasicLatencyStats()
	p50, p90, p95, p99 := m.ComputeLatencyPercentiles()
	m.RPS = m.ComputeRPS(duration)

	//convert to ms so we can round to 2 decimals
	m.AvgMS = float64(avg) / float64(time.Millisecond)
	m.MinMS = float64(min) / float64(time.Millisecond)
	m.MaxMS = float64(max) / float64(time.Millisecond)
	m.P50MS = float64(p50) / float64(time.Millisecond)
	m.P90MS = float64(p90) / float64(time.Millisecond)
	m.P95MS = float64(p95) / float64(time.Millisecond)
	m.P99MS = float64(p99) / float64(time.Millisecond)

	//print results
	fmt.Printf(" Success: %d\n Fail: %d\n Total: %d\n\n", m.Success, m.Fail, m.Total)

	fmt.Println("Latency Stats:")
	fmt.Printf(" AVG: %.2f ms\n", m.AvgMS)
	fmt.Printf(" MIN: %.2f ms\n", m.MinMS)
	fmt.Printf(" MAX: %.2f ms\n", m.MaxMS)
	fmt.Printf(" P50: %.2f ms\n", m.P50MS)
	fmt.Printf(" P90: %.2f ms\n", m.P90MS)
	fmt.Printf(" P95: %.2f ms\n", m.P95MS)
	fmt.Printf(" P99: %.2f ms\n", m.P99MS)

	fmt.Printf(" RPS: %.2f\n", m.RPS) //actual rps load test achieved
}