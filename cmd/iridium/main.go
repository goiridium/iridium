package main

import (
	"os"

	"github.com/iridiumgo/iridium/cmd/iridium/cmd"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "iridium",
	Short: "Iridium's built in CLI tool for scaffolding",
	Long:  `Please see our documentation for advanced useable.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func main() {
	rootCmd.AddCommand(cmd.InitCmd)
	rootCmd.AddCommand(cmd.ShortCmd)
	rootCmd.AddCommand(cmd.CreateResourceCmd)
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
