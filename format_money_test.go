package tally

import (
	"testing"
)

func TestFormatMoney(t *testing.T) {
	tests := []struct {
		name  string
		cents int
		want  string
	}{
		// Positive values
		{"zero", 0, "$0.00"},
		{"one cent", 1, "$0.01"},
		{"ten cents", 10, "$0.10"},
		{"one hundred cents (one dollar)", 100, "$1.00"},
		{"123 cents", 123, "$1.23"},
		{"one thousand cents (ten dollars)", 1000, "$10.00"},
		{"multiple dollars with cents", 5678, "$56.78"},
		{"large amount", 999999, "$9999.99"},

		// Negative values
		{"negative one cent", -1, "-$0.01"},
		{"negative ten cents", -10, "-$0.10"},
		{"negative one hundred cents", -100, "-$1.00"},
		{"negative 123 cents", -123, "-$1.23"},
		{"negative one thousand cents", -1000, "-$10.00"},
		{"negative multiple dollars with cents", -5678, "-$56.78"},
		{"negative large amount", -999999, "-$9999.99"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatMoney(tt.cents)
			if got != tt.want {
				t.Fatalf("FormatMoney(%d) = %q, want %q", tt.cents, got, tt.want)
			}
		})
	}
}
