# Concurrency in Go

**Concurrent** program can start all three tasks and allow each to make progress while others are waiting with the help of context switching.

**Parallel** program can actually execute multiple tasks simultaneously on different CPU cores

**Polling** is the act of checking whether work in that queue is ready to be handled.

![alt text](/assets/concurrent-parallel.png)

# Goroutines Architecture

G1, G2, G3 etc.. are goroutines

Many OS threads process group of goroutines

![alt text](/assets/concurrency-architecture.png)

# Why Go routines are lightweight ?

- Because of their stack size, which is much smaller than OS threads.
- Go routines does not create OS thread for each goroutine the sheduler handles it.
- The OS thread create a big stack reservation, but Go routines create a small stack reservation.
- This makes the Go routines lightweight.

# Go Scheduler

- The Go scheduler used to manage the execution of goroutines on a smaller number of OS threads.
- Go's scheduler is commonly described using the G-M-P model.

- G — Goroutine
  The goroutine that contains your executing Go function, its stack, and runtime execution state.
- M — Machine
  An OS thread. This is the actual thread that executes machine instructions.
- P — Processor
  A runtime resource required for an M to execute Go code. It holds scheduler resources and a local goroutine run queue.

```
              Go Scheduler
                   |
           +-------+-------+
           |               |
          P0              P1
           |               |
           M0              M1
           |               |
       OS Thread        OS Thread
           |               |
          G1              G4
          G2              G5
          G3              G6

A P can execute Go code through an M. The M runs one goroutine at a time.

The P's local run queue contains goroutines ready to execute.
```

## What does GOMAXPROCS control?

```go
// GOMAXPROCS controls how many Ps can execute Go code simultaneously.

For example:
runtime.GOMAXPROCS(2)
```

This allows at most two Ps to execute Go code at once, so at most two goroutines can be executing Go code simultaneously in the normal scheduler model.

## How Goroutines are Created

1. Creates a goroutine structure.
2. Initializes its stack and execution state.
3. Places it into a runnable queue.
4. A scheduler finds a P and an M available to execute it.
5. The M begins running the goroutine's Go code.

## Where are runnable goroutines stored?

Go has multiple run queues:

- A local run queue associated with each P.
- A global run queue shared by the scheduler.

First priority is for local queues if empty then go for global queue.

## Work Stealing

Work stealing means an idle scheduler processor can take runnable work from another processor's queue.
The P1 steals work from P0 because its empty

```go
Example:
P0 queue: G1 G2 G3 G4
P1 queue: empty
```

# Go routine states

- Running: The goroutine is currently executing on an M.
- Runnable: The goroutine is ready to run but is waiting for an M to execute it.
- Waiting: The goroutine is blocked waiting for some event to occur (e.g., I/O completion, timer expiration, channel operation, etc.).
- Stopped: The goroutine has finished executing.
- Dead: The goroutine has been terminated.

# A lifecycle may looks like this

```
Runnable
   |
   v
Running
   |
   v
Waiting for channel
   |
   v
Runnable when channel receives data
   |
   v
Running
   |
   v
Dead
```

# How Channels Work

- Channel is a synchronous object for go routines.
- Channel can control the go routines lifecycle.
- When a goroutine send value the sender blocks until the receiver receives the value. Internally when value sent the go routine in the sheduler moves to waiting state. once receiver receives the value, the sender goroutine awake and moved back to runnable state.

```
Sender G1                  Receiver G2
    |                          |
    | ch <- 10                 | <- ch
    |                          |
    +------ synchronization ---+
                 |
                 v
             value 10
```

# How mutex works internally

- A mutex is a synchronization primitive that allows only one goroutine to access a shared resource at a time.
- It locks the resource and other goroutines wait for the lock to be released.

Examples

```
// G1 locks the mutex
// G2 tries to lock the mutex but blocks so the G2 moves to waiting state
// G1 unlocks the mutex
// G2 wakes up and locks the mutex
// G2 unlocks the mutex
```

# What is a data race?

A data race occurs when:

- Two goroutines access the same memory location concurrently.
- At least one access is a write.
- The accesses are not properly synchronized.

The Go routines create a seperate stack for each go routines and the main function is also a go routine called as main goroutine
