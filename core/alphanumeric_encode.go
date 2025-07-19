package core

import (
	"bufio"
	"fmt"
	"io"
	d "qrcode-algo/debug"
	"strings"
)

func EncodeAlphaNumeric(text string) string {
	scanner := bufio.NewScanner(strings.NewReader(text))

	split := func(data []byte, atEOF bool) (advance int, token []byte, err error) {
		if atEOF {
			return 0, nil, io.EOF
		}
		if len(data) < 2 {
			return 1, data[:1], nil
		}
		return 2, data[:2], nil
	}
	scanner.Split(split)

	var stringBits strings.Builder

	for scanner.Scan() {
		pair := scanner.Text()
		if len(pair) == 2 {
			// pad := 11 because it is two digits https://www.thonky.com/qr-code-tutorial/alphanumeric-mode-encoding
			char1 := string(pair[0])
			rep1 := AlphanumericTable[char1]
			char2 := string(pair[1])
			rep2 := AlphanumericTable[char2]
			calc := (rep1 * 45) + rep2
			bits := fmt.Sprintf("%011b", calc)
			stringBits.WriteString(bits)
			d.Logf("chars: %s,%s, bits: %s\n", char1, char2, bits)
			// stringBits.WriteString(" | ")
			// fmt.Printf("c1: %s, rep1: %d, c2: %s, rep2: %d, calc: %d, bin: %s\n", char1, rep1, char1, rep2, calc, bits)
			continue
		}
		// pad := 6 because it is a single digit https://www.thonky.com/qr-code-tutorial/alphanumeric-mode-encoding
		char1 := string(pair[0])
		rep1 := AlphanumericTable[char1]
		bits := fmt.Sprintf("%06b", rep1)
		stringBits.WriteString(bits)
		d.Logf("char : %s, bits: %s\n", char1, bits)
		// stringBits.WriteString(" | ")
		// fmt.Printf("c1: %s, rep1: %d, bin: %s\n", char1, rep1, bits)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	d.Logf("final: %s", stringBits.String())
	d.Logf("length: %d", len(stringBits.String()))
	return stringBits.String()
}
