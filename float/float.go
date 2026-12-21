package float

import "math"

const Epsilon float64 = 1e-10

func EqualPairs(f ...float64) bool {
	return AlmostEqualPairs(Epsilon, f...)
}

func Equal(a, b float64) bool {
	return AlmostEqual(Epsilon, a, b)
}

func AlmostEqualPairs(eps float64, f ...float64) bool {
	flen := len(f)
	if flen%2 != 0 {
		return false
	}
	for i := 0; i < len(f); i += 2 {
		if !AlmostEqual(eps, f[i], f[i+1]) {
			return false
		}
	}
	return true
}

// It's inspired by code from http://floating-point-gui.de/errors/comparison/
func AlmostEqual(eps, a, b float64) bool {
	if a == b {
		return true
	}

	if math.IsNaN(a) || math.IsNaN(b) {
		return false
	}

	// The a == b check above already handles the case where both are the same Inf.
	if math.IsInf(a, 0) || math.IsInf(b, 0) {
		return false
	}

	diff := math.Abs(a - b)

	if math.Abs(a) < 1.0 && math.Abs(b) < 1.0 {
		return diff < eps
	}

	// The relative comparison divides by max(|a|, |b|), so that the relative
	// error is small if a and b are both large numbers.
	denom := math.Max(math.Abs(a), math.Abs(b))
	return diff/denom < eps
}
