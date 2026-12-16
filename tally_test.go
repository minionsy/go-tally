package tally

import "testing"

func TestSplitEqually(t *testing.T) {
	got, err := SplitEqually(1000, 4)
	if err != nil {
		t.Fatal(err)
	}
	if got != 250 {
		t.Fatalf("got %d, want 250", got)
	}
}

func TestSplitEquallyRejectsZeroPeople(t *testing.T) {
	if _, err := SplitEqually(100, 0); err == nil {
		t.Fatal("expected an error for zero people")
	}
}

func TestNetBalancesCreditsThePayer(t *testing.T) {
	got, err := NetBalances([]Share{
		{Name: "Asha", PaidCents: 900},
		{Name: "Ben", PaidCents: 0},
		{Name: "Cy", PaidCents: 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got["Asha"] != 600 || got["Ben"] != -300 {
		t.Fatalf("unexpected balances: %v", got)
	}
}
