// Barrier.go
// Copyright (C) 2024 Dr. Joseph Kehoe
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

// Author: Dr. Joseph Kehoe
// Modified by: Adam Dowling
// Description: Implementation of a simple barrier using a mutex and semaphore.

package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"
)

const totalRoutines = 10 //no of go routuines

var theLock sync.Mutex                                //protect shared counter
var count int                                         //count goroutines that are reached barrier
var sem = semaphore.NewWeighted(int64(totalRoutines)) //prevent goroutines from barrier passage
var ctx = context.Background()                        //context for semaphore

// doStuff performs Part A, waits at the barrier and then performs Part B.
func doStuff(goNum int, wg *sync.WaitGroup) bool {
	defer wg.Done() //notify when goRout finishes
	time.Sleep(time.Second)
	fmt.Println("Part A", goNum)
	theLock.Lock()              //lock before modify counter
	count++                     //goRout has reached barrier
	if count == totalRoutines { //last goRout release sema
		sem.Release(int64(totalRoutines))
	}
	theLock.Unlock()                            //other goRouts can access now
	if err := sem.Acquire(ctx, 1); err != nil { //wait for all to finish A
		return false
	}
	// Part B can only begin after the barrier opens.
	fmt.Println("Part B", goNum) //aFTER bARRIER oPENS

	return true
}

func main() {

	var wg sync.WaitGroup
	//acquire every semaphore permit at the beginning and then cose barrier
	if err := sem.Acquire(ctx, int64(totalRoutines)); err != nil {
		return
	}

	wg.Add(totalRoutines)                //set num of goRoutrs
	for i := 0; i < totalRoutines; i++ { //10
		go doStuff(i, &wg)
	}
	wg.Wait() //wait for all before exiting
}
