package main

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 || Add(1, 1) != 2 {
		t.Fatalf("Add(2,3) = %d, want 5", Add(2, 3))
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

func TestSubtract(t *testing.T) {
	if Subtract(5, 3) != 2 {
		t.Fatalf("Subtract(5,3) = %d, want 2", Subtract(5, 3))
	}
}
