package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "portguard [port]",
	Short: "Find and safely kill processes blocking ports",
	Long:  "portguard helps developers quickly find and kill processes blocking ports.",
	Args:  cobra.ExactArgs(1),
	RunE:  runCheck,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

