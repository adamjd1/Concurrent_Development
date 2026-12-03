// ReusableBarrier.go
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
// Description: Reusable barrier using atomic variables and channels instead of a mutex.

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type generation struct { //one round of barrier
	arrived atomic.Int32 //atomic variable records num of arrival
	theChan chan bool    //channel for release waiting gorouts
}

type reusableBarrier struct { //store info
	total   int32                      //num of gorouts
	current atomic.Pointer[generation] //pointer to barrier genertion
}

func createReusableBarrier(total int) *reusableBarrier { //ctrate and init

	b := &reusableBarrier{
		total: int32(total),
	}

	b.current.Store(&generation{ //create first
		theChan: make(chan bool),
	})
	return b
}

func (b *reusableBarrier) wait() { //wait until gorouts all reach current barrier

	g := b.current.Load()       //get current barrier generation
	arrived := g.arrived.Add(1) //atom increment
	if arrived == b.total {     //is it final gorout?
		b.current.Store(&generation{ //for new generation on the next round
			theChan: make(chan bool),
		})
		close(g.theChan) //release wiaitng for current round
	} else {
		<-g.theChan //wait for final gorout to close channel
	}
}

func doStuff(goNum int, wg *sync.WaitGroup,
	b *reusableBarrier, rounds int) bool {
	defer wg.Done()
	for round := 1; round <= rounds; round++ {
		time.Sleep(time.Second) //work being done simulated
		fmt.Println("Round", round, "- Part A", goNum)
		b.wait() //wait for all to finish A

		fmt.Println("Round", round, "- Part B", goNum)
		b.wait() //all must be finished B before next round
	}
	return true
}

func main() {

	totalRoutines := 10
	rounds := 3

	var wg sync.WaitGroup
	b := createReusableBarrier(totalRoutines) //one barr for 10 gorouts
	wg.Add(totalRoutines)
	for i := 0; i < totalRoutines; i++ { //launch
		go doStuff(i, &wg, b, rounds)
	}
	wg.Wait() //done all rounds
}
