package tally

import (
	"testing"
)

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

func TestSplitEquallyEdgeCases(t *testing.T) {
	tests := []struct {
		name      string
		totalCents int
		people     int
		wantShare  int
		wantErr    bool
	}{
		{"divisible total", 1000, 4, 250, false},
		{"non-divisible total", 10, 3, 3, false},
		{"remainder truncated", 100, 3, 33, false},
		{"zero total", 0, 5, 0, false},
		{"negative total", -100, 4, -25, false},
		{"single person", 500, 1, 500, false},
		{"zero people", 100, 0, 0, true},
		{"negative people", 100, -1, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SplitEqually(tt.totalCents, tt.people)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got none")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tt.wantErr && got != tt.wantShare {
				t.Fatalf("got %d, want %d", got, tt.wantShare)
			}
		})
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

func TestNetBalancesEdgeCases(t *testing.T) {
	tests := []struct {
		name      string
		shares    []Share
		wantErr   bool
		wantCheck func(map[string]int) bool
	}{
		{
			name:    "single person",
			shares:  []Share{{Name: "Alice", PaidCents: 500}},
			wantErr: false,
			wantCheck: func(m map[string]int) bool {
				return m["Alice"] == 0
			},
		},
		{
			name:    "two people, equal payment",
			shares:  []Share{{Name: "A", PaidCents: 100}, {Name: "B", PaidCents: 100}},
			wantErr: false,
			wantCheck: func(m map[string]int) bool {
				return m["A"] == 0 && m["B"] == 0
			},
		},
		{
			name:    "three people, non-divisible total",
			shares:  []Share{{Name: "X", PaidCents: 10}, {Name: "Y", PaidCents: 0}, {Name: "Z", PaidCents: 0}},
			wantErr: false,
			wantCheck: func(m map[string]int) bool {
				// 10 cents / 3 people = 3 cents per person (1 cent remainder)
				// X paid 10, owes 3, balance +7
				// Y paid 0, owes 3, balance -3
				// Z paid 0, owes 3, balance -3
				return m["X"] == 7 && m["Y"] == -3 && m["Z"] == -3
			},
		},
		{
			name:    "zero total",
			shares:  []Share{{Name: "P", PaidCents: 0}, {Name: "Q", PaidCents: 0}},
			wantErr: false,
			wantCheck: func(m map[string]int) bool {
				return m["P"] == 0 && m["Q"] == 0
			},
		},
		{
			name:      "nil shares",
			shares:    nil,
			wantErr:   true,
			wantCheck: nil,
		},
		{
			name:      "empty shares",
			shares:    []Share{},
			wantErr:   true,
			wantCheck: nil,
		},
		{
			name:      "negative PaidCents",
			shares:    []Share{{Name: "A", PaidCents: -100}, {Name: "B", PaidCents: 200}},
			wantErr:   true,
			wantCheck: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NetBalances(tt.shares)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got none")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tt.wantErr && tt.wantCheck != nil {
				if !tt.wantCheck(got) {
					t.Fatalf("balance check failed: %v", got)
				}
			}
		})
	}
}
