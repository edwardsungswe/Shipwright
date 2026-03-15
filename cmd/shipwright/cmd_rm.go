package main

import (
	"context"
	"fmt"

	"github.com/edwardsung/shipwright/client"
	"github.com/spf13/cobra"
)

var rmForce bool

var rmCmd = &cobra.Command{
	Use:   "rm CONTAINER",
	Short: "Remove a container",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(socketPath)
		if err := c.ContainerRemove(context.Background(), args[0], rmForce); err != nil {
			return err
		}
		fmt.Printf("Removed: %s\n", args[0])
		return nil
	},
}

func init() {
	rmCmd.Flags().BoolVarP(&rmForce, "force", "f", false, "force remove a running container")
	rootCmd.AddCommand(rmCmd)
}
