package rating

import "math"

// Out of 5.0 ratings to out of 100.
func Of5to100(r float64) float64 {
	return math.Round(r*10) * 2
}
