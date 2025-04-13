package core

import (
	"testing"
)

type Case struct {
  value string
  expected bool
}

func newCase(value string, expected bool) Case {
  return Case{
    value,
    expected,
  }
}

func TestShouldReturnNumericMode(t *testing.T) {
  testCases := []Case{
    newCase("123456789", true),
    newCase("40914300", true),
    newCase("40028922", true),
    newCase("1923424501l", false),
    newCase("12312312AS", false),
  }

  for _, testCase := range testCases {
     if NumericMode(testCase.value) != testCase.expected {
        t.Errorf("expected to get Numeric but didn't")
     }
  }
}
