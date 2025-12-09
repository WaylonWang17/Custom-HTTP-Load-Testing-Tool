package main

import (
	"flag"
	"myloadtester/loadtester"
	"net/http"
	"time"
	"net"
	"fmt"
)

//currently tests concurrent users, duration, and per worker interval rps rate limiting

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
	durationPtr := flag.Duration("duration", 0, "test duration")
	urlPtr := flag.String("url", "", "target URL")

	//token bucket flags
	fillRatePtr := flag.Int("fill rate", 1, "rate at which tokens are added (tokens/second)")
	capacityPtr := flag.Int("capacity", 1, "max tokens in bucket (bucket capacity)")

	flag.Parse()

	//dereference pointers
	users := *userPtr
	duration := *durationPtr
	url := *urlPtr
	fillRate := *fillRatePtr
	capacity := *capacityPtr

	//url cant be empty
	if url == ""{
		fmt.Println("Error is empty!")
	}

	rateLimiter := &loadtester.TokenBucket{FillRate: fillRate, Capacity: capacity}

	//creating new engine struct value, gets that engines memory, and assigns it to "engine"
	//&loadtester.Metrics => new struct with total = 0, success = 0, fail = 0
	//both engine and metrics are type loadtester since that's the package they're in 
	engine := &loadtester.Engine{Users: users, Duration: duration, Url: url, Metrics: &loadtester.Metrics{}, Client: client} //field names "users", "duration", etc so the order of fields are the exact same as the struct

	//runs engine and prints summary
	engine.Run()
	engine.PrintSummary()
}

