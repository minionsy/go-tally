// Package tally splits shared expenses in integer cents.
package tally

import "fmt"

// FormatMoney formats an integer number of cents as a string in USD currency format.
//
// Positive cents are formatted as $X.YZ (e.g., 123 cents → "$1.23").
// Negative cents are formatted as -$X.YZ (e.g., -123 cents → "-$1.23").
// Zero is formatted as $0.00.
//
// The function accepts any int value. For values representing cents,
// the result is always a valid USD amount with exactly two decimal places.
// Behavior for extremely large values (near int64 limits) is implementation-defined;
// typical usage expects values in the range representable by standard financial amounts.
//
// Examples:
//
//	FormatMoney(0)     // "$0.00"
//	FormatMoney(123)   // "$1.23"
//	FormatMoney(1)     // "$0.01"
//	FormatMoney(-123)  // "-$1.23"
//	FormatMoney(-1)    // "-$0.01"
func FormatMoney(cents int) string {
	if cents < 0 {
		return fmt.Sprintf("-$%.2f", float64(-cents)/100.0)
	}
	return fmt.Sprintf("$%.2f", float64(cents)/100.0)
}
