
# Go Essentials - Concurrent Development

## Author
Adam Dowling

## Module
Concurrent Development Y4 SETU

## Description

This project demonstrates five fundamental concepts of concurrent programming using Go.

The implementations are based on teaching material provided by Dr. Joseph Kehoe.

## Atomic Variables

Demonstrates atomic operations on a shared counter using sync/atomic.

Ten goroutines increment a shared counter 1000 times each, producing an expected total of 10000.

## Mutex

Demonstrates mutual exclusion using sync.Mutex.

A mutex protects the shared counter from simultaneous modification by multiple goroutines.

## Semaphore

Implements a counting semaphore using a struct and a buffered channel.

The semaphore provides initialisation, acquire and release operations.

Twenty tasks are executed with a maximum of five tasks running concurrently.

## Weighted Semaphore Example

Demonstrates the golang.org/x/sync/semaphore package using concurrent Collatz sequence calculations.

A weighted semaphore limits the number of active workers.

## Signalling

Demonstrates synchronisation between two goroutines using an unbuffered channel.

Both goroutines must complete Part A before either can begin Part B.

## Requirements

- Go, as specified in go.mod.
- golang.org/x/sync/semaphore.

## Installation

    go mod download

## Running the Programs

Atomic:

    go run ./Atomic

Mutex:

    go run ./Mutex

Semaphore:

    go run ./Semaphore

Weighted Semaphore:

    go run ./SemaphoreExample

Signalling:

    go run ./Signalling

## Testing

Run all unit tests:

    go test -v -timeout 10s ./...

## Test Results

- TestAtomicTotal: PASS
- TestMutexTotal: PASS
- TestSemaphore: PASS
- TestCollatzSteps: PASS
- TestConcurrentCollatz: PASS
- TestSignalling: PASS

All six unit tests passed successfully during
development.

## References

Teaching materials provided by Dr. Joseph Kehoe, SETU.

Go standard library documentation:

https://pkg.go.dev/sync

https://pkg.go.dev/sync/atomic

Weighted semaphore example:

https://pkg.go.dev/golang.org/x/sync/semaphore

## Licensing

Original teaching material retains its existing copyright and licensing conditions.

The weighted semaphore example is adapted from the Go Authors' BSD-licensed example.

See SemaphoreExample/LICENSE for its licence. Original contributions are covered by the repository's MIT licence, where applicable.
