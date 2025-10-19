package main

import (
	"fmt"
	"os"

	"github.com/magnifimind/go-utilities/gt/cmd"
)

const version = "0.1.0"

func main() {
	// Set version for use in commands
	cmd.Version = version

	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
