package main

import (
	"os"

	"github.com/mniak/biblia/tools/biblia/translate"
	"github.com/mniak/biblia/tools/biblia/transliterate"
	"github.com/spf13/cobra"
)

func main() {
	cmd := cobra.Command{
		Use: "biblia",
	}
	cmd.AddCommand(
		transliterate.Command(),
	)
	cmd.AddCommand(translate.Commands()...)
	// cobra has already printed the error and the help
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
