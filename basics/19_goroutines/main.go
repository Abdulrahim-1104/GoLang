package main

import (
	"fmt"
	"sync"
)

func task_1(name string) {
    for i := 1; i <= 3; i++ {
        fmt.Println(name, i)
    }
}

func task_2(name string, wg *sync.WaitGroup) {
    defer wg.Done()

    fmt.Println("Task", name, "started")
    fmt.Println("Task", name, "finished")
}


var counter int

func increment() {
    counter++
}

func incrementWithMutex(counter_mutex *int, mu *sync.Mutex) {
    mu.Lock()
    *counter_mutex++
    mu.Unlock()
}

func main() {
    go task_1("A") // this function go into background
	// Starting a goroutine does not mean the caller waits for it.
    task_1("B")

	// Wait for the goroutine to finish
	wg := sync.WaitGroup{}
	wg.Add(1)
	go task_2("C", &wg)
	wg.Wait()

	// waiting for multiple goroutines
	wg.Add(2)
	go task_2("D", &wg)
	go task_2("E", &wg)
	wg.Wait()

	// racing condition
	go increment()
	go increment()
	fmt.Println(counter)

	// mutex
	// A mutex is a synchronization primitive that allows only one goroutine to access a shared resource at a time.

	var mu sync.Mutex
	counter_mutex := 0
	for i := 0; i < 10; i++ {
		go incrementWithMutex(&counter_mutex, &mu)
	}
	fmt.Println(counter_mutex)
}
