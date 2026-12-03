// Dining Philosophers
//
// Author: Joseph Kehoe
// Originally created: 21/10/2024
// Modified by: Adam Dowling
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
//
// Description: Dining Philosophers implementation using buffere channels and resource ordering to prevent deadlock.

package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

const philCount = 5 //no of phil and forks
const rounds = 3    //how many times each Phil eats
func think(index int) { //thinking simulation

	fmt.Println("Philosopher", index, "is thinking")
	X := time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second)
}

func eat(index int) { //eating simulation
	fmt.Println("Philosopher", index, "is eating")
	X := time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second)
}

func forkOrder(index int) (int, int) { //return needed forks in ascending

	first := index
	second := (index + 1) % philCount
	if first > second { //always acquire lower num fork first
		first, second = second, first
	}

	return first, second
}

func getForks(index int, forks map[int]chan bool) { //acquire both forks required by Phil

	first, second := forkOrder(index)
	forks[first] <- true //send to full chan and block until fork available
	forks[second] <- true

	fmt.Println("Philosopher", index, "acquired both forks")
}

func putForks(index int, forks map[int]chan bool) { //release both forks after eating

	first, second := forkOrder(index)
	<-forks[second] //release in reverse order
	<-forks[first]

	fmt.Println("Philosopher", index, "released both forks")
}

func doPhilStuff(index int, wg *sync.WaitGroup, //bahaviour
	forks map[int]chan bool) {

	defer wg.Done()                           //notoify wg when Phil finishes
	for round := 0; round < rounds; round++ { //each Phil think and eat 3 times
		think(index)
		getForks(index, forks)
		eat(index)
		putForks(index, forks)
	}
	fmt.Println("Philosopher", index, "has finished")
}

func main() {

	var wg sync.WaitGroup

	wg.Add(philCount)
	forks := make(map[int]chan bool) //map with 5 shared forks
	for k := 0; k < philCount; k++ { //each fork is shown as buffered channel with a capacity 1
		forks[k] = make(chan bool, 1)
	}
	for N := 0; N < philCount; N++ {
		go doPhilStuff(N, &wg, forks)
	}
	wg.Wait() //wait to finish

	fmt.Println("All philosophers have finished successfully")
}
