package main

import (
	"fmt"
	"os"

	"github.com/sobhit-singh/xmlx/cmd/xmlx/commands"
)

var (
	Version = "0.1.0"
	Commit  = "unknown"
	Date    = "unknown"
)

func main() {
	commands.Version = Version
	cmd := commands.NewRootCommand()
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
