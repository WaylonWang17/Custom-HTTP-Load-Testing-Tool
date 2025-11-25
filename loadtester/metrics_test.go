package loadtester

import(
	"testing"
	"time"
)

func TestComputeBasicLatencyStats(t *testing.T){
	//unit test to verify function is working as expected
	expectedAvg := 4*time.Millisecond
	expectedMin := 3*time.Millisecond
	expectedMax := 5*time.Millisecond

	m:= Metrics{}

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