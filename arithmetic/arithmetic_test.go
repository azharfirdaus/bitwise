package arithmetic

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDevide64(t *testing.T) {
	quotation, reminder, err := Devide64(9223372036854775807, 1)
	assert.NoError(t, err)
	assert.Equal(t, int64(9223372036854775807), quotation)
	assert.Equal(t, int64(0), reminder)

	quotation, reminder, err = Devide64(9223372036854775807, -1)
	assert.NoError(t, err)
	assert.Equal(t, int64(-9223372036854775807), quotation)
	assert.Equal(t, int64(0), reminder)

	quotation, reminder, err = Devide64(-9223372036854775807, -1)
	assert.NoError(t, err)
	assert.Equal(t, int64(9223372036854775807), quotation)
	assert.Equal(t, int64(0), reminder)

	quotation, reminder, err = Devide64(14, 3)
	assert.NoError(t, err)
	assert.Equal(t, int64(4), quotation)
	assert.Equal(t, int64(2), reminder)

	quotation, reminder, err = Devide64(8, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), quotation)
	assert.Equal(t, int64(8), reminder)

	/*
		quotation, reminder, err = Devide(2147483647, 1)
		assert.NoError(t, err)
		assert.Equal(t, int32(2147483647), quotation)
		assert.Equal(t, uint32(0), reminder)

		quotation, reminder, err = Devide(2147483647, 2147483647)
		assert.NoError(t, err)
		assert.Equal(t, int32(1), quotation)
		assert.Equal(t, uint32(0), reminder)

		quotation, reminder, err = Devide(100, 1000)
		assert.NoError(t, err)
		assert.Equal(t, int32(0), quotation)
		assert.Equal(t, uint32(100), reminder)

		quotation, reminder, err = Devide(-100, 10)
		assert.NoError(t, err)
		assert.Equal(t, int32(-10), quotation)
		assert.Equal(t, uint32(0), reminder)

		quotation, reminder, err = Devide(-100, -10)
		assert.NoError(t, err)
		assert.Equal(t, int32(10), quotation)
		assert.Equal(t, uint32(0), reminder) */

}

func TestZeroDivisionError(t *testing.T) {
	_, _, err := Devide64(100, 0)
	assert.Error(t, err)
	assert.Equal(t, err, errors.New("zero division error"))
}

func TestDevide64OverflowingError(t *testing.T) {
	_, _, err := Devide64(-9223372036854775808, -1)
	assert.Error(t, err)
	assert.Equal(t, err, errors.New("int64 overflowing error"))
}
