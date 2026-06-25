package main

// Sign returns "+", "-", or "" describing the sign of n.
func Sign(n int) string {
	if n > 0 {
		return "+"
	}
	if n < 0 {
		return "-"
	}
	return ""
}
