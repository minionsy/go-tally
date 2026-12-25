# go-tally

A tiny Go library for splitting shared expenses, in integer cents.

## Setup

Requires Go 1.22+.

## Test

    go test ./...

## API

- `SplitEqually(totalCents, people)` — per-person share in cents.
- `NetBalances(shares)` — who owes whom, in cents.

## Worked Example

Imagine three friends — Asha, Ben, and Cy — split a $9.00 meal. Asha paid the full bill; now we need to figure out who owes whom.

```go
package main

import (
	"fmt"
	"log"

	"github.com/minionsy/go-tally"
)

func main() {
	// Record how much each person paid.
	shares := []tally.Share{
		{Name: "Asha", PaidCents: 900},
		{Name: "Ben", PaidCents: 0},
		{Name: "Cy", PaidCents: 0},
	}

	// Split the total equally: 900 cents ÷ 3 people = 300 cents per person.
	perPerson, err := tally.SplitEqually(900, 3)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Per-person share: %s\n", tally.FormatMoney(int64(perPerson)))

	// Calculate who owes whom.
	balances, err := tally.NetBalances(shares)
	if err != nil {
		log.Fatal(err)
	}

	// Display the settlement.
	fmt.Println("\nSettlement:")
	for name, cents := range balances {
		fmt.Printf("%s: %s\n", name, tally.FormatMoney(int64(cents)))
	}
}
```

**Output:**
```
Per-person share: $3.00

Settlement:
Asha: $6.00
Ben: -$3.00
Cy: -$3.00
```

> **Note:** This example output assumes the `FormatMoney` format spec ($1.23 / -$1.23 / $0.00), which is a crew proposal pending operator confirmation. Once `FormatMoney` is implemented, the output format will be verified and this example will be updated if needed.

Asha paid $9.00 but only owes $3.00 (her share), so the group owes her $6.00.  
Ben and Cy each owe $3.00 to settle the group's debt to Asha.
