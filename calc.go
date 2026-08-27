package main

import "errors"

// ErrDivideByZero is returned by DivideChecked3 when the divisor is zero.
var ErrDivideByZero = errors.New("divide by zero")

// Add returns the plain sum of a and b.
func Add(a, b int) int { return a + b }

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

// DivideChecked3 returns the integer quotient of a and b. A zero divisor
// returns (0, ErrDivideByZero). Unlike Divide, callers receive an explicit
// error instead of a silent zero.
func DivideChecked3(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivideByZero
	}
	return a / b, nil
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
