package core

import (
	"testing"
)

func TestShouldReturnAlphanumericMode(t *testing.T) {
  testCases := []Case{
    newCase("123456789xx", false),
    newCase("40914300 23", true),
    newCase("40028922--", true),
    newCase("1923424501l", false),
    newCase("12312312AS", true),
    newCase("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:", true),
  }

  for _, testCase := range testCases {
     if AlphanumericMode(testCase.value) != testCase.expected {
       t.Errorf("test failed, expected: %v, value: %s", testCase.expected, testCase.value)
     }
  }
}
