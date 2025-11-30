package main

import (
	"flag"
	"myloadtester/loadtester"
	"net/http"
	"time"
	"net"
)

//currently tests concurrent users, duration, rps

func main(){
	//upgrades client from default to custom by looking under hood (transport)
	client := &http.Client{
		Transport: &http.Transport{
				//increase idle connections so we can have many requests at the same time
				DialContext: (&net.Dialer{				//creates new tcp connections
					Timeout:   30 * time.Second, //how long to wati when connecting to a server
					KeepAlive: 30 * time.Second, //how long to keep tcp connections alive at os level
				}).DialContext,
				ForceAttemptHTTP2:     true, 
				IdleConnTimeout:       90 * time.Second, //max amt of time an idle connection will remain idle before closing itself
				TLSHandshakeTimeout:   10 * time.Second, //specifies max amt of time to wait for a TLS handshake
				ExpectContinueTimeout: 1 * time.Second,
				MaxIdleConns:          10000, //controls max number of idle connections across all hosts
				MaxIdleConnsPerHost: 10000, //controls max idle connections to keep per host
				MaxConnsPerHost: 0, //limits total number of connections per host - 0 means no limit
				//max total chairs in bar, max empty chairs at one table, max total chairs at one table
		},
		Timeout: time.Second*10,
	}

	//parses flags
	userPtr := flag.Int("users", 1, "# of vus")
	durationPtr := flag.String("duration", "0", "test duration")
	urlPtr := flag.String("url", "", "target URL")
	rpsPtr := flag.Int("rps", 0, "rps for conversion")

	flag.Parse()

	duration, err := time.ParseDuration(*durationPtr)
	if err != nil{
		panic(err)
	}

	//division by 0 check
	if *rpsPtr <= 0{
    	panic("rps must be > 0")
	}

	//calculates rps per worker 
	rps := *rpsPtr
	users := *userPtr
	rpsPerWorker := int(float64(rps)/float64(users))

	//if less than 1 set to 1 worker
	if rpsPerWorker < 1{
		rpsPerWorker = 1
	}

	//convert RPS to Interval (time.second = 1,000,000,000 ns and time.Duration turns 10 rps -> 10 ns)
	interval := time.Second/time.Duration(rpsPerWorker)

	//creating new engine struct value, gets that engines memory, and assigns it to "engine"
	//&loadtester.Metrics => new struct with total = 0, success = 0, fail = 0
	//both engine and metrics are type loadtester since that's the package they're in 
	engine := &loadtester.Engine{Users: *userPtr, Duration: duration, Url: *urlPtr, Metrics: &loadtester.Metrics{}, Client: client, Interval: interval} //field names "users", "duration", etc so the order of fields are the exact same as the struct

	//runs engine and prints summary
	engine.Run()
	engine.PrintSummary()
}

