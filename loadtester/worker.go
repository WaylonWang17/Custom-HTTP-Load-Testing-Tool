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
