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

func TestComputeLatencyPercentiles_ZeroValue(t *testing.T){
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
}

func TestComputeLatencyPercentiles_SingleValue(t *testing.T){
	//single value test for percentiles

	expected := 100*time.Millisecond

	m := Metrics{}

	m.RecordLatency(100*time.Millisecond)

	p50, p90, p95, p99 := m.ComputeLatencyPercentiles()

	switch{
	case p50 != expected:
		t.Errorf("expected p50 %v, got %v", expected, p50)
	case p90 != expected:
		t.Errorf("expected p90 %v, got %v", expected, p90)
	case p95 != expected:
		t.Errorf("expected p95 %v, got %v", expected, p95)
	case p99 != expected:
		t.Errorf("expected p99 %v, got %v", expected, p99)
	}
}
func TestComputeLatencyPercentiles_SortedSlice(t *testing.T){
	//small sorted slice test for percentiles
	expectedP50 := 102*time.Millisecond
	expectedP90 := 103*time.Millisecond
	expectedP95 := 103*time.Millisecond
	expectedP99 := 103*time.Millisecond


	m := Metrics{}

	m.RecordLatency(100*time.Millisecond)
	m.RecordLatency(101*time.Millisecond)
	m.RecordLatency(102*time.Millisecond)
	m.RecordLatency(103*time.Millisecond)
	m.RecordLatency(104*time.Millisecond)


	p50, p90, p95, p99 := m.ComputeLatencyPercentiles()

    if p50 != expectedP50 {
        t.Errorf("p50: expected %v, got %v", expectedP50, p50)
    }
    if p90 != expectedP90 {
        t.Errorf("p90: expected %v, got %v", expectedP90, p90)
    }
    if p95 != expectedP95 {
        t.Errorf("p95: expected %v, got %v", expectedP95, p95)
    }
    if p99 != expectedP99 {
        t.Errorf("p99: expected %v, got %v", expectedP99, p99)
    }
}
func TestComputeLatencyPercentiles_UnsortedSlice(t *testing.T){
	//small unsorted slice test for percentiles
	expectedP50 := 101*time.Millisecond
	expectedP90 := 105*time.Millisecond
	expectedP95 := 105*time.Millisecond
	expectedP99 := 105*time.Millisecond


	m := Metrics{}

	m.RecordLatency(100*time.Millisecond)
	m.RecordLatency(99*time.Millisecond)
	m.RecordLatency(105*time.Millisecond)
	m.RecordLatency(101*time.Millisecond)
	m.RecordLatency(120*time.Millisecond)


	p50, p90, p95, p99 := m.ComputeLatencyPercentiles()

    if p50 != expectedP50 {
        t.Errorf("p50: expected %v, got %v", expectedP50, p50)
    }
    if p90 != expectedP90 {
        t.Errorf("p90: expected %v, got %v", expectedP90, p90)
    }
    if p95 != expectedP95 {
        t.Errorf("p95: expected %v, got %v", expectedP95, p95)
    }
    if p99 != expectedP99 {
        t.Errorf("p99: expected %v, got %v", expectedP99, p99)
    }
}

func TestComputeLatencyPercentiles_Stress(t *testing.T){
	//Large slice test for percentiles (stress)
	expectedP50 := 120*time.Millisecond
	expectedP90 := 173*time.Millisecond
	expectedP95 := 181*time.Millisecond
	expectedP99 := 181*time.Millisecond

	m := Metrics{}

	m.RecordLatency(100*time.Millisecond)
	m.RecordLatency(99*time.Millisecond)
	m.RecordLatency(105*time.Millisecond)
	m.RecordLatency(101*time.Millisecond)
	m.RecordLatency(120*time.Millisecond)
	m.RecordLatency(200*time.Millisecond)
	m.RecordLatency(173*time.Millisecond)
	m.RecordLatency(19*time.Millisecond)
	m.RecordLatency(111*time.Millisecond)
	m.RecordLatency(165*time.Millisecond)
	m.RecordLatency(155*time.Millisecond)
	m.RecordLatency(93*time.Millisecond)
	m.RecordLatency(181*time.Millisecond)
	m.RecordLatency(153*time.Millisecond)
	m.RecordLatency(122*time.Millisecond)


	p50, p90, p95, p99 := m.ComputeLatencyPercentiles()

    if p50 != expectedP50 {
        t.Errorf("p50: expected %v, got %v", expectedP50, p50)
    }
    if p90 != expectedP90 {
        t.Errorf("p90: expected %v, got %v", expectedP90, p90)
    }
    if p95 != expectedP95 {
        t.Errorf("p95: expected %v, got %v", expectedP95, p95)
    }
    if p99 != expectedP99 {
        t.Errorf("p99: expected %v, got %v", expectedP99, p99)
    }
}

func TestComputeRPS(t *testing.T){
	//tests rps function simple case
	m := Metrics{}

	m.Total = 1000
	duration := 5*time.Second
	
	expectedRPS := 200.0

	RPS := m.ComputeRPS(duration)

	if expectedRPS != RPS{
		t.Errorf("RPS: expected %v, got %v", expectedRPS, RPS)
	}
}

func TestComputeRPS_ZeroCase(t *testing.T){
	//tests rps function's division by 0 case
	m := Metrics{}

	m.Total = 1000
	duration := 0*time.Second

	expectedRPS := 0.0

	RPS := m.ComputeRPS(duration)

	if expectedRPS != RPS{
		t.Errorf("RPS: expected %v, got %v", expectedRPS, RPS)	
	}
}

func TestComputeRPS_SmallDuration(t *testing.T){
	//tests rps function with small duration
	m := Metrics{}

	m.Total = 1000
	duration := 100*time.Millisecond

	expectedRPS := 10000.0

	RPS := m.ComputeRPS(duration)

	if expectedRPS != RPS{
		t.Errorf("RPS: expected %v, got %v", expectedRPS, RPS)	
	}
}