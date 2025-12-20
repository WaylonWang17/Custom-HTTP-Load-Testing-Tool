package loadtester

import(
	"sync"
	"time"
	"net/http"
)

func worker(url string, duration time.Duration, m *Metrics, start time.Time, wg *sync.WaitGroup, client *http.Client) {
	//keep performing get requests while start time does not exceed duration and count successes and fails
	defer wg.Done()

	for time.Since(start) < duration{
		req, err := http.NewRequest("GET", url, nil)
		if err != nil{
			m.Fails()
			continue
		}

		reqStart := time.Now()

		resp, err := client.Do(req)

		if err != nil {
            m.Fails()
            continue
        }

		if resp.StatusCode >= 400{
			m.Fails()
		}else{
			m.Successes()
		}
		
		reqEnd := time.Now()

		latency := reqEnd.Sub(reqStart) //end time - start time = latency

		resp.Body.Close()

		m.RecordLatency(latency)

	}
}
