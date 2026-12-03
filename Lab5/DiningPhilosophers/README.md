
# Lab 5 - Dining Philosophers

## Author
Adam Dowling

## Module
Concurrent Development Y4 SETU

## Description

This lab demonstrates the Dining Philosophers problem using concurrent programming in Go.

Five philosophers sit around a table with five shared forks. Each philosopher requires two neighbouring forks to eat.

Each philosopher repeatedly thinks, acquires two forks, eats and releases both forks.

## Deadlock Prevention

The original implementation could deadlock if every philosopher acquired their first fork and waited for their second fork.

This implementation prevents circular-wait deadlock using resource ordering.

Every philosopher acquires the lower-numbered fork before the higher-numbered fork.

This removes the circular dependency between the philosophers.

## Implementation

- Goroutines represent the five philosophers.
- Buffered channels represent the shared forks.
- Each channel has a capacity of one.
- Resource ordering prevents circular-wait deadlock.
- A WaitGroup waits for all philosophers to finish.
- Random delays simulate thinking and eating.
- Each philosopher completes three rounds.

## Requirements

- Go 1.22 or later, subject to go.mod requirements.
- No external dependencies.

## Running the Program

    go run dinPhil.go

The program finishes when all five philosophers have completed their three rounds.

## Testing

    go test -v -timeout 10s

### TestForkOrder

Verifies that each philosopher acquires their forks in ascending numerical order.

### TestDiningPhilosophers

Verifies that philosophers can repeatedly acquire and release forks concurrently and that all forks are released when execution finishes. Both tests passed successfully during development.

## Limitations

Resource ordering prevents circular-wait deadlock but does not guarantee fairness or prevent starvation under every possible scheduling condition.

## Licence

This lab is distributed under the GNU General Public License v3.0 or later. The original template was provided by Dr. Joseph Kehoe. See the LICENSE file for further information.