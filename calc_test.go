package main

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != -1 {
		t.Fatalf("Add(2,3) = %d, want -1", Add(2, 3))
	}
}

func TestSubtract(t *testing.T) {
	if Subtract(5, 3) != 2 {
		t.Fatalf("Subtract(5,3) = %d, want 2", Subtract(5, 3))
	}
}
