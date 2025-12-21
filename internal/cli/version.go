package cli

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

var (
	version = "dev"
	built   = "unknown"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the CLI version",
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		if _, err := fmt.Fprintf(out, "Version:          %s\n", version); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "Built:            %s\n", built); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "OS/Arch:          %s/%s\n", runtime.GOOS, runtime.GOARCH); err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
