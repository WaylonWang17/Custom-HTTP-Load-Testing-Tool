package loadtester

import(
	"testing"
	"time"
)

func TestComputeBasicLatencyStats(t *testing.T){
	//unit test to verify basic latency stats function 
	expectedAvg := 4*time.Millisecond
	expectedMin := 3*time.Millisecond
	expectedMax := 5*time.Millisecond

	m:= Metrics{} //create a new metrics struct with all fields set to 0

	m.RecordLatency(3*time.Millisecond)
	m.RecordLatency(4*time.Millisecond)
	m.RecordLatency(5*time.Millisecond)

	avg, min, max := m.ComputeBasicLatencyStats()

	//switch statements are more optimized since compilers can create a jump table and jump to the correct case instead of going through each condition for if/else
	switch {	
	case avg != expectedAvg:
		t.Errorf("expected avg %v, got %v", expectedAvg, avg)
	
	case min != expectedMin:
		t.Errorf("expected min %v, got %v", expectedMin, min)

	case max != expectedMax:
		t.Errorf("expected max %v, got %v", expectedMax, max)
	}
}

func TestComputeLatencyPercentiles(t *testing.T){
	//unit test to verify percentile latency stats function
	
	//empty slice
	expectedP50 := 0*time.Millisecond
	expectedP90 := 0*time.Millisecond
	expectedP95 := 0*time.Millisecond
	expectedP99 := 0*time.Millisecond

	m := Metrics{}
	p50, p90, p95, p99 := m.ComputeLatencyPercentiles()
	switch{
	case p50 != expectedP50:
		t.Errorf("expected p50 %v, got %v", expectedP50, p50)
	case p90 != expectedP90:
		t.Errorf("expected p90 %v, got %v", expectedP90, p90)
	case p95 != expectedP95:
		t.Errorf("expected p95 %v, got %v", expectedP95, p95)
	case p99 != expectedP99:
		t.Errorf("expected p99 %v, got %v", expectedP99, p99)
	}

	//single value	
	
	//small sorted slice

	//small unsorted slice

	//large slice (stress test)
}