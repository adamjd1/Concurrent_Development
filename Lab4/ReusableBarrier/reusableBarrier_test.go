// Author: Adam Dowling
// Licence: GPL-3.0-or-later
// Tests that the same barrier can be reused.

package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestReusableBarrier(t *testing.T) {

	total := 10
	rounds := 5
	b := createReusableBarrier(total)
	var wg sync.WaitGroup
	arrivals := make([]atomic.Int32, rounds) //barrier gets there seperately per round
	wg.Add(total)
	for i := 0; i < total; i++ { //create 10
		go func() {
			defer wg.Done()
			for round := 0; round < rounds; round++ { //reuse barrier
				arrivals[round].Add(1)
				b.wait()
				if arrivals[round].Load() != int32(total) { //check everyone arrived
					t.Errorf("Barrier failed in round %d",
						round+1)
				}
			}
		}()
	}

	wg.Wait()
}
