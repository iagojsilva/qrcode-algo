package main

import (
	"fmt"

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
  fmt.Println(SelectMode("123456789A"))
}
