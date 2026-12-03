// Author: Adam Dowling
// Tests synchronisation between two goroutines.

package main

import (
	"strings"
	"testing"
)

func TestSignalling(t *testing.T) {
	results := runSignalling(0) //no delay

	if len(results) != 4 {
		t.Fatal("Expected four operations")
	}

	for i := 0; i < 2; i++ { //a run first

		if !strings.HasSuffix(results[i], "Part A") {
			t.Error("Part B executed before Part A finished")
		}
	}

	for i := 2; i < 4; i++ { //b last

		if !strings.HasSuffix(results[i], "Part B") {
			t.Error("Incorrect signalling order")
		}
	}
}
