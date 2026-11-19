package main

import (
	"os"

	"github.com/goiridium/iridium/cmd/iridium/cmd"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "iridium",
	Short: "Iridium's built in CLI tool for scaffolding",
	Long: `Scaffolds Iridium projects and resources. See https://docs.goiridium.dev
for how to build panels with them.`,
}

func main() {
	rootCmd.AddCommand(cmd.InitCmd)
	rootCmd.AddCommand(cmd.CreateResourceCmd)
	rootCmd.AddCommand(cmd.PruneAliasesCmd)
	rootCmd.AddCommand(cmd.MakeAgentsCmd)
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
