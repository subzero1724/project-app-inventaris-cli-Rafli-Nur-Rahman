package cmd

import (
	"Inventaris/internal/handler"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "inventaris",
	Short: "Aplikasi CLI Sistem Inventaris Kantor",
}

func Execute() {
	rootCmd.AddCommand(handler.CategoryCommand())
	rootCmd.AddCommand(handler.ItemCommand())
	rootCmd.Execute()
}
