// Go Essentials - Signalling
// Original Author: Dr. Joseph Kehoe
// Modified by: Adam Dowling
//
// Description: Demonstrates signalling and synchronisation
// between two goroutines using an unbuffered channel.

package main

import (
	"fmt"
	"sync"
	"time"
)

func runSignalling(delay time.Duration) []string { //2 goRouts use channel signalling
	var wg sync.WaitGroup
	var mutex sync.Mutex
	barrier := make(chan bool) //unbuffered use

	var results []string             //store order of completed tasks
	record := func(message string) { //record and print
		mutex.Lock()
		results = append(results, message)
		fmt.Println(message)
		mutex.Unlock()
	}

	doStuffOne := func() { //goRout 1
		defer wg.Done()
		record("StuffOne - Part A")
		barrier <- true //wait until goRout 2 gets signal
		record("StuffOne - Part B")
	}

	doStuffTwo := func() { //goRout 2
		defer wg.Done()
		time.Sleep(delay) //longer task
		record("StuffTwo - Part A")
		<-barrier //get signal from goRout 1
		record("StuffTwo - Part B")
	}
	wg.Add(2)

	go doStuffOne() //launch goRouts
	go doStuffTwo()
	wg.Wait() //wait for both to finish
	return results
}

func main() {

	runSignalling(5 * time.Second)
}
