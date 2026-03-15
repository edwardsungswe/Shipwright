package main

import (
	"context"
	"fmt"

	"github.com/edwardsung/shipwright/api/types"
	"github.com/edwardsung/shipwright/client"
	"github.com/edwardsung/shipwright/pkg/idgen"
	"github.com/spf13/cobra"
)

var (
	createName    string
	createEnv     []string
	createPorts   []string
	createVolumes []string
	createTty     bool
)

var createCmd = &cobra.Command{
	Use:   "create IMAGE [COMMAND] [ARG...]",
	Short: "Create a container without starting it",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		req := &types.ContainerCreateRequest{
			Image:   args[0],
			Name:    createName,
			Env:     createEnv,
			Ports:   createPorts,
			Volumes: createVolumes,
			Tty:     createTty,
		}
		if len(args) > 1 {
			req.Command = args[1:]
		}

		c := client.New(socketPath)
		resp, err := c.ContainerCreate(context.Background(), req)
		if err != nil {
			return err
		}

		fmt.Printf("%s (%s)\n", idgen.Truncate(resp.ID), resp.Name)
		return nil
	},
}

func init() {
	createCmd.Flags().StringVar(&createName, "name", "", "container name")
	createCmd.Flags().StringSliceVarP(&createEnv, "env", "e", nil, "environment variables")
	createCmd.Flags().StringSliceVarP(&createPorts, "publish", "p", nil, "port mappings")
	createCmd.Flags().StringSliceVarP(&createVolumes, "volume", "v", nil, "volume mounts")
	createCmd.Flags().BoolVarP(&createTty, "tty", "t", false, "allocate a pseudo-TTY")
	rootCmd.AddCommand(createCmd)
}
