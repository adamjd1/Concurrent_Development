// Go Essentials - Mutex
// Author: Dr. Joseph Kehoe
// Modified by: Adam Dowling
//
// Description: Demonstrates mutual exclusion using
// a mutex to protect a shared counter.

package main

import (
	"fmt"
	"sync"
)

func adds(n int, total *int64, theLock *sync.Mutex, //inc counter protected by mutex
	wg *sync.WaitGroup) bool {

	defer wg.Done()
	for i := 0; i < n; i++ {
		theLock.Lock()   //critical section
		(*total)++       //modify counter
		theLock.Unlock() //leave critical section
	}
	return true
}

func calculateTotal(workers int, increments int) int64 { //goRout creation and return total

	var total int64
	var theLock sync.Mutex
	var wg sync.WaitGroup

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go adds(increments, &total, &theLock, &wg)
	}
	wg.Wait()
	return total
}

func main() {

	total := calculateTotal(10, 1000)

	fmt.Println("Final mutex total:", total)
}
