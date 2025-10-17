package main

import (
	"fmt"
	"math"
	"strings"

	"qrcode-algo/core"
)

const TRACE = true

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
	// version: 1-Q
	input := "ASDFG ASDGH"
	// input = "HELLO WORLD"

	if TRACE {
		fmt.Printf("text: %s\n", input)
	}
	mode := SelectMode(input)
	var stringBits strings.Builder
	// Write mode indicator bits to string
	modeBin := fmt.Sprintf("%04b", mode)
	stringBits.WriteString(modeBin)
	// Write character count bits to string
	lengthBin := fmt.Sprintf("%09b", len(input))
	// stringBits.WriteString(" | ")
	stringBits.WriteString(lengthBin)

	// TODO: Define capacity based in the provided text
	// capacity := core.QRCodeCapacities[1]["Q"].AlphaNumeric

	switch mode {
	case core.Numeric:
	case core.AlphaNumeric:
		bits := core.EncodeAlphaNumeric(input)
		// stringBits.WriteString(" | ")
		stringBits.WriteString(bits)
	case core.Byte:
	default:
		errorMsg := fmt.Sprintf("mode %s not implemented", mode)
		panic(errorMsg)
	}

	bitStringLen := len(stringBits.String())

	var terminatorsToAdd uint

	// Add a Terminator of 0s if Necessary
	// 13 * 8 means max capacity for version 1-Q: 13 bytes * 8 bits https://www.thonky.com/qr-code-tutorial/error-correction-table
	capacity := 13 * 8
	if remaining := capacity - bitStringLen; remaining < 4 {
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
	if bitStringLen%8 != 0 {
		division := float64(bitStringLen) / 8.0
		n := math.Ceil(division)
		multiple := n * 8
		remaining := int(multiple) - int(bitStringLen)
		// d.Logf("division: %f, n: %f, multiple: %f, remaining: %d\n", division, n, multiple, remaining)
		for range remaining {
			stringBits.WriteString("0")
		}
	}

	bitStringLen = len(stringBits.String())
	// Add pad if the string still smaller than the maxcapacity
	if bitStringLen < capacity {
		remaining := capacity - bitStringLen
		// pad means how many 8 bits (one byte) we should add to the string
		pad := remaining / 8

		// d.Logf("remaning: %d, pad: %d\n", remaining, pad)

		for i := range pad {
			if i%2 == 0 {
				stringBits.WriteString("11101100")
				continue
			}
			stringBits.WriteString("00010001")
		}
	}
	decimals := core.BinaryToDecimal(stringBits.String())

	qtdTerms := len(decimals)
	dataPolyN := core.PolyN{}
	// 1-Q
	codewords := 13

	for i, c := range decimals {
		// To make sure that the exponent of the lead term doesn't become too small during the division,
		// multiply the message polynomial by x^n where n is the number of error correction codewords that are needed.
		// In this case n is 13, for 13 error correction codewords, so multiply the message polynomial by x^13
		e := (qtdTerms - (i + 1)) + codewords
		a := core.LogTable[c]
		c = core.AlphaMap[a]
		term := core.Term{A: a, C: int(c), E: e}
		dataPolyN = append(dataPolyN, &term)
	}

	generatedPolyN := core.PolyGenerator(codewords)

	// The lead term of the generator polynomial should also have the same exponent, so multiply by x18 to get
	for _, term := range generatedPolyN {
		term.E = term.E + 12
	}

	if TRACE {
		fmt.Printf("decimals: %v\n", decimals)
		fmt.Printf("dataPolyN: \n%v\n", dataPolyN)
		fmt.Printf("generatedPolyN: %v\n", generatedPolyN)
	}
	currentPolyN := dataPolyN
	polyNToMultiply := dataPolyN[0]
	i := 0
	target := 0
	for {
		if i == qtdTerms {
			break
		}

		// Multiply the lead term of the message by the generatedPolyN
		multResult := core.Multiply(polyNToMultiply, generatedPolyN)
		if i == target {
			if TRACE {
				fmt.Printf("multResult: \n%v\n", multResult)
				fmt.Printf("currentPolyN: \n%v\n", currentPolyN)
				// fmt.Printf("generatedPolyN: %v\n", generatedPolyN)
			}
		}

		// Xor the result with the message Polynomial
		currentPolyN = core.Xor(multResult, currentPolyN)
		if i == target {
			if TRACE {
				fmt.Printf("currentPolyN: \n%v\n", multResult)
			}
		}

		// The next multiplier will be the lead term of the XOR's result
		polyNToMultiply = currentPolyN[0]

		// Decrease one expoent from generatedPolyN
		for _, term := range generatedPolyN {
			term.E = term.E - 1
		}
		i++
	}

	if TRACE {
		fmt.Printf("currentPolyN: \n%v\n", currentPolyN)
	}

	errorCorrectionCodes := []int{}
	for _, term := range currentPolyN {
		errorCorrectionCodes = append(errorCorrectionCodes, term.C)
		bits := fmt.Sprintf("%08b", term.C)
		stringBits.WriteString(bits)
	}
	printECC(errorCorrectionCodes, decimals)

	// d.Logf("bits final: %s\n", stringBits.String())
	// d.Logf("bits final (len): %d\n", len(stringBits.String()))
	core.DrawQRCode(1, stringBits)
}

func printECC(ECC []int, DCW []int64) {
	fmt.Println("Data Codes")
	for i, n := range DCW {
		fmt.Printf("%x", n)
		if i != len(DCW)-1 {
			fmt.Print(":")
		} else {
			fmt.Println()
		}
	}

	fmt.Println("EC Codes")
	for i, coe := range ECC {
		fmt.Printf("%x", coe)
		if i != len(ECC)-1 {
			fmt.Print(":")
		} else {
			fmt.Println()
		}
	}

}
