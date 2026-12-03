// Author: Adam Dowling
// Tests the maximum number of concurrent semaphore users.

package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestSemaphore(t *testing.T) {

	max := 5
	sem := initSemaphore(max)

	var wg sync.WaitGroup
	var active atomic.Int32

	wg.Add(20)

	for i := 0; i < 20; i++ {

		go func() {

			defer wg.Done()

			sem.acquire()
			current := active.Add(1)
			if current > int32(max) { //nbo more than 5 active
				t.Error("Semaphore capacity exceeded")
			}

			active.Add(-1)

			sem.release()
		}()
	}

	wg.Wait()
	if len(sem.theCounter) != 0 { //permits must be released
		t.Error("Semaphore permits were not released")
	}
}
