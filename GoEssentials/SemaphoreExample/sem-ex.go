// Go Essentials - Weighted Semaphore Example
// Template provided by Dr. Joseph Kehoe
// Modified by: Adam Dowling
//
// Description: Demonstrates weighted semaphores
// by limiting concurrent Collatz calculations.
// Copyright 2017 The Go Authors. All rights reserved.
// SPDX-License-Identifier: BSD-3-Clause
// See LICENSE for licence information.

package main

import (
	"context"
	"fmt"
	"runtime"

	"golang.org/x/sync/semaphore"
)

func collatzSteps(n int) (steps int) { //calculates the number of Collatz steps required for a positive integer to reach one

	if n <= 0 {
		panic("nonpositive input")
	}

	for n > 1 {
		if n%2 == 0 { //divide even by 2
			n /= 2
		} else {
			const maxInt = int(^uint(0) >> 1) //check overflow
			if n > (maxInt-1)/3 {
				panic("overflow")
			}
			n = 3*n + 1 //multiply odd num by 3 and add 1
		}
		steps++
	}
	return steps
}

func calculateCollatz(size int, maxWorkers int) []int { //calculute multiple

	ctx := context.Background()
	sem := semaphore.NewWeighted(int64(maxWorkers)) //limit num of workers
	out := make([]int, size)
	for i := range out {
		if err := sem.Acquire(ctx, 1); err != nil { //wait until available
			panic(err)
		}
		go func(i int) {
			defer sem.Release(1)
			out[i] = collatzSteps(i + 1) //write separate index
		}(i)
	}
	if err := sem.Acquire(ctx, int64(maxWorkers)); err != nil { //acquire all and wait for every worker
		panic(err)
	}
	sem.Release(int64(maxWorkers)) //restore
	return out
}

func main() {
	maxWorkers := runtime.GOMAXPROCS(0) //use runtime parallelism
	fmt.Println("Maximum workers:", maxWorkers)
	out := calculateCollatz(64, maxWorkers)
	fmt.Println("Collatz results:")
	fmt.Println(out)
}
