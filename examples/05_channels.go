package main

import (
	"fmt"
	"time"
)

func main() {
	// Буферизованный канал на 1 элемент:
	ch := make(chan string, 1)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch <- "hello"
	}()

	select {
	case msg := <-ch:
		fmt.Println("got:", msg)
	case <-time.After(200 * time.Millisecond):
		fmt.Println("timeout")
	}

	// Пример закрытия канала и чтения до конца:
	nums := make(chan int)
	go func() {
		defer close(nums)
		for i := 1; i <= 3; i++ {
			nums <- i
		}
	}()

	sum := 0
	for n := range nums { // завершится после close(nums)
		sum += n
	}
	fmt.Println("sum:", sum)
}

