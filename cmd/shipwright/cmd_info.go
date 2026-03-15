package main

import (
	"context"
	"fmt"

	"github.com/edwardsung/shipwright/client"
	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info",
	Short: "Display system-wide information",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(socketPath)
		info, err := c.Info(context.Background())
		if err != nil {
			return err
		}
		fmt.Printf("Server Version:  %s\n", info.ServerVersion)
		fmt.Printf("Containers:      %d\n", info.Containers)
		fmt.Printf("  Running:       %d\n", info.ContainersRunning)
		fmt.Printf("  Stopped:       %d\n", info.ContainersStopped)
		fmt.Printf("Images:          %d\n", info.Images)
		fmt.Printf("Data Root:       %s\n", info.DataRoot)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(infoCmd)
}
