package bitwise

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
	assert.Equal(t, int64(15), SetBit(13, 1))

	assert.Equal(t, int64(-9223372036854775808), SetBit(0, 63))
}

func TestFlipBits(t *testing.T) {
	assert.Equal(t, int64(-1), FlipBits(0))
}

func TestModifyBit(t *testing.T) {
	// 13 is in binary .... 1101
	// 15 is in binary .... 1111
	assert.Equal(t, int64(15), ModifyBit(13, 1, 1))
	assert.Equal(t, int64(13), ModifyBit(13, 3, 1))

	assert.Equal(t, int64(-9223372036854775808), ModifyBit(0, 63, 1))
	assert.Equal(t, int64(0), ModifyBit(-9223372036854775808, 63, 0))
}
