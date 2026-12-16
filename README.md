# go-tally

A tiny Go library for splitting shared expenses, in integer cents.

## Setup

Requires Go 1.22+.

## Test

    go test ./...

## API

- `SplitEqually(totalCents, people)` — per-person share in cents.
- `NetBalances(shares)` — who owes whom, in cents.
