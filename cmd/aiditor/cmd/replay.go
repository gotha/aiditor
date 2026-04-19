package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/gotha/aiditor/internal/capture"
	"github.com/gotha/aiditor/internal/replay"
)

var (
	replayTarget   string
	replaySpeed    float64
	replayDryRun   bool
	replayAuth     string
	replayOutput   string
)

var replayCmd = &cobra.Command{
	Use:   "replay <session-id>",
	Short: "Replay a capture session",
	Long: `Replay a captured session against the original or different endpoint.

Use --dry-run to validate the sequence without sending requests.
Use --target to override the target URL.
Use --speed to control replay timing (1.0 = realtime, 2.0 = 2x speed).`,
	Args: cobra.ExactArgs(1),
	RunE: runReplay,
}

func init() {
	rootCmd.AddCommand(replayCmd)

	replayCmd.Flags().StringVar(&replayTarget, "target", "", "override target URL")
	replayCmd.Flags().Float64Var(&replaySpeed, "speed", 1.0, "timing multiplier (1.0 = realtime)")
	replayCmd.Flags().BoolVar(&replayDryRun, "dry-run", false, "validate without sending")
	replayCmd.Flags().StringVar(&replayAuth, "auth", "", "replacement auth token")
	replayCmd.Flags().StringVar(&replayOutput, "output", "", "save responses to file")
}

func runReplay(cmd *cobra.Command, args []string) error {
	sessionID := args[0]
	cfg := GetConfig()

	// Open store
	store, err := capture.NewStore(cfg.Storage.BufferPath)
	if err != nil {
		return fmt.Errorf("opening store: %w", err)
	}
	defer store.Close()

	// Load captures for session
	captures, err := loadCaptures(store, sessionID)
	if err != nil {
		return fmt.Errorf("loading captures: %w", err)
	}

	if len(captures) == 0 {
		return fmt.Errorf("no captures found for session: %s", sessionID)
	}

	fmt.Printf("Replaying session: %s\n", sessionID)
	fmt.Printf("Captures: %d\n", len(captures))
	fmt.Printf("Speed: %.1fx\n", replaySpeed)
	fmt.Printf("Dry run: %v\n", replayDryRun)
	if replayTarget != "" {
		fmt.Printf("Target: %s\n", replayTarget)
	}
	fmt.Println()

	// Create replay engine
	config := &replay.Config{
		SessionID:        sessionID,
		TargetURL:        replayTarget,
		TimingMultiplier: replaySpeed,
		DryRun:           replayDryRun,
		AuthOverride:     replayAuth,
	}
	engine := replay.NewEngine(config)

	// Run replay
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	results, err := engine.ReplaySession(ctx, captures)
	if err != nil {
		return fmt.Errorf("replay failed: %w", err)
	}

	// Print summary
	matched := 0
	failed := 0
	for _, r := range results {
		if r.Error != "" {
			failed++
		} else if r.Matched {
			matched++
		}
	}

	fmt.Println()
	fmt.Printf("Results: %d matched, %d failed, %d total\n", matched, failed, len(results))

	if replayDryRun {
		fmt.Println("\nDry run complete - no requests were sent.")
	}

	return nil
}

func loadCaptures(store *capture.Store, sessionID string) ([]*capture.PromptCapture, error) {
	rows, err := store.DB().Query(`
		SELECT pc.id, pc.session_id, pc.sequence_num, pc.timestamp, pc.checksum,
		       cr.method, cr.url, cr.headers, cr.body,
		       COALESCE(cp.status_code, 0), COALESCE(cp.body, '')
		FROM prompt_captures pc
		JOIN captured_requests cr ON cr.capture_id = pc.id
		LEFT JOIN captured_responses cp ON cp.capture_id = pc.id
		WHERE pc.session_id = ?
		ORDER BY pc.sequence_num
	`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var captures []*capture.PromptCapture
	for rows.Next() {
		c := &capture.PromptCapture{
			Request:  &capture.CapturedRequest{},
			Response: &capture.CapturedResponse{},
		}
		var timestamp string
		var headers string
		
		err := rows.Scan(
			&c.ID, &c.SessionID, &c.SequenceNum, &timestamp, &c.Checksum,
			&c.Request.Method, &c.Request.URL, &headers, &c.Request.Body,
			&c.Response.StatusCode, &c.Response.Body,
		)
		if err != nil {
			continue
		}
		
		c.Timestamp, _ = time.Parse(time.RFC3339, timestamp)
		captures = append(captures, c)
	}

	return captures, nil
}
