package main

import (
	"os"

	"gitlab.com/Linkimania/Me/cmd/me"
)

func main() {
	if len(os.Args) > 1 {
		me.Run("testMessenger")
	} else {
		me.Run("messenger")
	}
}
