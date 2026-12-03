
# Lab 6 - Producer Consumer

## Author
Adam Dowling

## Module
Concurrent Development Y4 SETU 

## Description

This lab demonstrates the Producer Consumer problem using concurrent programming in Go.

Producers generate events and add them to a shared finite buffer. Consumers remove events from the buffer and process them.

## Implementation

The implementation uses a SafeBuffer struct containing:

- A shared buffer for storing events.
- A mutex to protect access to the buffer.
- An items semaphore to track available events.
- A spaces semaphore to track available buffer spaces.

The semaphores are implemented using buffered Go channels.

Producers wait when the buffer is full, and consumers wait when the buffer is empty.

Events are removed using FIFO (First In, First Out) ordering.

## Configuration

- Producers: 3
- Consumers: 3
- Buffer capacity: 5
- Events per producer: 5
- Total events: 15

## Deadlock Prevention

Producers wait for an available space before locking the mutex.

Consumers wait for an available item before locking the mutex.

This prevents goroutines from holding the mutex while waiting for an unavailable item or space.

## Requirements

- Go, as specified in go.mod.
- No external dependencies.

## Running the Program

    go run producerConsumer.go

The program finishes when all 15 events have been produced and consumed.

The buffer should contain zero remaining items.

## Testing

    go test -v -timeout 10s

### TestBuffer

Verifies that events are removed in FIFO order and that the buffer is emptied correctly.

### TestProducerConsumer

Verifies that concurrent production and consumption operate correctly without missing or duplicate events.

## Limitations

The current implementation requires equal numbers of produced and consumed events.

## References

The implementation is based on the Producer Consumer lecture notes and C++ starter material provided by Dr. Joseph Kehoe, SETU.

## Licence

This lab is distributed under the GNU General Public License v3.0 or later.

See the LICENSE file for further information.
