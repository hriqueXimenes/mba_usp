package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use: "benchmark",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(httpCmd)
	rootCmd.AddCommand(msgCmd)
	rootCmd.AddCommand(grpcCmd)
	rootCmd.AddCommand(allCmd)
}
