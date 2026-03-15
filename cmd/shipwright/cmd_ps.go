package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/edwardsung/shipwright/client"
	"github.com/edwardsung/shipwright/pkg/idgen"
	"github.com/spf13/cobra"
)

var (
	psAll   bool
	psQuiet bool
)

var psCmd = &cobra.Command{
	Use:   "ps",
	Short: "List containers",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(socketPath)
		containers, err := c.ContainerList(context.Background(), psAll)
		if err != nil {
			return err
		}

		if psQuiet {
			for _, ctr := range containers {
				fmt.Println(idgen.Truncate(ctr.ID))
			}
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "CONTAINER ID\tNAME\tIMAGE\tCOMMAND\tSTATE\tCREATED")
		for _, ctr := range containers {
			command := ""
			if len(ctr.Command) > 0 {
				command = strings.Join(ctr.Command, " ")
				if len(command) > 30 {
					command = command[:27] + "..."
				}
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
				idgen.Truncate(ctr.ID),
				ctr.Name,
				ctr.Image,
				command,
				ctr.State,
				ctr.CreatedAt.Format("2006-01-02 15:04"),
			)
		}
		return w.Flush()
	},
}

func init() {
	psCmd.Flags().BoolVarP(&psAll, "all", "a", false, "show all containers (default: running only)")
	psCmd.Flags().BoolVarP(&psQuiet, "quiet", "q", false, "only show container IDs")
	rootCmd.AddCommand(psCmd)
}
