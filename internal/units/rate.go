package units

import (
	"math"
	"strconv"
)

// RateTenth prints a pass rate, a ratio from 0 to 1, as a percent to one
// decimal, ROUNDED DOWN, without the "%" sign (openspec fix-rounding-csv-tui
// R1): "100.0" only when the ratio is 1, so 1,999 of 2,000 reads "99.9". The
// web's ratioPctTenth prints the same for every ratio of counts; its epsilon
// is not needed here (R2).
func RateTenth(ratio float64) string {
	return strconv.FormatFloat(math.Floor(ratio*1000)/10, 'f', 1, 64)
}
