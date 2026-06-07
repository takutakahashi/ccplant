package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/takutakahashi/ccplant/cmd"
)

var rootCmd = &cobra.Command{
	Use:   "agentapi-proxy",
	Short: "agentapi-proxy client CLI",
}

func init() {
	rootCmd.AddCommand(cmd.ClientCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
