package tally

import (
	"testing"
)

func TestExampleReadmeWorkedExample(t *testing.T) {
	// Record how much each person paid.
	shares := []Share{
		{Name: "Asha", PaidCents: 900},
		{Name: "Ben", PaidCents: 0},
		{Name: "Cy", PaidCents: 0},
	}

	// Split the total equally: 900 cents ÷ 3 people = 300 cents per person.
	perPerson, err := SplitEqually(900, 3)
	if err != nil {
		t.Fatalf("SplitEqually failed: %v", err)
	}
	if perPerson != 300 {
		t.Fatalf("SplitEqually(900, 3) = %d, want 300", perPerson)
	}

	// Calculate who owes whom.
	balances, err := NetBalances(shares)
	if err != nil {
		t.Fatalf("NetBalances failed: %v", err)
	}

	// Verify settlement amounts.
	if balances["Asha"] != 600 {
		t.Fatalf("Asha's balance = %d, want 600", balances["Asha"])
	}
	if balances["Ben"] != -300 {
		t.Fatalf("Ben's balance = %d, want -300", balances["Ben"])
	}
	if balances["Cy"] != -300 {
		t.Fatalf("Cy's balance = %d, want -300", balances["Cy"])
	}

	// Format for display using FormatMoney.
	formatted := map[string]string{
		"per-person": FormatMoney(perPerson),
		"Asha":       FormatMoney(balances["Asha"]),
		"Ben":        FormatMoney(balances["Ben"]),
		"Cy":         FormatMoney(balances["Cy"]),
	}

	// Verify formatted output matches documented format.
	if formatted["per-person"] != "$3.00" {
		t.Fatalf("per-person formatted = %q, want \"$3.00\"", formatted["per-person"])
	}
	if formatted["Asha"] != "$6.00" {
		t.Fatalf("Asha formatted = %q, want \"$6.00\"", formatted["Asha"])
	}
	if formatted["Ben"] != "-$3.00" {
		t.Fatalf("Ben formatted = %q, want \"-$3.00\"", formatted["Ben"])
	}
	if formatted["Cy"] != "-$3.00" {
		t.Fatalf("Cy formatted = %q, want \"-$3.00\"", formatted["Cy"])
	}
}
