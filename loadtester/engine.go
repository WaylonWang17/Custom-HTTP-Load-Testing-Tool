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
import (
	"sync"
	"time"
	"net/http"
)

type Engine struct {
	//fields are only visible outside of this file if struct fields are capitalized
	Users       int
	Duration    time.Duration
	Url         string
	Metrics     *Metrics
	Client 		*http.Client
}

func (e *Engine) Run() {
	//orchestrates the load test - starts timer and loops through all users and adds them to waitgroup. Then runs workers concurerntly so number of workers = number of users. Wait for all waitgroups to finish. 
	start := time.Now()
	wg := &sync.WaitGroup{} //pointer form of initializing waitgroups - creates a new waitgroup and get its memory address

	for user := 0; user < e.Users; user++{
		wg.Add(1)
		go worker(e.Url, e.Duration, e.Metrics, start, wg, e.Client) //Note: if a WaitGroup is explicitly passed into functions, it should be done by pointer.
	}

	wg.Wait()
}

func (e *Engine) PrintSummary() {
	//engine has its own print summary since it orchestrates the whole thing so we're ensuring encapsulation here
	e.Metrics.PrintSummary(e.Duration)
}
