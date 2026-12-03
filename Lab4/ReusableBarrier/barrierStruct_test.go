// Author: Adam Dowling
// Licence: GPL-3.0-or-later
// Tests the struct-based barrier.

package main

import (
	"sync"
	"testing"
)

func TestStructBarrier(t *testing.T) {

	total := 5
	b := createBarrier(total)

	var wg sync.WaitGroup
	wg.Add(total)
	for i := 0; i < total; i++ { //make 5
		go func() {
			defer wg.Done()
			b.wait()
		}()
	}
	wg.Wait()             //wait for finish
	if b.count != total { //verify all gorouts reach barrier
		t.Errorf("Expected %d arrivals, got %d",
			total, b.count)
	}
}
