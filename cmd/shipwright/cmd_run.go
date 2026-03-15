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
	runDetach bool
	runName   string
	runEnv    []string
	runPorts  []string
	runVolumes []string
	runTty    bool
)

var runCmd = &cobra.Command{
	Use:   "run IMAGE [COMMAND] [ARG...]",
	Short: "Create and start a container",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		req := &types.ContainerCreateRequest{
			Image:   args[0],
			Name:    runName,
			Env:     runEnv,
			Ports:   runPorts,
			Volumes: runVolumes,
			Tty:     runTty,
		}
		if len(args) > 1 {
			req.Command = args[1:]
		}

		c := client.New(socketPath)

		// Create the container.
		createResp, err := c.ContainerCreate(context.Background(), req)
		if err != nil {
			return fmt.Errorf("create: %w", err)
		}

		// Start the container.
		if err := c.ContainerStart(context.Background(), createResp.ID); err != nil {
			// Clean up on failure.
			c.ContainerRemove(context.Background(), createResp.ID, true)
			return fmt.Errorf("start: %w", err)
		}

		if runDetach {
			fmt.Println(idgen.Truncate(createResp.ID))
		} else {
			fmt.Printf("Container %s (%s) started\n", createResp.Name, idgen.Truncate(createResp.ID))
		}

		return nil
	},
}

func init() {
	runCmd.Flags().BoolVarP(&runDetach, "detach", "d", false, "run container in background")
	runCmd.Flags().StringVar(&runName, "name", "", "container name")
	runCmd.Flags().StringSliceVarP(&runEnv, "env", "e", nil, "environment variables")
	runCmd.Flags().StringSliceVarP(&runPorts, "publish", "p", nil, "port mappings (host:container)")
	runCmd.Flags().StringSliceVarP(&runVolumes, "volume", "v", nil, "volume mounts")
	runCmd.Flags().BoolVarP(&runTty, "tty", "t", false, "allocate a pseudo-TTY")
	rootCmd.AddCommand(runCmd)
}
