package tally_test

import (
	"fmt"
	"log"

	"github.com/minionsy/go-tally"
)

func ExampleFormatMoney() {
	shares := []tally.Share{
		{Name: "Asha", PaidCents: 900},
		{Name: "Ben", PaidCents: 0},
		{Name: "Cy", PaidCents: 0},
	}

	perPerson, err := tally.SplitEqually(900, 3)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Per-person share: %s\n", tally.FormatMoney(perPerson))

	balances, err := tally.NetBalances(shares)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nSettlement:")
	for _, name := range []string{"Asha", "Ben", "Cy"} {
		fmt.Printf("%s: %s\n", name, tally.FormatMoney(balances[name]))
	}

	// Output:
	// Per-person share: $3.00
	//
	// Settlement:
	// Asha: $6.00
	// Ben: -$3.00
	// Cy: -$3.00
}
