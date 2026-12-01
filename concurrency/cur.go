package concurrency

import "fmt"

func practice(num int, c chan int) {
	c <- num * 3
}

func Test() {
	c := make(chan int)

	go practice(5, c)

	fmt.Println(<-c)
}
