package main

import (
	"github.com/mniak/biblia/tools/biblia/translate"
	"github.com/mniak/biblia/tools/biblia/transliterate"
	"github.com/mniak/biblia/tools/biblia/verb"
	"github.com/spf13/cobra"
)

func main() {
	cmd := cobra.Command{
		Use: "biblia",
	}
	cmd.AddCommand(
		transliterate.Command(),
		verb.Command(),
	)
	cmd.AddCommand(translate.Commands()...)
	cmd.Execute()
}
