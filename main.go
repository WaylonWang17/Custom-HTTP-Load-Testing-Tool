package main
/*
	parse cli flags (users, duration, url)
	initialize engine
	start test
	print summary

	pseudocode:

	parse flags: users, duration, url

	create engine with config
	engine.Run()

	engine.PrintSummary()

*/

import(
	"flag"
	"time"
	"myloadtester/loadtester"
)

func main(){
	//parses flags runs engine and prints summary
	userPtr := flag.Int("users", 1, "# of vus")
	durationPtr := flag.String("duration", "0", "test duration")
	urlPtr := flag.String("url", "", "target URL")

	flag.Parse()

	duration, err := time.ParseDuration(*durationPtr)
	if err != nil{
		panic(err)
	}

	//creating new engine struct value, gets that engines memory, and assigns it to "engine"
	//&loadtester.Metrics => new struct with total = 0, success = 0, fail = 0
	//both engine and metrics are type loadtester since that's the package they're in 
	engine := &loadtester.Engine{Users: *userPtr, Duration: duration, Url: *urlPtr, Metrics: &loadtester.Metrics{}} //field names "users", "duration", etc so the order of fields are the exact same as the struct

	engine.Run()
	engine.PrintSummary()
}

