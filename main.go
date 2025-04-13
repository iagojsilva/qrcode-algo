package main

import (
	"fmt"

	"github.com/iagojsilva/qrcode-algo/core"
)

type Mode int

const (
  Numeric Mode = iota
  AlphaNumeric
  Byte
  Kanji
)


func SelectMode(text string) Mode {
  isNumeric := core.NumericMode(text)
  if isNumeric {
    return Numeric
  }
  return Byte
}

func main() {
  fmt.Println(SelectMode("123456789"))
}
