package cli

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "rapyta",
	Short: "Rapyta is a CLI to generate production-ready boilerplates",
	Long: `Rapyta helps you bootstrap backend and devops projects with
clean architecture, security and infrastructure by default.`,
}

func Execute() error {
	return rootCmd.Execute()
}
