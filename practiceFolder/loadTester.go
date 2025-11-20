package main

import(
	"fmt"
)

func add(ch chan int, x int, out chan int){
	sum := (x + <-ch)
	out <- sum
}

func subtract(ch chan int, x int, out chan int){
	diff := (x - <-ch)
	out <- diff
}

func multiply(){
	
}

func main(){
	//starts channels and operates on each of them independently
	fmt.Println("Starting channels")
	var x int
	fmt.Scanf("%d", &x)

	ch1 := make(chan int)
	out := make(chan int)

	ch2 := make(chan int)
	out2 := make(chan int)

	go add(ch1, x, out)
	go subtract(ch2, x, out2)

	ch1 <- 3
	sum := <- out

	ch2 <- 5
	diff := <- out2

	fmt.Println(sum)
	fmt.Println(diff)

	fmt.Println(sum-diff)

	close(ch1)
	close(ch2)
}
