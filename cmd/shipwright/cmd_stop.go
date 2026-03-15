package main

import (
	"context"
	"fmt"

	"github.com/edwardsung/shipwright/client"
	"github.com/spf13/cobra"
)

var stopTimeout int

var stopCmd = &cobra.Command{
	Use:   "stop CONTAINER",
	Short: "Stop a running container",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(socketPath)
		if err := c.ContainerStop(context.Background(), args[0], stopTimeout); err != nil {
			return err
		}
		fmt.Printf("Stopped: %s\n", args[0])
		return nil
	},
}

func init() {
	stopCmd.Flags().IntVarP(&stopTimeout, "timeout", "t", 10, "seconds to wait before killing")
	rootCmd.AddCommand(stopCmd)
}
