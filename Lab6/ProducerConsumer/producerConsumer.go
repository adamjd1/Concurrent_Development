// Producer Consumer
//
// Author: Adam Dowling
// Based on lecture notes and C++ starter code
//
// SPDX-License-Identifier: GPL-3.0-or-later
//
// This program is free software: you can redistribute it
// and/or modify it under the terms of the GNU General
// Public License as published by the Free Software
// Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed WITHOUT ANY WARRANTY.
// See the GNU General Public License for more details.
//
// Description: Producer Consumer implementation using
// a finite buffer, mutex and counting semaphores.

package main

import (
	"fmt"
	"sync"
	"time"
)

const producerCount = 3 //3 producers and 3 consumers
const consumerCount = 3
const numLoops = 5   //events
const bufferSize = 5 //max events

type Event struct { // event is item created by producer
	ID int
}

func (e Event) consume(consumerID int) { //process it

	fmt.Printf("Consumer %d processed event %d\n",
		consumerID, e.ID)

	time.Sleep(100 * time.Millisecond)
}

type SafeBuffer struct { //to store events
	buffer []Event    //shared buffer for events
	mutex  sync.Mutex //protect buffer
	items  chan bool  //count available items
	spaces chan bool  //count num spaces left
}

func createBuffer(size int) *SafeBuffer { //finite
	b := &SafeBuffer{
		buffer: make([]Event, 0, size),
		items:  make(chan bool, size),
		spaces: make(chan bool, size),
	}

	for i := 0; i < size; i++ { //all spaces available
		b.spaces <- true
	}

	return b
}

func (b *SafeBuffer) put(event Event) { //add event
	<-b.spaces                         //wait for availability
	b.mutex.Lock()                     //lock before modification
	b.buffer = append(b.buffer, event) //add to end
	b.mutex.Unlock()
	b.items <- true //more items available
}

func (b *SafeBuffer) get() Event { //remove event
	<-b.items               //wait for availability
	b.mutex.Lock()          //lock before access
	event := b.buffer[0]    //get first event
	b.buffer = b.buffer[1:] //remove from buff
	b.mutex.Unlock()
	b.spaces <- true
	return event
}

func producer(id int, b *SafeBuffer, wg *sync.WaitGroup) { //create and add to b uffer

	defer wg.Done()

	for i := 0; i < numLoops; i++ {
		event := Event{ //get new event id
			ID: id*numLoops + i,
		}

		fmt.Printf("Producer %d created event %d\n",
			id, event.ID)
		b.put(event) //event added to buff
		time.Sleep(50 * time.Millisecond)
	}
}

func consumer(id int, b *SafeBuffer, wg *sync.WaitGroup) { //remove and process

	defer wg.Done()

	for i := 0; i < numLoops; i++ {
		event := b.get()  //get available event
		event.consume(id) //process outside mtx
	}
}

func main() {

	var wg sync.WaitGroup
	b := createBuffer(bufferSize)         //create with 5
	wg.Add(producerCount + consumerCount) //wait for all
	for i := 0; i < producerCount; i++ {  //strat producer
		go producer(i, b, &wg)
	}

	for i := 0; i < consumerCount; i++ { //start consumer
		go consumer(i, b, &wg)
	}
	wg.Wait() //until all finish
	fmt.Println("All events produced and consumed successfully")
	fmt.Println("Remaining items in buffer:", len(b.buffer))
}
