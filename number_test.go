package otto

import (
	"testing"
)

func TestNumber(t *testing.T) {
	tt(t, func() {
		test, _ := test()

		test(`
            var abc = Object.getOwnPropertyDescriptor(Number, "prototype");
            [   [ typeof Number.prototype ],
                [ abc.writable, abc.enumerable, abc.configurable ] ];
        `, "object,false,false,false")
	})
}

func TestNumber_toString(t *testing.T) {
	tt(t, func() {
		test, _ := test()

		test(`
            new Number(451).toString();
        `, "451")

		test(`
            new Number(451).toString(10);
        `, "451")

		test(`
            new Number(451).toString(8);
        `, "703")

		test(`raise:
            new Number(451).toString(1);
        `, "RangeError: toString() radix must be between 2 and 36")

		test(`raise:
            new Number(451).toString(Infinity);
        `, "RangeError: toString() radix must be between 2 and 36")

		test(`
            new Number(NaN).toString()
        `, "NaN")

		test(`
            new Number(Infinity).toString()
        `, "Infinity")

		test(`
            new Number(Infinity).toString(16)
        `, "Infinity")

		test(`
            [
                Number.prototype.toString(undefined),
                new Number().toString(undefined),
                new Number(0).toString(undefined),
                new Number(-1).toString(undefined),
                new Number(1).toString(undefined),
                new Number(Number.NaN).toString(undefined),
                new Number(Number.POSITIVE_INFINITY).toString(undefined),
                new Number(Number.NEGATIVE_INFINITY).toString(undefined)
            ]
        `, "0,0,0,-1,1,NaN,Infinity,-Infinity")
	})
}

func TestNumber_toStringRadix(t *testing.T) {
	tt(t, func() {
		test, _ := test()

		// Fractions.
		test(`[(0.5).toString(2), (0.1).toString(3), (0.1).toString(8), (255.5).toString(16), (0.5).toString(36)].join()`,
			"0.1,0.0022002200220022002200220022002201,0.0631463146314631464,ff.8,0.i")
		test(`(0.1).toString(2)`, "0.0001100110011001100110011001100110011001100110011001101")
		test(`(0.1).toString(16)`, "0.1999999999999a")
		test(`(-255.5).toString(16)`, "-ff.8")
		test(`[(-0.5).toString(2), (-1.25).toString(8)].join()`, "-0.1,-1.2")
		test(`new Number(3.75).toString(2)`, "11.11")
		test(`(1e-7).toString(16)`, "0.000001ad7f29abcaf48")
		test(`(0.5).toString(29)`, "0.eeeeeeeeeef")
		// The last digit is exactly half way: the even one wins, like in node.
		test(`[(2.5).toString(5), (2.5).toString(7)].join()`, "2.2222222222222222222222,2.3333333333333333334")

		// Issue 527.
		test(`(1808927037068898626 / 1e15 * Math.PI).toString(36)`, "4du.wtt5xm9k")
		test(`Math.random = function () { return 0.123456789; }; Math.random().toString(36).slice(2)`, "4fzzzxjylrz")

		// Integers below 2^63 in magnitude are written out in full.
		test(`[(0).toString(2), (-0).toString(2), (255).toString(16), (-255).toString(36), (35).toString(36)].join()`, "0,0,ff,-73,z")
		test(`[Math.pow(2, 53) - 1, 1 - Math.pow(2, 53)].map(function (n) { return n.toString(36); }).join()`, "2gosa7pa2gv,-2gosa7pa2gv")
		test(`[1152921504606847232, 4611686018427389000].map(function (n) { return n.toString(36); }).join()`, "8rc4kbdvss8w,z1ci99jj74zk")

		// Larger ones end in zeros once the digits identify the number.
		test(`[Math.pow(2, 53), Math.pow(2, 63), -Math.pow(2, 64)].map(function (n) { return n.toString(16); }).join()`,
			"20000000000000,8000000000000000,-10000000000000000")
		test(`[1e21, -1e21].map(function (n) { return [n.toString(16), n.toString(36)]; }).join()`,
			"3635c9adc5dea00000,5v1j4f4ds7a000,-3635c9adc5dea00000,-5v1j4f4ds7a000")

		test(`[Math.pow(2, 63), -Math.pow(2, 63)].map(function (n) { return n.toString(36); }).join()`, "1y2p0ij32e800,-1y2p0ij32e800")
		// Rounding up can carry into a new leading digit.
		test(`(3.87420489e26).toString(30)`, "1000000000000000000")

		// The smallest, the smallest normal and the largest number.
		test(`(5e-324).toString(2) === "0." + new Array(1074).join("0") + "1"`, true)
		test(`(2.2250738585072014e-308).toString(34).slice(-11)`, "1gs2rv5dibl")
		test(`Number.MAX_VALUE.toString(16) === "fffffffffffff8" + new Array(243).join("0")`, true)
		test(`Number.MAX_VALUE.toString(2) === new Array(54).join("1") + new Array(972).join("0")`, true)

		// Below a power of two the neighbour is closer than above it.
		test(`Math.pow(2, -59).toString(33)`, "0.000000000002tfrgc0h2rwf")
		// 41a79267851512 * 12^4 is exactly half way to the next number and rounds to 2^63.
		test(`Math.pow(2, 63).toString(12)`, "41a792678515120000")
		// An odd mantissa must not use that rule: the next shorter number is half way.
		test(`(29399498367474600000).toString(36)`, "67d38e2c0vy00")

		test(`[NaN, Infinity, -Infinity].map(function (n) { return n.toString(2); }).join()`, "NaN,Infinity,-Infinity")
		test(`[(0.1).toString(), (0.1).toString(undefined), (0.1).toString(10), (1e21).toString(10)].join()`, "0.1,0.1,0.1,1e+21")
		test(`[0, 1, 37, -2, NaN, null].map(function (radix) {
            try {
                return (0.5).toString(radix);
            } catch (e) {
                return e.name;
            }
        }).join()`, "RangeError,RangeError,RangeError,RangeError,RangeError,RangeError")
	})
}

func TestNumber_toFixed(t *testing.T) {
	tt(t, func() {
		test, _ := test()

		test(`new Number(451).toFixed(2)`, "451.00")
		test(`12345.6789.toFixed()`, "12346")
		test(`12345.6789.toFixed(1)`, "12345.7")
		test(`12345.6789.toFixed(6)`, "12345.678900")
		test(`(1.23e-20).toFixed(2)`, "0.00")
		test(`2.34.toFixed(1)`, "2.3") // FIXME Wtf? "2.3"
		test(`-2.34.toFixed(1)`, -2.3) // FIXME Wtf? -2.3
		test(`(-2.34).toFixed(1)`, "-2.3")

		test(`raise:
            new Number("a").toFixed(Number.POSITIVE_INFINITY);
        `, "RangeError: toFixed() digits must be between 0 and 100")

		test(`
            [
                new Number(1e21).toFixed(),
                new Number(1e21).toFixed(0),
                new Number(1e21).toFixed(1),
                new Number(1e21).toFixed(1.1),
                new Number(1e21).toFixed(0.9),
                new Number(1e21).toFixed("1"),
                new Number(1e21).toFixed("1.1"),
                new Number(1e21).toFixed("0.9"),
                new Number(1e21).toFixed(Number.NaN),
                new Number(1e21).toFixed("some string")
            ];
    `, "1e+21,1e+21,1e+21,1e+21,1e+21,1e+21,1e+21,1e+21,1e+21,1e+21")

		test(`raise:
            new Number(1e21).toFixed(Number.POSITIVE_INFINITY);
        `, "RangeError: toFixed() digits must be between 0 and 100")

		// Exact ties round up (away from zero), not to even.
		test(`[(2.5).toFixed(), (-2.5).toFixed(), (0.5).toFixed(), (1.125).toFixed(2), (1.005).toFixed(2)].join()`, "3,-3,1,1.13,1.00")
		test(`[(-0).toFixed(2), (-1e-10).toFixed(2), (0).toFixed()].join()`, "0.00,-0.00,0")
		test(`(1).toFixed(25)`, "1.0000000000000000000000000")
		test(`(0.1).toFixed(30)`, "0.100000000000000005551115123126")

		// A boxed receiver's own valueOf is not called: the digits are checked first.
		test(`raise:
            var n = new Number(1);
            n.valueOf = function () { throw new Error('called'); };
            n.toFixed(-1);
        `, "RangeError: toFixed() digits must be between 0 and 100")
		test(`
            var n = new Number(1.25);
            n.valueOf = function () { return 7; };
            n.toFixed(1);
        `, "1.3")
	})
}

func TestNumber_toExponential(t *testing.T) {
	tt(t, func() {
		test, _ := test()

		test(`new Number(451).toExponential(2)`, "4.51e+2")
		test(`77.1234.toExponential()`, "7.71234e+1")
		test(`77.1234.toExponential(4)`, "7.7123e+1")
		test(`77.1234.toExponential(2)`, "7.71e+1")
		test(`77 .toExponential()`, "7.7e+1")
		test(`(3).toExponential(2)`, "3.00e+0")
		test(`(0.00015).toExponential(1)`, "1.5e-4")
		test(`[(25).toExponential(0), (-25).toExponential(0), (1.25).toExponential(1)].join()`, "3e+1,-3e+1,1.3e+0")
		test(`[(0).toExponential(), (-0).toExponential(2), (1e23).toExponential(15)].join()`, "0e+0,0.00e+0,9.999999999999999e+22")
		test(`[Infinity.toExponential(), (-Infinity).toExponential(-1), NaN.toExponential(200)].join()`, "Infinity,-Infinity,NaN")

		test(`raise:
            (1).toExponential(101);
        `, "RangeError: toExponential() argument must be between 0 and 100")

		test(`
            var n = new Number(25);
            n.valueOf = function () { return 7; };
            n.toExponential(1);
        `, "2.5e+1")
	})
}

func TestNumber_toPrecision(t *testing.T) {
	tt(t, func() {
		test, _ := test()

		test(`new Number(451).toPrecision()`, "451")
		test(`new Number(451).toPrecision(1)`, "5e+2")
		test(`5.123456.toPrecision()`, "5.123456")
		test(`5.123456.toPrecision(5)`, "5.1235")
		test(`5.123456.toPrecision(2)`, "5.1")
		test(`5.123456.toPrecision(1)`, "5")
		test(`(1.5).toPrecision(5)`, "1.5000")
		test(`(0.0006).toPrecision(13)`, "0.0006000000000000")
		test(`[(123.456).toPrecision(2), (0.00000123).toPrecision(2), (99.5).toPrecision(2)].join()`, "1.2e+2,0.0000012,1.0e+2")
		test(`[(0).toPrecision(3), (-0).toPrecision(1), (-1.25).toPrecision(2)].join()`, "0.00,0,-1.3")
		test(`[Infinity.toPrecision(), (-Infinity).toPrecision(3), NaN.toPrecision(0)].join()`, "Infinity,-Infinity,NaN")

		test(`raise:
            (1).toPrecision(101);
        `, "RangeError: toPrecision() argument must be between 1 and 100")

		// With no precision, the stored number is stringified, not the receiver object.
		test(`
            var n = new Number(NaN);
            n.toString = function () { return 'custom'; };
            n.toPrecision();
        `, "NaN")
		test(`
            var n = new Number(1.5);
            n.valueOf = function () { return 7; };
            n.toPrecision(2);
        `, "1.5")
	})
}

func TestNumber_toLocaleString(t *testing.T) {
	tt(t, func() {
		test, _ := test()

		test(`
            [
                new Number(4510).toLocaleString(),
                new Number(4510).toLocaleString('en-US'),
				new Number(4510).toLocaleString('nl-NL')
            ];
        `, "4,510,4,510,4.510")
	})
}

func TestValue_number(t *testing.T) {
	tt(t, func() {
		nm := toValue(0.0).number()
		is(nm.kind, numberInteger)

		nm = toValue(3.14159).number()
		is(nm.kind, numberFloat)
	})
}

func Test_NaN(t *testing.T) {
	tt(t, func() {
		test, _ := test()

		test(`
            [ NaN === NaN, NaN == NaN ];
        `, "false,false")
	})
}
