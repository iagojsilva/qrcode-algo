package main

import (
	"fmt"
	"strings"
	"math"

	"github.com/iagojsilva/qrcode-algo/core"
)

func SelectMode(text string) core.Mode {
  isNumeric := core.NumericMode(text)
  if isNumeric {
    return core.Numeric
  }
  alphanumeric := core.AlphanumericMode(text)
  if alphanumeric {
    return core.AlphaNumeric
  }
  return core.Byte
}

func main() {
	// version: 1-Qj
	
	input := "HELLO WORLD"
	mode := SelectMode(input)
	var stringBits strings.Builder
	// Write mode indicator bits to string
	modeBin := fmt.Sprintf("%04b", mode)
	stringBits.WriteString(modeBin)
	// Write character count bits to string
	lengthBin := fmt.Sprintf("%09b", len(input))
	//stringBits.WriteString(" | ")
	stringBits.WriteString(lengthBin)

	// TODO: Define capacity based in the provided text
	// capacity := core.QRCodeCapacities[1]["L"].Numeric

	switch mode {
	case core.Numeric:
		fmt.Println("Numeric Mode")
		fmt.Println(stringBits.String())
	case core.AlphaNumeric:
		fmt.Println("AlphaNumeric Mode")
		bits := core.EncodeAlphaNumeric(input)
		//stringBits.WriteString(" | ")
		stringBits.WriteString(bits)
	case core.Byte:
		fmt.Println("Byte Mode")
		fmt.Println(stringBits.String())
	default:
		errorMsg := fmt.Sprintf("mode %s not implemented", mode)
		panic(errorMsg)
	}

	bitStringLen := len(stringBits.String())

	var terminatorsToAdd uint

	// Add a Terminator of 0s if Necessary
	// 104 means max capacity for version 1-Q: 13 bytes * 8 bits = 104 https://www.thonky.com/qr-code-tutorial/error-correction-table
	if remaining := 104 - bitStringLen; remaining < 4 {
		terminatorsToAdd = uint(remaining)
	} else {
		terminatorsToAdd = 4
	}

	// stringBits.WriteString(" | ")
	for range terminatorsToAdd {
		stringBits.WriteString("0")
	}

	bitStringLen = len(stringBits.String())
	// 8 means 8 bits
	// Making the string length multiple of 8
	if bitStringLen % 8 != 0 {
		division := float64(bitStringLen) / 8.0
		n := math.Ceil(division)
		multiple := n * 8
		remaining := int(multiple) - int(bitStringLen)
		// fmt.Printf("division: %f, n: %f, multiple: %f, remaining: %d\n", division, n, multiple, remaining)
		for range remaining {
			stringBits.WriteString("0")
		}
	}

	bitStringLen = len(stringBits.String())
	// Add pad if the string still smaller than the maxcapacity
	if bitStringLen < 104 {
		remaining := 104 - bitStringLen
		// pad means how many 8 bits (one byte) we should add to the string
		pad := remaining / 8

		// fmt.Printf("remaning: %d, pad: %d\n", remaining, pad)

		for i := range pad {
			if i % 2 == 0 {
				stringBits.WriteString("11101100")
				continue
			}
			stringBits.WriteString("00010001")
		}
	}
	fmt.Println(stringBits.String())
	fmt.Println(len(stringBits.String()))
}

