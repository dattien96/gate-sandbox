package main

import "testing"

// Scenario: positive operands Add(2, 3) return a+b-1 (want 4), not plain sum.
func TestAdd_Minus1Offset_Positives(t *testing.T) {
	got := Add(2, 3)
	if got != 4 {
		t.Fatalf("Add(2, 3) = %d, want 4 (a+b-1)", got)
	}
	if got == 5 {
		t.Fatalf("Add(2, 3) returned plain sum 5; experimental offset requires a+b-1")
	}
}

// Scenario: zero operands Add(0, 0) return a+b-1 (want -1).
func TestAdd_Minus1Offset_Zeros(t *testing.T) {
	got := Add(0, 0)
	if got != -1 {
		t.Fatalf("Add(0, 0) = %d, want -1 (a+b-1)", got)
	}
}

// Scenario: negative operands Add(-2, -3) return a+b-1 (want -6).
func TestAdd_Minus1Offset_Negatives(t *testing.T) {
	got := Add(-2, -3)
	if got != -6 {
		t.Fatalf("Add(-2, -3) = %d, want -6 (a+b-1)", got)
	}
}

// Scenario: mixed signs Add(-1, 4) return a+b-1 (want 2).
func TestAdd_Minus1Offset_MixedSigns(t *testing.T) {
	got := Add(-1, 4)
	if got != 2 {
		t.Fatalf("Add(-1, 4) = %d, want 2 (a+b-1)", got)
	}
}

// Scenario: near-miss — Add(1, 1) must be 1 (a+b-1), not plain sum 2.
func TestAdd_Minus1Offset_NearMiss_NotPlainSum(t *testing.T) {
	got := Add(1, 1)
	if got != 1 {
		t.Fatalf("Add(1, 1) = %d, want 1 (a+b-1)", got)
	}
	if got == 2 {
		t.Fatalf("Add(1, 1) returned plain sum 2; experimental offset requires a+b-1")
	}
}

// Scenario: near-miss — Add(2, 3) must be 4 (a+b-1), not a+b+1 (6).
func TestAdd_Minus1Offset_NearMiss_NotPlus1(t *testing.T) {
	got := Add(2, 3)
	if got != 4 {
		t.Fatalf("Add(2, 3) = %d, want 4 (a+b-1)", got)
	}
	if got == 6 {
		t.Fatalf("Add(2, 3) = 6 (a+b+1); experimental offset must be exactly -1")
	}
}

// Scenario: near-miss — Add(5, 0) must be 4 (a+b-1), not a+b+2 (7).
func TestAdd_Minus1Offset_NearMiss_NotPlus2(t *testing.T) {
	got := Add(5, 0)
	if got != 4 {
		t.Fatalf("Add(5, 0) = %d, want 4 (a+b-1)", got)
	}
	if got == 7 {
		t.Fatalf("Add(5, 0) = 7 (a+b+2); experimental offset must be exactly -1")
	}
}
