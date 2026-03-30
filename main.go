package main

import (
	"os"

	"zoho-cli/cmd"
	"zoho-cli/internal/logging"
)

func main() {
	logging.Init()
	defer logging.Close()

	root := cmd.NewRootCmd()
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
