package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/gotha/aiditor/internal/fingerprint"
)

var fingerprintCmd = &cobra.Command{
	Use:   "fingerprint",
	Short: "Manage agent fingerprints",
	Long:  "Commands for managing agent fingerprint definitions.",
}

var fingerprintListCmd = &cobra.Command{
	Use:   "list",
	Short: "List loaded fingerprint definitions",
	RunE:  runFingerprintList,
}

func init() {
	rootCmd.AddCommand(fingerprintCmd)
	fingerprintCmd.AddCommand(fingerprintListCmd)
}

func runFingerprintList(cmd *cobra.Command, args []string) error {
	cfg := GetConfig()

	registry := fingerprint.NewRegistry()
	if err := registry.LoadFromDirectory(cfg.Fingerprints.Directory); err != nil {
		return fmt.Errorf("loading fingerprints: %w", err)
	}

	definitions := registry.All()
	if len(definitions) == 0 {
		fmt.Println("No fingerprint definitions loaded.")
		fmt.Printf("Directory: %s\n", cfg.Fingerprints.Directory)
		fmt.Println()
		fmt.Println("Create YAML files in the fingerprints directory to add agent support.")
		return nil
	}

	fmt.Println("Loaded Fingerprint Definitions")
	fmt.Println("==============================")
	fmt.Println()

	for _, def := range definitions {
		fmt.Printf("Name: %s\n", def.Name)
		fmt.Printf("  Priority: %d\n", def.Priority)
		fmt.Printf("  Endpoints:\n")
		for _, ep := range def.Endpoints {
			fmt.Printf("    - %s\n", ep.Pattern)
		}
		if len(def.Headers) > 0 {
			fmt.Printf("  Headers:\n")
			for _, h := range def.Headers {
				fmt.Printf("    - %s: %s\n", h.Name, h.Pattern)
			}
		}
		if def.VersionPattern != "" {
			fmt.Printf("  Version Pattern: %s\n", def.VersionPattern)
		}
		fmt.Println()
	}

	fmt.Printf("Total: %d definitions\n", len(definitions))
	fmt.Printf("Directory: %s\n", cfg.Fingerprints.Directory)

	return nil
}
