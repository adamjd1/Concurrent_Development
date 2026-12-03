// Go Essentials - Semaphore
// Author: Dr. Joseph Kehoe
// Modified by: Adam Dowling
//
// Description: Implements a counting semaphore using
// a struct and a buffered channel.

package main

import (
	"fmt"
	"sync"
	"time"
)

// Semaphore controls access to a limited resource.
type semaphore struct { //sem control access to resource
	theCounter chan struct{}
}

func initSemaphore(max int) *semaphore { //create and init
	return &semaphore{
		theCounter: make(chan struct{}, max),
	}
}

func (sem *semaphore) acquire() { //allows blocks when all occupied
	sem.theCounter <- struct{}{}
}

// Releases a semaphore permit.
func (sem *semaphore) release() {

	<-sem.theCounter
}

func main() {

	maxGoroutines := 5
	totalTasks := 20
	sem := initSemaphore(maxGoroutines) //max 5 tasks
	var wg sync.WaitGroup
	wg.Add(totalTasks)
	for i := 0; i < totalTasks; i++ {
		go func(i int) {
			defer wg.Done()
			sem.acquire()       //wait for free permit
			defer sem.release() //release when task finish
			fmt.Printf("Running task %d\n", i)
			time.Sleep(2 * time.Second) //simulate
			fmt.Printf("Finished task %d\n", i)
		}(i)
	}
	wg.Wait() //wait for 20 to finish
	fmt.Println("All tasks completed successfully")
}
