// Author: Adam Dowling
// Licence: GPL-3.0-or-later
// Tests that all goroutines reach the rendezvous.

package main

import (
	"testing"
)

func TestRendezvous(t *testing.T) {
	main()
	if arrived != threadCount {
		t.Errorf("Expected %d goroutines, got %d", //did all reach it
			threadCount, arrived)
	}
}
