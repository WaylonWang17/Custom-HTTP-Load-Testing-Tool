package loadtester
/*
	infinite loop until duration expires
	send http request
	update metrics

	pseudocode:

	func worker(url, duration, metrics, start, wg) {
    defer wg.Done()
    http client

    loop:
        if time.Since(start) >= duration:
            return

        send HTTP GET
        if error or status >= 400:
            metrics.Fail()
        else:
            metrics.Success()
	}
*/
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
			m.Fail()
			continue
		}

		reqStart := time.Now()

		resp, err := client.Do(req)

		if err != nil {
            m.Fail()
            continue
        }

		if resp.StatusCode >= 400{
			m.Fail()
		}else{
			m.Success()
		}
		
		reqEnd := time.Now()

		latency := reqEnd.Sub(reqStart) //end time - start time = latency

		resp.Body.Close()

		m.RecordLatency(latency)
	}
}