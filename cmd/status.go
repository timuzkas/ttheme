package cmd

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"ttheme/config"

	"github.com/spf13/cobra"
)

func hexToRGB(hex string) (int, int, int) {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 {
		return 0, 0, 0
	}
	r, _ := strconv.ParseInt(hex[0:2], 16, 64)
	g, _ := strconv.ParseInt(hex[2:4], 16, 64)
	b, _ := strconv.ParseInt(hex[4:6], 16, 64)
	return int(r), int(g), int(b)
}

func printSwatch(name, hex string) {
	r, g, b := hexToRGB(hex)
	fmt.Printf("%-8s \033[48;2;%d;%d;%dm   \033[0m %s\n", name, r, g, b, hex)
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "print current palette as colored swatches",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		fmt.Println("Current Palette:")
		printSwatch("bg", cfg.Palette.Bg)
		printSwatch("bg2", cfg.Palette.Bg2)
		printSwatch("border", cfg.Palette.Border)
		printSwatch("fg", cfg.Palette.Fg)
		printSwatch("muted", cfg.Palette.Muted)
		printSwatch("accent", cfg.Palette.Accent)
		printSwatch("dim", cfg.Palette.Dim)
		printSwatch("danger", cfg.Palette.Danger)
		printSwatch("green", cfg.Palette.Green)
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
