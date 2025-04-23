package core

import (
	"fmt"
	"strings"
	"bufio"
	"errors"
)


func EncodeAlphaNumeric(text string) string {
   scanner := bufio.NewScanner(strings.NewReader(text))

   split := func(data []byte, atEOF bool)(advance int, token []byte, err error) {
		if atEOF {
			return 0, nil, errors.New("EOF")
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
	   fmt.Println(pair)
	   if len(pair) == 2 {
		   // pad := 11
		   char1 := string(pair[0])
		   rep1 := AlphanumericTable[char1]
		   char2 := string(pair[1])
		   rep2 := AlphanumericTable[char2]
		   calc := (rep1 * 45) + rep2
		   bits := fmt.Sprintf("%011b", calc)
		   stringBits.WriteString(bits)
		   fmt.Printf("c1: %s, rep1: %d, c2: %s, rep2: %d, calc: %d, bin: %s\n", char1, rep1, char1, rep2, calc, bits)
		   continue
	   }
	   // pad := 6
	   char1 := string(pair[0])
	   rep1 := AlphanumericTable[char1]
	   bits := fmt.Sprintf("%06b", rep1)
	   stringBits.WriteString(bits)
	   fmt.Printf("c1: %s, rep1: %d, bin: %s\n", char1, rep1, bits)
   }
   if scanner.Err() != nil {
	   fmt.Println(scanner.Err())
   }
   return stringBits.String()
}
