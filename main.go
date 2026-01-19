package main

import (
	"github.com/takashimokobe/figma-cli-go/cmd"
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
