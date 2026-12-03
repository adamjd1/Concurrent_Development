// Author: Adam Dowling
// Tests concurrent atomic increments.

package main

import "testing"

func TestAtomicTotal(t *testing.T) {

	result := calculateTotal(10, 1000)

	if result != 10000 {
		t.Errorf("Expected 10000, got %d", result)
	}
}
