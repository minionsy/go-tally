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
	fmt.Printf("Per-person share: %d cents\n", perPerson)

	balances, err := tally.NetBalances(shares)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nSettlement (in cents):")
	for _, name := range []string{"Asha", "Ben", "Cy"} {
		fmt.Printf("%s: %d\n", name, balances[name])
	}

	// Output:
	// Per-person share: 300 cents
	//
	// Settlement (in cents):
	// Asha: 600
	// Ben: -300
	// Cy: -300
}
