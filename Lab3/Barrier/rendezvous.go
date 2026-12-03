// Rendezvous.go
// Author: Dr. Joseph Kehoe
// Modified by: Adam Dowling
// Licence: GPL-3.0-or-later
//
// Description: Implementation of a rendezvous using goroutines, a mutex and a channel.

package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

const threadCount = 5            //no of goroutines
var mutex sync.Mutex             //protect counter
var arrived int                  //record no of goRouts arriving
var rendezvous = make(chan bool) //synchronise goRouts

// performs Part A waits for all gorouts to arrive then do Part B
func WorkWithRendezvous(wg *sync.WaitGroup, Num int) bool {
	defer wg.Done()     //let wg know when goRout finishes
	var X time.Duration //gen random wait time 0-4 secs
	X = time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second) //different exec times
	fmt.Println("Part A", Num)
	mutex.Lock() //lock before access to counter
	arrived++

	// The last goroutine to arrive closes the channel, then all waiting gorouts can move on
	if arrived == threadCount {
		close(rendezvous)
	}
	mutex.Unlock()
	<-rendezvous               //wait until rendez chan closes
	fmt.Println("Part B", Num) //when all gorouts arive
	return true
}

func main() {

	var wg sync.WaitGroup
	wg.Add(threadCount)                //set num
	for N := 0; N < threadCount; N++ { //5
		go WorkWithRendezvous(&wg, N)
	}
	wg.Wait() //wait until all finish
}
