
# Lab 4 - Reusable Barrier

## Author
Adam Dowling

## Module
Concurrent Development Y4 SETU

## Description

This lab demonstrates struct-based barriers and reusable barriers using concurrent programming in Go.

## Objectives

- Implement a barrier using a Go struct.
- Replace mutex-based synchronisation with atomic variables
  in the reusable barrier.
- Allow a barrier to be reused across multiple rounds.
- Test both barrier implementations.

## Struct Barrier

The struct-based barrier stores its channel, mutex, arrival counter and total number of goroutines inside a single struct.

Five goroutines execute Part A before waiting at the barrier. Once all five goroutines arrive, they are permitted to execute Part B.

## Reusable Barrier

The reusable barrier uses atomic variables and channels instead of a mutex.

Each barrier generation contains an atomic arrival counter and a channel. When the final goroutine arrives, a new generation is created and the current channel is closed, releasing the waiting goroutines.

Ten goroutines demonstrate the reusable barrier across three rounds.

## Requirements

- Go 1.22 or later, subject to go.mod requirements.
- No external dependencies.

## Running the Programs

Run the struct-based barrier:

    go run barrierStruct.go

Run the reusable barrier:

    go run reusableBarrier.go

## Testing

Test the struct-based barrier:

    go test -v -timeout 10s barrierStruct.go barrierStruct_test.go

Test the reusable barrier:

    go test -v -timeout 10s reusableBarrier.go reusableBarrier_test.go

The tests verify that participating goroutines reach the barrier and that the reusable barrier synchronises goroutines correctly across multiple rounds.

## Licence

This lab is distributed under the GNU General Public License v3.0 or later.
The original templates were provided by Dr. Joseph Kehoe.
See the LICENSE file for further information.
