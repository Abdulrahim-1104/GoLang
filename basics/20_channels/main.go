package main

import "fmt"


func goroutine1(ch chan int) {

	// sending value to the channel
    ch <- 1

	// this will never be executed if we don't have a receiver ready because the main goroutine is blocked on receiving
	println("after sending")
}

func main() {
	// creating channel with int value
	// unbuffered channel
	ch := make(chan int)

	// starting go routine
	go goroutine1(ch)
    
	println("before receiving")
	// receiving value from the channel
	// in the unbuffered channel, the receiver blocks until the sender is ready
	value := <-ch
	println(value)


	// buffered channel
	ch2 := make(chan int, 2)
	ch2 <- 2
	ch2 <- 3
	// ch2 <- 4 // this will trigger deadlock because the channel is full and no receiver is ready
	rv1 := <-ch2
	rv2 := <-ch2
	// rv3 := <-ch2 // this will trigger deadlock because the channel is full and no receiver is ready
	
	println("rv1:", rv1)
	println("rv2:", rv2)
	// println("rv3:", rv3)




	ch3 := make(chan int)

    // Send a value to the channel
    go func() {
        ch3 <- 42
	    ch3 <- 43
		ch3 <- 44
        close(ch3) // Close the channel to signal that no more values will be sent
    }()

    // Receive a value from the channel
    for value := range ch3 {
        println(value)
    }
	// close(ch3) closing after the range loop will cause deadlock because the range loop started its work 



	value, ok := <-ch // in the buffered channel the empty channel returns the zero value so we have OK variable to check if the channel is empty or the real value 0
	println(value, ok)

	producerCh := make(chan int)
	go sendOnlyChannel(producerCh)

	go receiveOnlyChannel(producerCh)

    for value := range producerCh {
        fmt.Println(value)
    }

}


// Send-only channel function
func sendOnlyChannel(ch chan<- int) {
    defer close(ch)

    for i := 1; i <= 5; i++ {
        ch <- i
    }

	// This will cause a compile error because ch is a send-only channel
	// value := <-ch
	// println(value)
}

// Receive-only channel function
func receiveOnlyChannel(ch <-chan int) {
	// This will cause a compile error because ch is a receive-only channel
	// ch <- 1
    for value := range ch {
        println(value)
    }
}
