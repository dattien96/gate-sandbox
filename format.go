package calc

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

// Clamp constrains n to the inclusive [lo, hi] range. If lo > hi the bounds are
// used as given (no validation); callers must pass a sane range themselves.
func Clamp(n, lo, hi int) int {
	if n < lo {
		return lo
	}
	if n > hi {
		return hi
	}
	return n
}

