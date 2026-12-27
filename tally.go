// Package tally splits shared expenses in integer cents.
package tally

import (
	"errors"
	"fmt"
)

// Share records how much one person paid, in cents.
type Share struct {
	Name      string
	PaidCents int
}

// SplitEqually returns the per-person share of a total, in cents.
//
// It divides totalCents equally among the specified number of people,
// returning the integer share in cents. The remainder (if any) is truncated;
// for example, 10 cents split 3 ways returns 3 cents per person (1 cent remainder lost).
//
// SplitEqually returns an error if people is zero or negative.
// If totalCents is zero, it returns 0 (zero share per person).
// Negative totalCents is supported: SplitEqually(-100, 2) returns -50.
func SplitEqually(totalCents, people int) (int, error) {
	if people <= 0 {
		return 0, errors.New("people must be positive")
	}
	return totalCents / people, nil
}

// NetBalances returns each person's net balance in cents:
// positive means the group owes them, negative means they owe the group.
//
// It divides the total amount paid equally and computes each person's net balance
// (amount paid minus their fair share). Remainder truncation follows SplitEqually.
//
// NetBalances returns an error if any person in the group has a negative PaidCents;
// it also returns an error if called with a nil or empty slice (no people to split among).
// If the slice has one entry, that person's balance is 0 (they paid their own share).
func NetBalances(shares []Share) (map[string]int, error) {
	if shares == nil || len(shares) == 0 {
		return nil, errors.New("shares slice must not be empty")
	}
	for _, s := range shares {
		if s.PaidCents < 0 {
			return nil, errors.New("PaidCents must not be negative")
		}
	}
	total := 0
	for _, s := range shares {
		total += s.PaidCents
	}
	each, err := SplitEqually(total, len(shares))
	if err != nil {
		return nil, err
	}
	out := make(map[string]int, len(shares))
	for _, s := range shares {
		out[s.Name] = s.PaidCents - each
	}
	return out, nil
}

// FormatMoney formats cents as a currency string.
// Positive amounts are formatted as "$X.XX", negative amounts as "-$X.XX".
func FormatMoney(cents int) string {
	if cents < 0 {
		return fmt.Sprintf("-%s", formatMoneyPositive(-cents))
	}
	return formatMoneyPositive(cents)
}

// formatMoneyPositive formats non-negative cents as a currency string.
func formatMoneyPositive(cents int) string {
	dollars := cents / 100
	centsRemainder := cents % 100
	return fmt.Sprintf("$%d.%02d", dollars, centsRemainder)
}
