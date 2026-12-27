package translate

import (
	"net"
	"net/http"
	"time"

	"github.com/mniak/biblia/tools/biblia/serve"
	"github.com/spf13/cobra"
)

const tablesDir = "tables"

func serveCmd() *cobra.Command {
	var address string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the site, rebuilding and reloading the browser when the tables change",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			cobra.CheckErr(serveSite(cmd, address))
		},
	}
	cmd.Flags().StringVarP(&address, "address", "a", "localhost:8080", "Address to listen on")
	return cmd
}

func serveSite(cmd *cobra.Command, address string) error {
	if err := SetupSources(cmd); err != nil {
		return err
	}
	// a broken table is reported and can be fixed while the server keeps running
	if err := build(cmd); err != nil {
		cmd.PrintErrln("build failed:", err)
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	server := serve.New(siteDir)
	go serve.Watch(cmd.Context(), tablesDir, 500*time.Millisecond, func() {
		if err := build(cmd); err != nil {
			cmd.PrintErrln("build failed:", err)
			return
		}
		server.Reload()
	})
	cmd.Printf("serving http://%s (press Ctrl+C to stop)\n", listener.Addr())
	return http.Serve(listener, server)
}
