package bitwise32

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsSet(t *testing.T) {

	// 13 is in binary .... 1101
	assert.Equal(t, true, IsSet(13, 0))
	assert.Equal(t, false, IsSet(13, 1))

	assert.Equal(t, true, IsSet(-13, 31))
}

func TestSetBit(t *testing.T) {
	// 13 is in binary .... 1101
	// 15 is in binary .... 1111
	assert.Equal(t, int32(15), SetBit(13, 1))

	assert.Equal(t, int32(-2147483648), SetBit(0, 31))
}

func TestFlipBits(t *testing.T) {
	assert.Equal(t, int32(-1), FlipBits(0))
}

func TestModifyBit(t *testing.T) {
	// 13 is in binary .... 1101
	// 15 is in binary .... 1111
	assert.Equal(t, int32(15), ModifyBit(13, 1, 1))
	assert.Equal(t, int32(13), ModifyBit(13, 3, 1))

	assert.Equal(t, int32(-2147483648), ModifyBit(0, 31, 1))
	assert.Equal(t, int32(0), ModifyBit(-2147483648, 31, 0))
}
