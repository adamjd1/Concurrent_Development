// Original Author: Dr. Joseph Kehoe
// Modified by: Adam Dowling
// Description: A simple barrier implemented using a struct, mutex and unbuffered channel.

package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// the barrier struct stores all the information required to synchronise the gorouts
type barrier struct {
	theChan chan bool
	theLock sync.Mutex
	total   int
	count   int
}

// Creates and initialises a new barrier
func createBarrier(N int) *barrier {
	return &barrier{
		theChan: make(chan bool),
		total:   N, //N shows the number of gorouts
		count:   0,
	}
}

func (b *barrier) wait() { //block gorouts until everyone reaches barrier

	b.theLock.Lock()        //protect shared counter
	b.count++               //record when arrived
	if b.count == b.total { //has every gorout arrived

		b.theLock.Unlock()               //unlock before block channel operation
		for i := 0; i < b.total-1; i++ { //get a signal from eahc gorout waiting
			<-b.theChan
		}

	} else {

		b.theLock.Unlock() //other gorouts can update counters
		b.theChan <- true  //block until final gorout arrives
	}
}

func WorkWithRendezvous(wg *sync.WaitGroup, Num int, //before and after
	theBarrier *barrier) bool {

	defer wg.Done()
	X := time.Duration(rand.IntN(5)) //different times
	time.Sleep(X * time.Second)
	fmt.Println("Part A", Num)
	theBarrier.wait() //until all arrive
	fmt.Println("Part B", Num)
	return true
}

func main() {

	var wg sync.WaitGroup
	threadCount := 5
	theBarrier := createBarrier(threadCount) //create for 5 gorouts
	wg.Add(threadCount)
	for N := 0; N < threadCount; N++ { //lsunch
		go WorkWithRendezvous(&wg, N, theBarrier)
	}
	wg.Wait() //finish
}
