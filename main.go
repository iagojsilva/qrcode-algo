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
	var stringBits strings.Builder
	// Add mode indicator
	modeBin := fmt.Sprintf("%04b", SelectMode(input))
	stringBits.WriteString(modeBin)

	// Add character count
	length := len(input)
	// TODO: Define the pad based on version and mode
	// pad := 9
	lengthBin := fmt.Sprintf("%09b", length)
	stringBits.WriteString(" | ")
	stringBits.WriteString(lengthBin)

	// TODO: Define capacity based in the provided text
	// capacity := core.QRCodeCapacities[1]["L"].Numeric
	fmt.Println(stringBits.String())
}
