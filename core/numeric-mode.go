package core

import "unicode"

func NumericMode(text string) bool {
  isNumeric := []bool{}

  for _, s := range text {
    if unicode.IsDigit(s){
      isNumeric = append(isNumeric, true)
    }
  }

  return len(isNumeric) == len(text)
}

