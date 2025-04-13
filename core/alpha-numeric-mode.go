package core

import "regexp"

func AlphanumericMode(text string) bool {
  alphanumeric := regexp.MustCompile("^[A-Z0-9 $%*+.\\/:-]+$")
  return alphanumeric.MatchString(text)
}
