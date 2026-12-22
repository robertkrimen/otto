package otto

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

var matchLeading0Exponent = regexp.MustCompile(`([eE][\+\-])0+([1-9])`) // 1e-07 => 1e-7

// FIXME
// https://code.google.com/p/v8/source/browse/branches/bleeding_edge/src/conversions.cc?spec=svn18082&r=18082
func floatToString(value float64, bitsize int) string {
	// TODO Fit to ECMA-262 9.8.1 specification
	if math.IsNaN(value) {
		return "NaN"
	} else if math.IsInf(value, 0) {
		if math.Signbit(value) {
			return "-Infinity"
		}
		return "Infinity"
	}
	exponent := math.Log10(math.Abs(value))
	if exponent >= 21 || exponent < -6 {
		return matchLeading0Exponent.ReplaceAllString(strconv.FormatFloat(value, 'g', -1, bitsize), "$1$2")
	}
	return strconv.FormatFloat(value, 'f', -1, bitsize)
}

// numberToStringRadix implements Number.prototype.toString for a radix other
// than 10.
func numberToStringRadix(value Value, radix int) string {
	float := value.float64()
	switch {
	case math.IsNaN(float):
		return "NaN"
	case math.IsInf(float, 1):
		return "Infinity"
	case math.IsInf(float, -1):
		return "-Infinity"
	case float == math.Trunc(float) && math.Abs(float) < 1<<63:
		return strconv.FormatInt(int64(float), radix)
	}
	sign := ""
	if float < 0 {
		sign = "-"
		float = -float
	}
	digits, point := shortestDigits(float, radix)
	switch {
	case point == 0:
		return sign + "0." + digits
	case point < len(digits):
		return sign + digits[:point] + "." + digits[point:]
	default:
		return sign + digits + strings.Repeat("0", point-len(digits))
	}
}

// shortestDigits returns the fewest digits d1 d2 d3... such that the number
// 0.d1d2d3... * radix^point still rounds to value. value must be finite and > 0.
// A value below 1 keeps its leading zeros as digits, with point 0.
//
// This is the free-format algorithm of Steele and White: generate the exact
// digits one by one and stop as soon as the rest no longer matters.
func shortestDigits(value float64, radix int) (string, int) {
	// value is num/den. low/den and high/den are half the distance to the
	// float64 below and above: anything closer than that rounds to value.
	bits := math.Float64bits(value)
	mantissa, exponent := int64(bits&(1<<52-1)), int(bits>>52)
	low, high := big.NewInt(2), big.NewInt(2)
	if mantissa == 0 && exponent > 1 {
		low.SetInt64(1) // Below a power of two the floats are twice as dense.
	}
	if exponent == 0 {
		exponent = 1 // Subnormal numbers have no implicit leading bit.
	} else {
		mantissa += 1 << 52
	}
	num, den := big.NewInt(4*mantissa), big.NewInt(1)
	if shift := exponent - 1077; shift > 0 {
		num.Lsh(num, uint(shift))
		low.Lsh(low, uint(shift))
		high.Lsh(high, uint(shift))
	} else {
		den.Lsh(den, uint(-shift))
	}
	// A number exactly half way rounds to the even mantissa.
	within := func(distance, limit *big.Int) bool {
		cmp := distance.Cmp(limit)
		return cmp < 0 || cmp == 0 && mantissa%2 == 0
	}

	// Scale by radix^point, so that the first digit is the one after the point.
	base, rest := big.NewInt(int64(radix)), new(big.Int)
	point := 0
	for ; within(rest.Sub(den, num), high); point++ {
		den.Mul(den, base)
	}

	var digits []byte
	digit := new(big.Int)
	for {
		digit.QuoRem(num.Mul(num, base), den, num)
		low.Mul(low, base)
		high.Mul(high, base)
		rest.Sub(den, num)
		down, up := within(num, low), within(rest, high)
		cmp := rest.Cmp(num)
		if up && (!down || cmp < 0 || cmp == 0 && digit.Bit(0) == 1) {
			// The next digit up is closer, or as close and even, like in node.
			// It is always below radix: otherwise the previous step would
			// already have rounded up.
			digit.Add(digit, big.NewInt(1))
		}
		digits = append(digits, digit.Text(radix)...)
		if down || up {
			return string(digits), point
		}
	}
}

func (v Value) string() string {
	if v.kind == valueString {
		switch value := v.value.(type) {
		case string:
			return value
		case []uint16:
			return string(utf16.Decode(value))
		}
	}
	if v.IsUndefined() {
		return "undefined"
	}
	if v.IsNull() {
		return "null"
	}
	switch value := v.value.(type) {
	case bool:
		return strconv.FormatBool(value)
	case int:
		return strconv.FormatInt(int64(value), 10)
	case int8:
		return strconv.FormatInt(int64(value), 10)
	case int16:
		return strconv.FormatInt(int64(value), 10)
	case int32:
		return strconv.FormatInt(int64(value), 10)
	case int64:
		return strconv.FormatInt(value, 10)
	case uint:
		return strconv.FormatUint(uint64(value), 10)
	case uint8:
		return strconv.FormatUint(uint64(value), 10)
	case uint16:
		return strconv.FormatUint(uint64(value), 10)
	case uint32:
		return strconv.FormatUint(uint64(value), 10)
	case uint64:
		return strconv.FormatUint(value, 10)
	case float32:
		if value == 0 {
			return "0" // Take care not to return -0
		}
		return floatToString(float64(value), 32)
	case float64:
		if value == 0 {
			return "0" // Take care not to return -0
		}
		return floatToString(value, 64)
	case []uint16:
		return string(utf16.Decode(value))
	case string:
		return value
	case *object:
		return value.DefaultValue(defaultValueHintString).string()
	}
	panic(fmt.Errorf("%v.string( %T)", v.value, v.value))
}
