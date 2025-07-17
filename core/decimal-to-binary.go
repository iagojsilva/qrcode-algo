package core

import (
	"strconv"
)

func DecimalToBinary(decimal int, pad int) []Bit {
	stringBits := strconv.FormatInt(int64(decimal), 2)

	bits := []Bit{}

	if l := len(stringBits); l < pad {
		left := pad - l
		for range left {
			bits = append(bits, Bit(0))
		}
	}

	for _, char := range stringBits {
		bits = append(bits, toBit(char))
	}

	return bits
}
