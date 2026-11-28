package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== 1. Wait for one of multiple channels ===")

	first := make(chan string, 1)
	second := make(chan string, 1)

	first <- "Message from first"
	second <- "Message from second"

	// Choose one channel that is ready.
	// If both are ready, Go chooses one pseudo-randomly.
	select {
	case message := <-first:
		fmt.Println("Selected first:", message)

	case message := <-second:
		fmt.Println("Selected second:", message)
	}

	fmt.Println("\n=== 2. Use default to avoid waiting ===")

	empty := make(chan int)

	// Check whether a value is ready.
	// If nothing is ready, run default immediately.
	select {
	case value := <-empty:
		fmt.Println("Received:", value)

	default:
		fmt.Println("No value ready; did not wait")
	}

	fmt.Println("\n=== 3. Wait for a result or timeout ===")

	result := make(chan string)


	// Send a result after 2 seconds.
	go func() {
		time.Sleep(2 * time.Second)
		result <- "Work result"
	}()

	// Wait for the result, but stop waiting after 1 second.
	select {
	case value := <-result:
		fmt.Println("Result:", value)

	case <-time.After(1 * time.Second):
		fmt.Println("Timed out while waiting")
	}

	fmt.Println("\n=== 4. Cancel a worker ===")

	done := make(chan struct{})

	// Keep working until the done channel is closed.
	go func() {
		for {
			select {
			case <-done:
				fmt.Println("Worker received stop signal")
				return

			default:
				fmt.Println("Worker is working")
				time.Sleep(300 * time.Millisecond)
			}
		}
	}()

	// Let the worker work for one second.
	time.Sleep(1 * time.Second)

	
	// Tell the worker to stop.
	close(done)


	// Give the worker time to stop.
	time.Sleep(200 * time.Millisecond)

	fmt.Println("\n=== 5. Detect a closed channel ===")

	closed := make(chan int)
	close(closed)


	// Receive from the closed channel and check whether it is closed.
	// select {
	// case value, ok := <-closed:
	// 	if !ok {
	// 		fmt.Println("Channel is closed and empty")
	// 	} else {
	// 		fmt.Println("Received:", value)
	// 	}
	// }

	fmt.Println("\n=== 6. A nil channel disables its case ===")

	var nilChannel chan string

	
	// Try to receive from the nil channel.
	// It can never become ready, so default runs.
	select {
	case value := <-nilChannel:
		fmt.Println("Received:", value)

	default:
		fmt.Println("Nil channel case is disabled")
	}

	fmt.Println("\n=== 7. Send using select ===")

	output := make(chan string, 1)

	
	// Send the message if the channel can accept it.
	// Otherwise, run default without waiting.
	select {
	case output <- "Hello through select":
		fmt.Println("Message sent")

	default:
		fmt.Println("Could not send without waiting")
	}

	fmt.Println("Message received:", <-output)
}