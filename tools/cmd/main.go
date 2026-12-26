package main

import (
	"github.com/mniak/biblia/tools/cmd/translate"
	"github.com/mniak/biblia/tools/cmd/transliterate"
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
	cmd.Execute()
}
