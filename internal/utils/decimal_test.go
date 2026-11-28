package utils

import (
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestDecimal128ConversionsAndFormatting(t *testing.T) {
	cases := []struct {
		name     string
		input    float64
		expected string
	}{
		{"zero", 0, "0.00"},
		{"integer", 25, "25.00"},
		{"leading_zero_fraction", 0.05, "0.05"},
		{"rounding_up", 12.345, "12.35"},
		{"negative", -19.5, "-19.50"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := ToDecimal128(tc.input)
			if got := DecimalToString(d); got != tc.expected {
				t.Fatalf("DecimalToString(ToDecimal128(%v)) = %q, want %q", tc.input, got, tc.expected)
			}
		})
	}

	// Verify positive exponent handling from ParseDecimal128
	dPosExp, err := primitive.ParseDecimal128("1.5E+2")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if got := FromDecimal128(dPosExp); got != 150 {
		t.Fatalf("FromDecimal128(1.5E+2) = %v, want 150", got)
	}
}

func TestDecimal128ArithmeticAndComparison(t *testing.T) {
	a := ToDecimal128(10.50)
	b := ToDecimal128(4.25)

	if got := DecimalToString(AddDecimal128(a, b)); got != "14.75" {
		t.Fatalf("AddDecimal128 = %q, want 14.75", got)
	}
	if got := DecimalToString(SubDecimal128(a, b)); got != "6.25" {
		t.Fatalf("SubDecimal128 = %q, want 6.25", got)
	}
	if got := DecimalToString(MulDecimal128(b, 3)); got != "12.75" {
		t.Fatalf("MulDecimal128 = %q, want 12.75", got)
	}

	if got := CompareDecimal128(a, b); got != 1 {
		t.Fatalf("CompareDecimal128(10.50, 4.25) = %d, want 1", got)
	}
	if got := CompareDecimal128(b, a); got != -1 {
		t.Fatalf("CompareDecimal128(4.25, 10.50) = %d, want -1", got)
	}
	if got := CompareDecimal128(a, a); got != 0 {
		t.Fatalf("CompareDecimal128(a, a) = %d, want 0", got)
	}

	if got := DecimalToString(MinDecimal128(a, b)); got != "4.25" {
		t.Fatalf("MinDecimal128 = %q, want 4.25", got)
	}
}
