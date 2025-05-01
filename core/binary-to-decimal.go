package core

import (
	"fmt"
	"bufio"
	"strings"
	"strconv"
	"io"
)

func BinaryToDecimal(stringBits string) []int64 {
	// TODO: Should be dinamic
	// 4 is the bits of the mode indicator
	// 9 is the bits of the length indicator
	// length indicator depends on the version
	scanner := bufio.NewScanner(strings.NewReader(stringBits))

	// 8 bits 
	char := 8

	split := func(data []byte, atEOF bool) (advance int, token []byte, err error) {
		if atEOF {
			return 0, nil, io.EOF
		}
		if len(data) < char {
			return 0, nil, fmt.Errorf("data wasn't expected to be less than %d", char)
		}
		return char, data[:char], nil

	}	
	scanner.Split(split)

	decimals := []int64{}

	for scanner.Scan() {
		bits := scanner.Text()
		decimal, err := strconv.ParseInt(bits, 2, 64)
		if err != nil {
			panic(err)
		}
		decimals = append(decimals, decimal)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println(err.Error())
	}
	return decimals
}
