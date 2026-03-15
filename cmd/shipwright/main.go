package main

import (
	"os"

	"github.com/spf13/cobra"
)

var socketPath string

var rootCmd = &cobra.Command{
	Use:   "shipwright",
	Short: "Shipwright - a container management tool",
	Long:  "Shipwright is a container management tool built on containerd.",
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&socketPath, "host", "H", "/var/run/shipwright.sock", "daemon socket path")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
