package main

import (
	"context"
	"fmt"
	"text/tabwriter"
	"os"

	"github.com/edwardsung/shipwright/client"
	"github.com/edwardsung/shipwright/pkg/idgen"
	"github.com/spf13/cobra"
)

var imagesQuiet bool

var imagesCmd = &cobra.Command{
	Use:   "images",
	Short: "List images",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(socketPath)
		images, err := c.ImageList(context.Background())
		if err != nil {
			return err
		}

		if imagesQuiet {
			for _, img := range images {
				fmt.Println(idgen.Truncate(img.ID))
			}
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "REPOSITORY\tID\tSIZE\tCREATED")
		for _, img := range images {
			size := formatSize(img.Size)
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
				img.Reference,
				idgen.Truncate(img.ID),
				size,
				img.CreatedAt.Format("2006-01-02 15:04"),
			)
		}
		return w.Flush()
	},
}

func formatSize(bytes int64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
	)
	switch {
	case bytes >= gb:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(gb))
	case bytes >= mb:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(mb))
	case bytes >= kb:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(kb))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func init() {
	imagesCmd.Flags().BoolVarP(&imagesQuiet, "quiet", "q", false, "only show image IDs")
	rootCmd.AddCommand(imagesCmd)
}
