package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/gotha/aiditor/internal/capture"
	"github.com/gotha/aiditor/internal/export"
)

var (
	captureSessionID string
	captureFormat    string
	captureLimit     int
	includeResponse  bool
)

var captureCmd = &cobra.Command{
	Use:   "capture",
	Short: "Manage captured prompts",
	Long:  "Commands for listing, exporting, and syncing captured prompts.",
}

var captureListCmd = &cobra.Command{
	Use:   "list",
	Short: "List captured prompts",
	RunE:  runCaptureList,
}

var captureExportCmd = &cobra.Command{
	Use:   "export <output-path>",
	Short: "Export captures to file",
	Args:  cobra.ExactArgs(1),
	RunE:  runCaptureExport,
}

var captureSyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync buffered captures to LiteLLM",
	RunE:  runCaptureSync,
}

func init() {
	rootCmd.AddCommand(captureCmd)
	captureCmd.AddCommand(captureListCmd)
	captureCmd.AddCommand(captureExportCmd)
	captureCmd.AddCommand(captureSyncCmd)

	captureListCmd.Flags().StringVar(&captureSessionID, "session", "", "session ID to list")
	captureListCmd.Flags().IntVar(&captureLimit, "limit", 50, "max captures to list")

	captureExportCmd.Flags().StringVar(&captureSessionID, "session", "", "session ID to export")
	captureExportCmd.Flags().StringVar(&captureFormat, "format", "json", "output format: json, markdown")
	captureExportCmd.Flags().BoolVar(&includeResponse, "include-response", true, "include response bodies")
}

func runCaptureList(cmd *cobra.Command, args []string) error {
	cfg := GetConfig()

	store, err := capture.NewStore(cfg.Storage.BufferPath)
	if err != nil {
		return fmt.Errorf("opening store: %w", err)
	}
	defer store.Close()

	// Query captures from database
	rows, err := store.DB().Query(`
		SELECT pc.id, pc.session_id, pc.sequence_num, pc.timestamp, pc.checksum, 
		       pc.litellm_synced, cr.method, cr.url
		FROM prompt_captures pc
		JOIN captured_requests cr ON cr.capture_id = pc.id
		ORDER BY pc.timestamp DESC
		LIMIT ?
	`, captureLimit)
	if err != nil {
		return fmt.Errorf("querying captures: %w", err)
	}
	defer rows.Close()

	fmt.Println("Captured Prompts")
	fmt.Println("================")
	fmt.Println()

	count := 0
	for rows.Next() {
		var id, sessionID, checksum, method, url string
		var seqNum int
		var timestamp string
		var synced bool

		if err := rows.Scan(&id, &sessionID, &seqNum, &timestamp, &checksum, &synced, &method, &url); err != nil {
			continue
		}

		syncStatus := "⏳"
		if synced {
			syncStatus = "✅"
		}

		fmt.Printf("%s %s %s\n", syncStatus, method, truncate(url, 60))
		fmt.Printf("   ID: %s | Seq: %d | Time: %s\n", id[:8], seqNum, timestamp)
		count++
	}

	if count == 0 {
		fmt.Println("No captures found.")
		fmt.Println()
		fmt.Println("Start the proxy to capture prompts:")
		fmt.Println("  aiditor start")
	} else {
		fmt.Printf("\nTotal: %d captures (limit: %d)\n", count, captureLimit)
	}

	return nil
}

func runCaptureExport(cmd *cobra.Command, args []string) error {
	outputPath := args[0]
	
	// Ensure output directory exists
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	// Create dummy session and captures for now
	// In production, load from database
	session := capture.NewSession("export")
	captures := []*capture.PromptCapture{}

	switch captureFormat {
	case "json":
		exporter := export.NewJSONExporter(
			export.WithResponses(includeResponse),
		)
		if err := exporter.ExportToFile(outputPath, session, captures); err != nil {
			return fmt.Errorf("exporting JSON: %w", err)
		}
	case "markdown", "md":
		exporter := export.NewMarkdownExporter(
			export.WithMDResponses(includeResponse),
		)
		if err := exporter.ExportToFile(outputPath, session, captures); err != nil {
			return fmt.Errorf("exporting Markdown: %w", err)
		}
	default:
		return fmt.Errorf("unsupported format: %s", captureFormat)
	}

	fmt.Printf("Exported to: %s\n", outputPath)
	return nil
}

func runCaptureSync(cmd *cobra.Command, args []string) error {
	fmt.Println("Syncing buffered captures to LiteLLM...")
	fmt.Println("Note: Automatic sync runs every 30s when proxy is running.")
	fmt.Println("Manual sync not yet implemented - start the proxy to sync.")
	return nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
