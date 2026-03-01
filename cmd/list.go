package cmd

import (
	"fmt"
	"os"

	"ttheme/config"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "list configured apps + template/output paths",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		fmt.Println("Configured Apps:")
		for _, app := range cfg.Apps {
			fmt.Printf("- %-10s: %s → %s\n", app.Name, app.Template, app.Output)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
