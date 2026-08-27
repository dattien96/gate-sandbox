package main

import (
	"math"
	"testing"
)

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 || Add(1, 1) != 2 {
		t.Fatalf("Add(2,3) = %d, want 5; Add(1,1) = %d, want 2", Add(2, 3), Add(1, 1))
	}
}

func TestAddBy2(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{name: "positive", n: 3, want: 5},
		{name: "zero", n: 0, want: 2},
		{name: "negative", n: -1, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AddBy2(tt.n); got != tt.want {
				t.Fatalf("AddBy2(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}

func TestAddBy4(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{name: "positive", n: 3, want: 7},
		{name: "zero", n: 0, want: 4},
		{name: "negative", n: -1, want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AddBy4(tt.n); got != tt.want {
				t.Fatalf("AddBy4(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}

func TestAddBy5(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{name: "positive", n: 3, want: 8},
		{name: "zero", n: 0, want: 5},
		{name: "negative", n: -1, want: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AddBy5(tt.n); got != tt.want {
				t.Fatalf("AddBy5(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}

func TestSubtract(t *testing.T) {
	if Subtract(5, 3) != 2 {
		t.Fatalf("Subtract(5,3) = %d, want 2", Subtract(5, 3))
	}
}

// Scenario: equal inputs MaxChecked(7, 7) return 7 with a nil error.
func TestMaxChecked_equal(t *testing.T) {
	got, err := MaxChecked(7, 7)
	if err != nil {
		t.Fatalf("MaxChecked(7, 7) unexpected error: %v", err)
	}
	if got != 7 {
		t.Fatalf("MaxChecked(7, 7) = %d, want 7", got)
	}
}

// Scenario: ordered inputs where a > b — MaxChecked(9, 4) return 9 with a nil error.
func TestMaxChecked_aGreaterThanB(t *testing.T) {
	got, err := MaxChecked(9, 4)
	if err != nil {
		t.Fatalf("MaxChecked(9, 4) unexpected error: %v", err)
	}
	if got != 9 {
		t.Fatalf("MaxChecked(9, 4) = %d, want 9", got)
	}
}

// Scenario: ordered inputs where a < b — MaxChecked(2, 8) return 8 with a nil error.
func TestMaxChecked_aLessThanB(t *testing.T) {
	got, err := MaxChecked(2, 8)
	if err != nil {
		t.Fatalf("MaxChecked(2, 8) unexpected error: %v", err)
	}
	if got != 8 {
		t.Fatalf("MaxChecked(2, 8) = %d, want 8", got)
	}
}

// Scenario: edge integers including zero and negatives — MaxChecked(0, -3) return 0 with a nil error.
func TestMaxChecked_zeroAndNegative(t *testing.T) {
	got, err := MaxChecked(0, -3)
	if err != nil {
		t.Fatalf("MaxChecked(0, -3) unexpected error: %v", err)
	}
	if got != 0 {
		t.Fatalf("MaxChecked(0, -3) = %d, want 0", got)
	}
}

// Scenario: edge integers at int bounds — MaxChecked(math.MinInt, math.MaxInt) return math.MaxInt with a nil error.
func TestMaxChecked_intBounds(t *testing.T) {
	got, err := MaxChecked(math.MinInt, math.MaxInt)
	if err != nil {
		t.Fatalf("MaxChecked(math.MinInt, math.MaxInt) unexpected error: %v", err)
	}
	if got != math.MaxInt {
		t.Fatalf("MaxChecked(math.MinInt, math.MaxInt) = %d, want %d", got, math.MaxInt)
	}
}
