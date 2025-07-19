package debug

import (
	"log"
	"os"
)

var enabled = os.Getenv("DEBUG") == "true"

func init() {
	log.SetFlags(0)
}

func Logf(str string, args ...any) {
	if enabled == false {
		return
	}
	log.Printf(str, args...)
}
