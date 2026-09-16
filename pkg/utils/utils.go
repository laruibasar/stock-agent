// Package utils contains generic helper functions.
package utils

import "math"

const Tolerance = 1e-12

// IsEqualFloat64 is needed to allow an easy and useful comparison
// to float64 numbers. It has a default small tolerance.
func IsEqualFloat64(a, b float64) bool {
	if a == b {
		return true
	}

	return IsEqualFloat64WithTolerance(a, b, Tolerance)
}

// IsEqualFloat64WithTolerance is needed because we want to compare float numbers,
// and as with almost all languages, it is a pain.
func IsEqualFloat64WithTolerance(a, b, tolerance float64) bool {
	if a == b {
		return true
	}

	diff := math.Abs(a - b)

	if b == 0 {
		return diff < tolerance
	}

	return (diff / math.Abs(b)) < tolerance
}
