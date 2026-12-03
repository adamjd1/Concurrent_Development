// Author: Adam Dowling
// Tests Collatz calculations and concurrent workers.

package main

import "testing"

func TestCollatzSteps(t *testing.T) {

	if collatzSteps(6) != 8 {
		t.Error("Expected 8 Collatz steps for input 6")
	}

	if collatzSteps(1) != 0 {
		t.Error("Expected 0 Collatz steps for input 1")
	}
}

func TestConcurrentCollatz(t *testing.T) {

	results := calculateCollatz(64, 5)

	if len(results) != 64 {
		t.Fatal("Expected 64 results")
	}
	for i, result := range results { //compare

		expected := collatzSteps(i + 1)

		if result != expected {
			t.Errorf("Incorrect result for input %d", i+1)
		}
	}
}
