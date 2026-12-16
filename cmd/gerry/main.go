package main

import (
	"os"

	"github.com/drakeaharper/gerrit-cli/internal/cmd"
)

var (
	Version   = "dev"
	BuildTime = "unknown"
)

func main() {
	os.Exit(cmd.Execute(Version, BuildTime, os.Args[1:]))
}
