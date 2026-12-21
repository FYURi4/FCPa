package main

import "testing"

func TestParseMoney(t *testing.T) {
	tests := []struct {
		input string
		want int64
	}{
		{"1700", 170000},
		{"1700,5", 170050},
		{"1700.50", 170050},
		{"0,01", 1},
	}
	for _, tt := range tests {
		got, err := parseMoney(tt.input)
		if err != nil {
			t.Fatalf("parseMoney(%q): %v", tt.input, err)
		}
		if got != tt.want {
			t.Errorf("parseMoney(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestParseMoneyRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "-10", "1.234", "abc", "10,999"} {
		if _, err := parseMoney(input); err == nil {
			t.Errorf("parseMoney(%q) should fail", input)
		}
	}
}
