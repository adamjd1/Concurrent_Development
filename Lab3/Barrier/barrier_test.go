// Author: Adam Dowling
// Licence: GPL-3.0-or-later
// Tests that all goroutines reach the barrier.

package main

import (
	"testing"
)

func TestBarrier(t *testing.T) {
	main() //run barrier
	if count != totalRoutines {
		t.Errorf("Expected %d goroutines, got %d", //did all reach barrier
			totalRoutines, count)
	}
}
