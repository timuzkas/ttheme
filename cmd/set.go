package cmd

import (
	"fmt"
	"os"

	"ttheme/config"

	"github.com/spf13/cobra"
)

var setCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "update one color in palette.toml then apply all",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		key := args[0]
		value := args[1]

		cfg, err := config.Load()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		switch key {
		case "bg":
			cfg.Palette.Bg = value
		case "bg2":
			cfg.Palette.Bg2 = value
		case "border":
			cfg.Palette.Border = value
		case "fg":
			cfg.Palette.Fg = value
		case "muted":
			cfg.Palette.Muted = value
		case "accent":
			cfg.Palette.Accent = value
		case "dim":
			cfg.Palette.Dim = value
		case "danger":
			cfg.Palette.Danger = value
		case "green":
			cfg.Palette.Green = value
		default:
			fmt.Printf("Unknown color key: %s\n", key)
			os.Exit(1)
		}

		if err := config.Save(cfg); err != nil {
			fmt.Printf("Error saving palette: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Updated %s to %s. Applying all...\n", key, value)
		applyCmd.Run(applyCmd, []string{})
	},
}

func init() {
	rootCmd.AddCommand(setCmd)
}
