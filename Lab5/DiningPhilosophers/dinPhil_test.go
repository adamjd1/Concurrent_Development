// Author: Adam Dowling
// Licence: GPL-3.0-or-later
// Tests resource ordering and concurrent fork acquisition.

package main

import (
	"sync"
	"testing"
)

func TestForkOrder(t *testing.T) { //every philosopher should acquire fork in ascending order

	for i := 0; i < philCount; i++ {
		first, second := forkOrder(i)
		if first >= second {
			t.Errorf("Incorrect fork order for philosopher %d", i)
		}
	}
}

func TestDiningPhilosophers(t *testing.T) { //philosophers can repeatedly acquire and relase forks without deadlockin

	var wg sync.WaitGroup

	forks := make(map[int]chan bool)

	for i := 0; i < philCount; i++ {
		forks[i] = make(chan bool, 1)
	}

	wg.Add(philCount)

	for i := 0; i < philCount; i++ {

		go func(index int) {
			defer wg.Done()
			for round := 0; round < 3; round++ {
				getForks(index, forks)
				putForks(index, forks)
			}
		}(i)
	}
	wg.Wait()                        //wait for all to finish
	for i := 0; i < philCount; i++ { //have all 5 been released

		if len(forks[i]) != 0 {
			t.Errorf("Fork %d was not released", i)
		}
	}
}
