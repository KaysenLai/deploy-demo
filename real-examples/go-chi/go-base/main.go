package main

import (
	"os"

	"github.com/dhax/go-base/cmd"
)

func main() {
	if len(os.Args) == 1 {
		cmd.RootCmd.SetArgs([]string{"serve"})
	}
	cmd.Execute()
}
