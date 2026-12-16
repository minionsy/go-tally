// Package tally splits shared expenses in integer cents.
package tally

import "errors"

// Share records how much one person paid, in cents.
type Share struct {
	Name      string
	PaidCents int
}

// SplitEqually returns the per-person share of a total, in cents.
func SplitEqually(totalCents, people int) (int, error) {
	if people <= 0 {
		return 0, errors.New("people must be positive")
	}
	return totalCents / people, nil
}

// NetBalances returns each person's net balance in cents:
// positive means the group owes them.
func NetBalances(shares []Share) (map[string]int, error) {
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
