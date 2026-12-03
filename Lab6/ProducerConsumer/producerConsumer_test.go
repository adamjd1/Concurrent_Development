// Author: Adam Dowling
// Licence: GPL-3.0-or-later
// Tests the shared buffer and concurrent event processing.

package main

import (
	"sync"
	"testing"
)

func TestBuffer(t *testing.T) { //make sure all removed first in first out

	b := createBuffer(2)

	// Add two events.
	b.put(Event{ID: 1})
	b.put(Event{ID: 2})
	first := b.get() //get both events
	second := b.get()

	if first.ID != 1 || second.ID != 2 { //chek order
		t.Error("Events were not retrieved in FIFO order")
	}

	if len(b.buffer) != 0 { //is buffer empty
		t.Error("Buffer should be empty")
	}
}

func TestProducerConsumer(t *testing.T) {

	//buffer forces producers and consumers to wait for available space and item
	b := createBuffer(2)

	var wg sync.WaitGroup
	totalEvents := 10
	results := make(chan int, totalEvents) //store event id
	wg.Add(2)
	go func() { //prod
		defer wg.Done()
		for i := 0; i < totalEvents; i++ {
			b.put(Event{ID: i})
		}
	}()

	go func() { //consumer
		defer wg.Done()
		for i := 0; i < totalEvents; i++ {
			event := b.get()
			results <- event.ID
		}
	}()

	wg.Wait()

	close(results)
	seen := make(map[int]bool) //event only once
	for id := range results {
		if seen[id] {
			t.Errorf("Duplicate event consumed: %d", id)
		}
		seen[id] = true
	}

	for i := 0; i < totalEvents; i++ {
		if !seen[i] {
			t.Errorf("Missing event: %d", i)
		}
	}

	if len(b.buffer) != 0 { //no events left in buffer?
		t.Error("Buffer should be empty")
	}

	if len(b.spaces) != 2 { //all speces available again?
		t.Error("Not all buffer spaces were restored")
	}
}
