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
	"fmt"
	"myloadtester/loadtester"
)

func main(){
	userPtr := flag.Int("users", 1, "# of vus")
	durationPtr := flag.String("duration", "0", "test duration")
	urlPtr := flag.String("url", "", "target URL")

	flag.Parse()

	duration, err := time.ParseDuration(*durationPtr)
	if err != nil{
		panic(err)
	}

	engine := &loadtester.Engine{*userPtr, duration, *urlPtr, &loadtester.Metrics{}}

	engine.Run()
	engine.PrintSummary()
}

