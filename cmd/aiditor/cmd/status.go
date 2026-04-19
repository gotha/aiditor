package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/gotha/aiditor/internal/litellm"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show proxy and session status",
	Long:  "Display the current status of the proxy server and active capture session.",
	RunE:  runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, args []string) error {
	cfg := GetConfig()

	fmt.Println("Aiditor Status")
	fmt.Println("==============")
	fmt.Println()

	// Check if proxy is running by trying to connect
	// For now, just show configuration
	fmt.Println("Configuration:")
	fmt.Printf("  Proxy Port: %d\n", cfg.Proxy.Port)
	fmt.Printf("  CA Certificate: %s\n", cfg.CA.CertPath)
	fmt.Printf("  Fingerprints: %s\n", cfg.Fingerprints.Directory)
	fmt.Printf("  Buffer DB: %s\n", cfg.Storage.BufferPath)
	fmt.Println()

	if cfg.LiteLLM.Enabled {
		fmt.Println("LiteLLM:")
		fmt.Printf("  URL: %s\n", cfg.LiteLLM.URL)
		fmt.Printf("  Timeout: %ds\n", cfg.LiteLLM.Timeout)

		// Check health
		client := litellm.NewClient(cfg.LiteLLM.URL, time.Duration(cfg.LiteLLM.Timeout)*time.Second)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		health, err := client.Health(ctx)
		cancel()

		if err != nil {
			fmt.Printf("  Status: ❌ unavailable (%v)\n", err)
		} else {
			fmt.Printf("  Status: ✅ %s\n", health.Status)
		}
	} else {
		fmt.Println("LiteLLM: disabled")
	}

	fmt.Println()
	fmt.Println("To start capturing, run:")
	fmt.Println("  aiditor start")

	return nil
}
