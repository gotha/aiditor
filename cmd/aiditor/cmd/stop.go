package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var forceStop bool

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the capture proxy",
	Long: `Stop the running capture proxy.

Note: The proxy runs in the foreground, so you typically stop it with Ctrl+C.
This command is for stopping a background proxy if implemented.`,
	RunE: runStop,
}

func init() {
	rootCmd.AddCommand(stopCmd)
	stopCmd.Flags().BoolVar(&forceStop, "force", false, "force stop without syncing")
}

func runStop(cmd *cobra.Command, args []string) error {
	fmt.Println("The proxy runs in the foreground.")
	fmt.Println("Press Ctrl+C in the terminal running 'aiditor start' to stop it.")
	fmt.Println()
	fmt.Println("Or disable the system proxy:")
	fmt.Println("  just proxy-off")
	return nil
}
