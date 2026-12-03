
# Lab 3 - Simple Barrier and Rendezvous

## Author
Adam Dowling

## Module
Concurrent Development Y4 SETU

## Description

This lab demonstrates synchronisation between concurrent goroutines in Go using barriers and rendezvous

### Barrier

The barrier implementation uses a mutex, a semaphore and a shared counter to synchronise ten goroutines.
All goroutines must complete Part A before any goroutine can begin Part B.

### Rendezvous

The rendezvous implementation uses a mutex, a channel and a shared counter to synchronise five goroutines. Each goroutine waits for a random period before reaching the rendezvous point. The final goroutine closes the channel, allowing all goroutines to continue.

## Requirements

- Go 1.22 or later (subject to dependency requirements)
- golang.org/x/sync/semaphore

## Running the Programs

Download the required dependencies:

    go mod download

Run the Barrier:

    go run barrier.go

Run the Rendezvous:

    go run rendezvous.go

## Testing

Test the Barrier:

    go test -v barrier.go barrier_test.go

Test the Rendezvous:

    go test -v rendezvous.go rendezvous_test.go

Both tests verify that all participating goroutines
reach their synchronisation point and finish execution.

Both tests passed successfully during development.
Manual inspection of the output also confirmed that
all Part A statements appeared before Part B.

## Licence

This lab is licensed under the GNU General Public
License v3.0 or later.

The original barrier template was provided by
Dr. Joseph Kehoe, Copyright 2024.

See the LICENSE file for further information.
