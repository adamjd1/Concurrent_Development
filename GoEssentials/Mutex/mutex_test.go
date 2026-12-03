// Author: Adam Dowling
// Tests mutual exclusion of a shared counter.

package main

import "testing"

func TestMutexTotal(t *testing.T) {

	result := calculateTotal(10, 1000)

	if result != 10000 {
		t.Errorf("Expected 10000, got %d", result)
	}
}
