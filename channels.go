package main

import(
	"fmt"
)

func add(ch chan int) {
	fmt.Println(5 + <-ch)
}

func main(){
	fmt.Println("starting channels")
	
	ch := make(chan int)
	go add(ch)
	ch <- 5
	close(ch)
}