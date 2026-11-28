package utils

import (
	"fmt"
	"math"
	"strconv"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ToDecimal128 converts a float64 to primitive.Decimal128 (rounded to 2 decimals)
func ToDecimal128(v float64) primitive.Decimal128 {
	rounded := math.Round(v*100) / 100
	s := strconv.FormatFloat(rounded, 'f', 2, 64)
	d, err := primitive.ParseDecimal128(s)
	if err != nil {
		d, _ = primitive.ParseDecimal128("0.00")
	}
	return d
}

// ToDecimal128Full converts a float64 to Decimal128 without rounding to 2 places
func ToDecimal128Full(v float64) primitive.Decimal128 {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	d, err := primitive.ParseDecimal128(s)
	if err != nil {
		d, _ = primitive.ParseDecimal128("0")
	}
	return d
}

// FromDecimal128 converts a primitive.Decimal128 to float64
func FromDecimal128(d primitive.Decimal128) float64 {
	str := DecimalToString(d)
	v, err := strconv.ParseFloat(str, 64)
	if err != nil {
		return 0
	}
	return v
}

// DecimalToString returns the string representation of a Decimal128
func DecimalToString(d primitive.Decimal128) string {
	bi, exp, err := d.BigInt()
	if err != nil || bi == nil {
		return "0.00"
	}
	s := bi.String()

	// Handle negative numbers
	negative := false
	if len(s) > 0 && s[0] == '-' {
		negative = true
		s = s[1:]
	}

	// exp is the exponent: value = bi * 10^exp
	// If exp >= 0, just append zeros
	if exp >= 0 {
		for i := 0; i < int(exp); i++ {
			s += "0"
		}
		if negative {
			return "-" + s
		}
		return s
	}

	// exp < 0: need decimal point
	decPlaces := int(-exp)
	for len(s) <= decPlaces {
		s = "0" + s
	}
	intPart := s[:len(s)-decPlaces]
	fracPart := s[len(s)-decPlaces:]

	result := intPart + "." + fracPart
	if negative {
		result = "-" + result
	}
	return result
}

// DecimalZero returns a Decimal128 representing 0.00
func DecimalZero() primitive.Decimal128 {
	d, _ := primitive.ParseDecimal128("0.00")
	return d
}

// AddDecimal128 adds two Decimal128 values
func AddDecimal128(a, b primitive.Decimal128) primitive.Decimal128 {
	return ToDecimal128(FromDecimal128(a) + FromDecimal128(b))
}

// SubDecimal128 subtracts b from a
func SubDecimal128(a, b primitive.Decimal128) primitive.Decimal128 {
	return ToDecimal128(FromDecimal128(a) - FromDecimal128(b))
}

// MulDecimal128 multiplies a Decimal128 by a float64
func MulDecimal128(d primitive.Decimal128, multiplier float64) primitive.Decimal128 {
	return ToDecimal128(FromDecimal128(d) * multiplier)
}

// FormatMoney formats a Decimal128 as a currency string
func FormatMoney(d primitive.Decimal128, currency string) string {
	return fmt.Sprintf("%s %s", DecimalToString(d), currency)
}

// IsDecimalPositive checks if a Decimal128 is > 0
func IsDecimalPositive(d primitive.Decimal128) bool {
	return FromDecimal128(d) > 0
}

// CompareDecimal128 returns -1, 0, or 1
func CompareDecimal128(a, b primitive.Decimal128) int {
	va := FromDecimal128(a)
	vb := FromDecimal128(b)
	if va < vb {
		return -1
	}
	if va > vb {
		return 1
	}
	return 0
}

// MinDecimal128 returns the smaller of two Decimal128 values
func MinDecimal128(a, b primitive.Decimal128) primitive.Decimal128 {
	if FromDecimal128(a) <= FromDecimal128(b) {
		return a
	}
	return b
}
