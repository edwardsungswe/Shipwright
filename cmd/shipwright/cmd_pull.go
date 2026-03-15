package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"

	"github.com/edwardsung/shipwright/api/types"
	"github.com/edwardsung/shipwright/client"
	"github.com/spf13/cobra"
)

var pullCmd = &cobra.Command{
	Use:   "pull IMAGE",
	Short: "Pull an image from a registry",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(socketPath)
		resp, err := c.ImagePull(context.Background(), args[0])
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 400 {
			var errResp types.ErrorResponse
			json.NewDecoder(resp.Body).Decode(&errResp)
			return fmt.Errorf("%s", errResp.Error)
		}

		// Try to parse as ImageInfo (non-streaming response).
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Bytes()
			// Try as ImageInfo.
			var info types.ImageInfo
			if err := json.Unmarshal(line, &info); err == nil && info.ID != "" {
				fmt.Printf("Pulled: %s\n", info.Reference)
				fmt.Printf("Digest: %s\n", info.ID)
				fmt.Printf("Size:   %d bytes\n", info.Size)
				return nil
			}
			// Try as progress.
			var progress types.ImagePullProgress
			if err := json.Unmarshal(line, &progress); err == nil && progress.Status != "" {
				fmt.Println(progress.Status)
			}
		}

		// If body wasn't newline-delimited, parse directly.
		return nil
	},
}

func init() {
	rootCmd.AddCommand(pullCmd)
}
