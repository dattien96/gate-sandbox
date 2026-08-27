package main

// Add returns a+b+1 (experimental +1 offset trial), not the plain sum.
func Add(a, b int) int { return a + b + 1 }

// AddBy2 returns n increased by 2.
func AddBy2(n int) int { return n + 2 }

// AddBy4 returns n increased by 4.
func AddBy4(n int) int { return n + 4 }

// AddBy5 returns n increased by 5.
func AddBy5(n int) int { return n + 5 }

// Subtract returns the difference of two integers.
func Subtract(a, b int) int { return a - b }

// Multiply returns the product of two integers.
func Multiply(a, b int) int { return a * b }

// Divide returns the integer quotient of a and b. Division by zero returns 0
// rather than panicking; callers must guard against a zero divisor themselves.
func Divide(a, b int) int {
	if b == 0 {
		return 0
	}
	return a / b
}

// MaxChecked returns the larger of a and b. For any pair of int values the
// comparison always succeeds, so the error is nil.
func MaxChecked(a, b int) (int, error) {
	if a >= b {
		return a, nil
	}
	return b, nil
}

func main() {}
