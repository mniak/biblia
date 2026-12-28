package translate

import (
	"github.com/mniak/biblia/tools/biblia/portuguese"
	"github.com/mniak/biblia/tools/biblia/verbtable"
	"github.com/spf13/cobra"
)

func verbCmd() *cobra.Command {
	var tables portuguese.Tables
	return &cobra.Command{
		Use:   "verb INFINITIVE...",
		Short: "Create the table of a verb, to fill the forms that do not follow the regular rules",
		Args: cobra.MatchAll(cobra.MinimumNArgs(1), func(_ *cobra.Command, args []string) error {
			// the tables say how a pronominal verb is written, so they are read before validating the arguments
			read, err := portuguese.ReadTables(tablesDir)
			cobra.CheckErr(err)
			tables = read
			return infinitives(tables, args)
		}),
		Run: func(cmd *cobra.Command, args []string) {
			for _, arg := range args {
				name, forms, err := portuguese.VerbTable(arg, tables)
				cobra.CheckErr(err)
				path := verbtable.Path(verbsDir, name)
				cobra.CheckErr(verbtable.Update(path, forms))
				cmd.Println(path)
			}
		},
	}
}

func infinitives(tables portuguese.Tables, args []string) error {
	for _, arg := range args {
		if _, _, err := portuguese.VerbTable(arg, tables); err != nil {
			return err
		}
	}
	return nil
}
