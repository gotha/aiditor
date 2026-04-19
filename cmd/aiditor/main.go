// Package main is the entrypoint for the aiditor CLI.
package main

import (
	"os"

	"github.com/gotha/aiditor/cmd/aiditor/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
