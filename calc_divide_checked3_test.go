package main

import (
	"errors"
	"testing"
)

// Scenario: non-zero divisor DivideChecked3(10, 2) returns quotient 5 with a nil error.
func TestDivideChecked3_NonZeroDivisor(t *testing.T) {
	got, err := DivideChecked3(10, 2)
	if err != nil {
		t.Fatalf("DivideChecked3(10, 2) unexpected error: %v", err)
	}
	if got != 5 {
		t.Fatalf("DivideChecked3(10, 2) = %d, want 5", got)
	}
}

// Scenario: zero divisor DivideChecked3(10, 0) returns (0, ErrDivideByZero).
func TestDivideChecked3_ZeroDivisor(t *testing.T) {
	got, err := DivideChecked3(10, 0)
	if !errors.Is(err, ErrDivideByZero) {
		t.Fatalf("DivideChecked3(10, 0) error = %v, want ErrDivideByZero", err)
	}
	if got != 0 {
		t.Fatalf("DivideChecked3(10, 0) = %d, want 0", got)
	}
}

// Scenario: zero dividend DivideChecked3(0, 5) returns 0 with a nil error.
func TestDivideChecked3_ZeroDividend(t *testing.T) {
	got, err := DivideChecked3(0, 5)
	if err != nil {
		t.Fatalf("DivideChecked3(0, 5) unexpected error: %v", err)
	}
	if got != 0 {
		t.Fatalf("DivideChecked3(0, 5) = %d, want 0", got)
	}
}

// Scenario: mixed signs DivideChecked3(-9, 2) returns integer quotient -4 with a nil error.
func TestDivideChecked3_MixedSigns(t *testing.T) {
	got, err := DivideChecked3(-9, 2)
	if err != nil {
		t.Fatalf("DivideChecked3(-9, 2) unexpected error: %v", err)
	}
	if got != -4 {
		t.Fatalf("DivideChecked3(-9, 2) = %d, want -4", got)
	}
}

// Scenario: both negative DivideChecked3(-8, -2) returns quotient 4 with a nil error.
func TestDivideChecked3_BothNegative(t *testing.T) {
	got, err := DivideChecked3(-8, -2)
	if err != nil {
		t.Fatalf("DivideChecked3(-8, -2) unexpected error: %v", err)
	}
	if got != 4 {
		t.Fatalf("DivideChecked3(-8, -2) = %d, want 4", got)
	}
}

// Scenario: silent Divide(7, 0) still returns 0 (unchanged; no error channel).
func TestDivide_ZeroDivisorStillSilent(t *testing.T) {
	if got := Divide(7, 0); got != 0 {
		t.Fatalf("Divide(7, 0) = %d, want 0", got)
	}
}
