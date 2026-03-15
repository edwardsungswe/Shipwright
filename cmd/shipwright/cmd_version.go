package main

import (
	"context"
	"fmt"

	"github.com/edwardsung/shipwright/client"
	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show Shipwright version",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(socketPath)
		v, err := c.Version(context.Background())
		if err != nil {
			return err
		}
		fmt.Printf("Shipwright version %s\n", v.Version)
		fmt.Printf("Go version: %s\n", v.GoVersion)
		fmt.Printf("OS/Arch: %s/%s\n", v.OS, v.Arch)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
