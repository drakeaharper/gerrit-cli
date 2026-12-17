// Command gendocs regenerates docs/commands and man/ from the command tree.
package main

import (
	"fmt"
	"os"

	"github.com/drakeaharper/gerrit-cli/internal/cmd"
	"github.com/drakeaharper/gerrit-cli/internal/docgen"
)

func main() {
	if err := docgen.Write(cmd.Root(), "docs/commands", "man"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
