package otto

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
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

func numberToStringRadix(value Value, radix int) string {
	float := value.float64()
	switch {
	case math.IsNaN(float):
		return "NaN"
	case math.IsInf(float, 1):
		return "Infinity"
	case math.IsInf(float, -1):
		return "-Infinity"
	case float == 0:
		return "0"
	}
	if math.Trunc(float) == float && math.Abs(float) < 1<<53 {
		return strconv.FormatInt(int64(float), radix)
	}
	if float < 0 {
		return "-" + positiveFloatToRadix(-float, radix)
	}
	return positiveFloatToRadix(float, radix)
}

// positiveFloatToRadix returns value, which must be positive and finite, in the
// given radix. The fraction has only as many digits as needed to tell value
// apart from the floats next to it, like ECMA-262 9.8.1 does for radix 10.
func positiveFloatToRadix(value float64, radix int) string {
	const (
		mantissaBits = 52
		implicitBit  = 1 << mantissaBits
		alphabet     = "0123456789abcdefghijklmnopqrstuvwxyz"
	)

	// Split value into mantissa / 2^shift.
	bits := math.Float64bits(value)
	mantissa := int64(bits & (implicitBit - 1))
	shift := 1075 - int(bits>>mantissaBits)
	if shift == 1075 {
		shift-- // subnormal, has no implicit bit
	} else {
		mantissa |= implicitBit
	}
	if shift <= 0 {
		integer := big.NewInt(mantissa)
		return integer.Lsh(integer, uint(-shift)).Text(radix)
	}

	// Scale everything by two more bits, to have integers for the distances
	// from value to the points halfway to the floats below and above it. The
	// float below a power of two is only half as far away.
	one := new(big.Int).Lsh(big.NewInt(1), uint(shift)+2)
	rest := new(big.Int).Lsh(big.NewInt(mantissa), 2)
	below, above := big.NewInt(2), big.NewInt(2)
	if mantissa == implicitBit {
		below.SetInt64(1)
	}

	digit := new(big.Int)
	digit.QuoRem(rest, one, rest)
	result := []byte(digit.Text(radix))
	if rest.Sign() == 0 {
		return string(result)
	}
	result = append(result, '.')

	base := big.NewInt(int64(radix))
	tmp := new(big.Int)
	for {
		rest.Mul(rest, base)
		below.Mul(below, base)
		above.Mul(above, base)
		digit.QuoRem(rest, one, rest)
		next := digit.Int64()

		// Stop when the digits are close enough to value, either as they are
		// or with the last one rounded up.
		down := rest.Cmp(below) < 0
		up := tmp.Add(rest, above).Cmp(one) > 0
		if down && up {
			half := tmp.Lsh(rest, 1).Cmp(one)
			up = half > 0 || (half == 0 && next%2 == 1)
		}
		if up {
			next++
		}
		result = append(result, alphabet[next])
		if down || up {
			return string(result)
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
