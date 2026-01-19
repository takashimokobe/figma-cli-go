package main

import (
	"figma-cli-go/cmd"
)

var (
	version   = "dev"
	buildDate = "unknown"
	gitCommit = "unknown"
)

func main() {
	cmd.SetVersion(version, buildDate, gitCommit)
	cmd.Execute()
}
