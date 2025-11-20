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

func worker(url string, duration time.Duration, m *Metrics, start time.Time, wg *sync.WaitGroup) {
	//keep performing get requests while start time does not exceed duration and count successes and fails
	defer wg.Done()

	for time.Since(start) < duration{
		resp, err := http.Get(url)
		if err != nil || resp.StatusCode >= 400{
			m.Fail()
		}else{
			m.Success()
		}
	}
}