// Package tally splits shared expenses in integer cents.
//
// It provides three functions for calculating fair shares and settlements:
//
// SplitEqually divides a total amount equally among a group of people,
// returning the per-person share in cents. Remainders are truncated.
//
// NetBalances calculates each person's net balance—positive if the group owes them,
// negative if they owe the group—based on how much each person paid and their fair share.
//
// FormatMoney formats an integer number of cents as a USD currency string
// (e.g., 123 cents becomes "$1.23", -123 becomes "-$1.23").
//
// All amounts are represented in integer cents to avoid floating-point precision issues.
// For example, a $9.00 expense is represented as 900 cents.
package tally
