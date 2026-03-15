package main

import (
	"context"
	"fmt"

	"github.com/edwardsung/shipwright/client"
	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start CONTAINER",
	Short: "Start a stopped container",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(socketPath)
		if err := c.ContainerStart(context.Background(), args[0]); err != nil {
			return err
		}
		fmt.Printf("Started: %s\n", args[0])
		return nil
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
