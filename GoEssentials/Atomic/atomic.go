// Go Essentials - Atomic Variables
// Original Author: Dr. Joseph Kehoe
// Modified by: Adam Dowling
//
// Description: Demonstrates atomic operations on a
// shared counter using concurrent goroutines.

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func addsAtomic(n int, total *atomic.Int64, //increment atomic counter
	wg *sync.WaitGroup) bool {

	defer wg.Done()

	for i := 0; i < n; i++ { //prevent race condition
		total.Add(1)
	}
	return true
}

func calculateTotal(workers int, increments int) int64 { //create goRout return total

	var total atomic.Int64
	var wg sync.WaitGroup

	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go addsAtomic(increments, &total, &wg)
	}

	wg.Wait()           //wait for all to finish
	return total.Load() //get final count
}

func main() {

	total := calculateTotal(10, 1000)

	fmt.Println("Final atomic total:", total)
}
