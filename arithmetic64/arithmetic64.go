package arithmetic

import (
	"errors"

	bitwise64 "github.com/azharfirdaus/bitwise/bitwise64"
)

const MaxInt64Length int = 64

func Devide64(dividend int64, divisor int64) (int64, int64, error) {
	if divisor == 0 {
		return 0, 0, errors.New("zero division error")
	}

	if dividend == -9223372036854775808 {
		return 0, 0, errors.New("int64 overflowing error")
	}

	negDividendSign, negDivisorSign := dividend < 0, divisor < 0
	negSign := negDividendSign != negDivisorSign

	if dividend < 0 {
		dividend = Negate64(dividend)
	}

	if divisor < 0 {
		divisor = Negate64(divisor)
	}

	quotation, reminder := devide64(dividend, divisor)
	if negSign {
		quotation = Negate64(quotation)
	}
	return quotation, reminder, nil
}

func devide64(divident int64, divisor int64) (int64, int64) {
	q := divident
	m := divisor
	var accumulator int64 = 0

	i := MaxInt64Length - 1
	for i > 0 {
		is63PositionSet := bitwise64.IsSet(q, MaxInt64Length-2)

		q = q << 1
		q = bitwise64.ClearBit(q, MaxInt64Length-1)

		accumulator = accumulator << 1
		if is63PositionSet {
			accumulator += 1
		}

		accumulator = accumulator - m
		isSignAccumulatorSet := bitwise64.IsSet(accumulator, MaxInt64Length-1)
		if isSignAccumulatorSet {
			// restore accumulator
			accumulator += m
		} else {
			q += 1
		}
		i -= 1
	}

	return q, accumulator
}

func Negate64(n int64) int64 {
	return bitwise64.FlipBits(n) + 1
}
