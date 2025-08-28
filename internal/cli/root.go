package cli

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "boilerroom",
	Short: "CLI helper for deploying to Steam with steamcmd",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(buildCmd)
}
