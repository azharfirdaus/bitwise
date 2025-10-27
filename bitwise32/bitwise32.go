package bitwise32

// IsSet checks if the bit at the specified index is set (1) in the given int32
func IsSet(n int32, index int) bool {
	return (n>>index)&1 == 1
}

// SetBit sets the bit at the specified index to 1 (if not already set)
func SetBit(n int32, index int) int32 {
	return n | (1 << index)
}

// ClearBit sets the bit at the specified index to 0 (if not already clear)
func ClearBit(n int32, index int) int32 {
	return n & ^(1 << index)
}

// FlipBit toggles the bit at the specified index (0 becomes 1, 1 becomes 0)
func FlipBit(n int32, index int) int32 {
	return n ^ (1 << index)
}

func FlipBits(n int32) int32 {
	return ^n
}

func ModifyBit(n int32, index int32, state int32) int32 {
	return (n & ^(1 << index)) | -state&(1<<index)
}

// IsEven checks if the set of bits is even or odd.
// IsEven returns true if the set of bits is even or otherwise
func IsEven(n int32) bool {
	return (n & 1) == 0
}

func IsThePowerOfTwo(n int32) bool {
	return (n & (n - 1)) == 0
}
