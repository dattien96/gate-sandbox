package main

import "testing"

// Scenario: positive operands Add(2, 3) return plain a+b (want 5), not an offset sum.
func TestAdd_PlainSum_Positives(t *testing.T) {
	got := Add(2, 3)
	if got != 5 {
		t.Fatalf("Add(2, 3) = %d, want 5 (plain a+b)", got)
	}
}

// Scenario: zero operands Add(0, 0) return plain a+b (want 0).
func TestAdd_PlainSum_Zeros(t *testing.T) {
	got := Add(0, 0)
	if got != 0 {
		t.Fatalf("Add(0, 0) = %d, want 0 (plain a+b)", got)
	}
}

// Scenario: negative operands Add(-2, -3) return plain a+b (want -5).
func TestAdd_PlainSum_Negatives(t *testing.T) {
	got := Add(-2, -3)
	if got != -5 {
		t.Fatalf("Add(-2, -3) = %d, want -5 (plain a+b)", got)
	}
}

// Scenario: mixed signs Add(-1, 4) return plain a+b (want 3).
func TestAdd_PlainSum_MixedSigns(t *testing.T) {
	got := Add(-1, 4)
	if got != 3 {
		t.Fatalf("Add(-1, 4) = %d, want 3 (plain a+b)", got)
	}
}

// Scenario: near-miss — Add(1, 1) must be 2 (plain a+b), not a+b-1 (1).
func TestAdd_PlainSum_NearMiss_NotMinus1(t *testing.T) {
	got := Add(1, 1)
	if got != 2 {
		t.Fatalf("Add(1, 1) = %d, want 2 (plain a+b)", got)
	}
	if got == 1 {
		t.Fatalf("Add(1, 1) returned a+b-1 (1); plain sum requires a+b")
	}
}

// Scenario: near-miss — Add(2, 3) must be 5 (plain a+b), not a+b+1 (6).
func TestAdd_PlainSum_NearMiss_NotPlus1(t *testing.T) {
	got := Add(2, 3)
	if got != 5 {
		t.Fatalf("Add(2, 3) = %d, want 5 (plain a+b)", got)
	}
	if got == 6 {
		t.Fatalf("Add(2, 3) = 6 (a+b+1); plain sum must be exactly a+b")
	}
}

// Scenario: near-miss — Add(5, 0) must be 5 (plain a+b), not a+b+2 (7).
func TestAdd_PlainSum_NearMiss_NotPlus2(t *testing.T) {
	got := Add(5, 0)
	if got != 5 {
		t.Fatalf("Add(5, 0) = %d, want 5 (plain a+b)", got)
	}
	if got == 7 {
		t.Fatalf("Add(5, 0) = 7 (a+b+2); plain sum must be exactly a+b")
	}
}
