package main

import (
	"fmt"
	"strings"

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

	
	input := "HELLO WORLD"
	mode := SelectMode(input)
	var stringBits strings.Builder
	// Write mode indicator bits to string
	modeBin := fmt.Sprintf("%04b", mode)
	stringBits.WriteString(modeBin)
	// Write character count bits to string
	lengthBin := fmt.Sprintf("%09b", len(input))
	stringBits.WriteString(" | ")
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
		stringBits.WriteString(" | ")
		stringBits.WriteString(bits)
	case core.Byte:
		fmt.Println("Byte Mode")
		fmt.Println(stringBits.String())
	default:
		errorMsg := fmt.Sprintf("mode %s not implemented", mode)
		panic(errorMsg)
	}

	fmt.Println(stringBits.String())
}
