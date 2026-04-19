// Package cmd contains the CLI commands for aiditor.
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/gotha/aiditor/internal/config"
)

var (
	cfgFile string
	verbose bool
	jsonOut bool
	cfg     *config.Config
)

// rootCmd represents the base command when called without any subcommands.
var rootCmd = &cobra.Command{
	Use:   "aiditor",
	Short: "Capture and analyze prompts from coding agents",
	Long: `Aiditor is a tool for capturing and analyzing prompts sent from 
coding agents (Cursor, Augment Code, Copilot, etc.) to LLM backends.

It provides:
  - MITM proxy for HTTPS traffic interception
  - Agent fingerprinting and identification
  - Prompt capture with byte-level accuracy
  - Integration with LiteLLM for storage and analysis
  - Session replay for comparison and testing`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		cfg, err = config.Load(cfgFile)
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}

		if verbose {
			cfg.Logging.Level = "debug"
		}

		if err := config.SetupLogging(&cfg.Logging); err != nil {
			return fmt.Errorf("setting up logging: %w", err)
		}

		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", config.ConfigPath(), "config file path")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolVar(&jsonOut, "json", false, "output in JSON format")
}

// GetConfig returns the loaded configuration.
func GetConfig() *config.Config {
	return cfg
}

// IsJSONOutput returns true if JSON output is requested.
func IsJSONOutput() bool {
	return jsonOut
}

// IsVerbose returns true if verbose output is requested.
func IsVerbose() bool {
	return verbose
}
