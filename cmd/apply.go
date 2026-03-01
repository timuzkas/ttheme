package cmd

import (
	"fmt"
	"os"

	"ttheme/config"
	"ttheme/template"

	"github.com/spf13/cobra"
)

var applyCmd = &cobra.Command{
	Use:   "apply [app]",
	Short: "render all templates → write all outputs",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		if len(args) > 0 {
			appName := args[0]
			var targetApp *config.App
			for _, app := range cfg.Apps {
				if app.Name == appName {
					targetApp = &app
					break
				}
			}

			if targetApp == nil {
				fmt.Printf("App '%s' not found in palette.toml\n", appName)
				os.Exit(1)
			}

			if err := template.Write(targetApp.Template, targetApp.Output, cfg.Palette); err != nil {
				fmt.Printf("Error rendering %s: %v\n", targetApp.Name, err)
				os.Exit(1)
			}
			fmt.Printf("Applied: %s\n", targetApp.Name)
		} else {
			for _, app := range cfg.Apps {
				if err := template.Write(app.Template, app.Output, cfg.Palette); err != nil {
					fmt.Printf("Error rendering %s: %v\n", app.Name, err)
					os.Exit(1)
				}
				fmt.Printf("Applied: %s\n", app.Name)
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(applyCmd)
}
