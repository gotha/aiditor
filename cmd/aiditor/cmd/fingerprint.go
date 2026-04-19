package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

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

var fingerprintAddCmd = &cobra.Command{
	Use:   "add <yaml-file>",
	Short: "Add a new fingerprint definition",
	Args:  cobra.ExactArgs(1),
	RunE:  runFingerprintAdd,
}

var fingerprintValidateCmd = &cobra.Command{
	Use:   "validate <yaml-file>",
	Short: "Validate a fingerprint definition",
	Args:  cobra.ExactArgs(1),
	RunE:  runFingerprintValidate,
}

func init() {
	rootCmd.AddCommand(fingerprintCmd)
	fingerprintCmd.AddCommand(fingerprintListCmd)
	fingerprintCmd.AddCommand(fingerprintAddCmd)
	fingerprintCmd.AddCommand(fingerprintValidateCmd)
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

func runFingerprintAdd(cmd *cobra.Command, args []string) error {
	sourcePath := args[0]
	cfg := GetConfig()

	// Validate the fingerprint first
	registry := fingerprint.NewRegistry()
	if err := registry.LoadFromFile(sourcePath); err != nil {
		return fmt.Errorf("invalid fingerprint: %w", err)
	}

	// Get the loaded definition name
	names := registry.List()
	if len(names) == 0 {
		return fmt.Errorf("no fingerprint definition found in file")
	}
	name := names[0]

	// Copy to fingerprints directory
	destPath := filepath.Join(cfg.Fingerprints.Directory, filepath.Base(sourcePath))

	// Ensure directory exists
	if err := os.MkdirAll(cfg.Fingerprints.Directory, 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	// Copy file
	src, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("opening source: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("creating destination: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return fmt.Errorf("copying file: %w", err)
	}

	fmt.Printf("Added fingerprint: %s\n", name)
	fmt.Printf("Saved to: %s\n", destPath)

	return nil
}

func runFingerprintValidate(cmd *cobra.Command, args []string) error {
	sourcePath := args[0]

	registry := fingerprint.NewRegistry()
	if err := registry.LoadFromFile(sourcePath); err != nil {
		fmt.Printf("❌ Invalid: %v\n", err)
		return err
	}

	names := registry.List()
	if len(names) == 0 {
		fmt.Println("❌ No fingerprint definition found")
		return fmt.Errorf("no definition found")
	}

	def, _ := registry.Get(names[0])
	fmt.Printf("✅ Valid fingerprint: %s\n", def.Name)
	fmt.Printf("   Endpoints: %d\n", len(def.Endpoints))
	fmt.Printf("   Headers: %d\n", len(def.Headers))
	fmt.Printf("   Priority: %d\n", def.Priority)

	return nil
}
