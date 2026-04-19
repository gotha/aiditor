package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"

	"github.com/gotha/aiditor/internal/fingerprint"
	"github.com/gotha/aiditor/internal/proxy"
)

var (
	proxyPort        int
	litellmURL       string
	fingerprintsDir  string
	sessionName      string
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the capture proxy",
	Long: `Start the MITM proxy to capture coding agent traffic.

The proxy will intercept HTTPS traffic, detect coding agents,
and capture prompts/responses for analysis.`,
	RunE: runStart,
}

func init() {
	rootCmd.AddCommand(startCmd)

	startCmd.Flags().IntVarP(&proxyPort, "port", "p", 0, "proxy listen port (default from config)")
	startCmd.Flags().StringVar(&litellmURL, "litellm-url", "", "LiteLLM proxy URL (default from config)")
	startCmd.Flags().StringVarP(&fingerprintsDir, "fingerprints", "f", "", "fingerprints directory (default from config)")
	startCmd.Flags().StringVarP(&sessionName, "session-name", "n", "", "session name (auto-generated if empty)")
}

func runStart(cmd *cobra.Command, args []string) error {
	cfg := GetConfig()

	// Override config with flags
	if proxyPort > 0 {
		cfg.Proxy.Port = proxyPort
	}
	if litellmURL != "" {
		cfg.LiteLLM.URL = litellmURL
	}
	if fingerprintsDir != "" {
		cfg.Fingerprints.Directory = fingerprintsDir
	}

	// Load fingerprints
	registry := fingerprint.NewRegistry()
	if err := registry.LoadFromDirectory(cfg.Fingerprints.Directory); err != nil {
		log.Warn().Err(err).Msg("Failed to load fingerprints")
	}

	log.Info().
		Int("count", registry.Count()).
		Str("dir", cfg.Fingerprints.Directory).
		Msg("Loaded fingerprints")

	// Create proxy
	proxyCfg := &proxy.Config{
		Host:           cfg.Proxy.Host,
		Port:           cfg.Proxy.Port,
		CertPath:       cfg.CA.CertPath,
		KeyPath:        cfg.CA.KeyPath,
		Verbose:        IsVerbose(),
		FingerprintDir: cfg.Fingerprints.Directory,
	}

	p, err := proxy.New(proxyCfg, registry)
	if err != nil {
		return fmt.Errorf("creating proxy: %w", err)
	}

	// Add interceptor
	interceptor := proxy.NewInterceptor(10000)
	p.AddHandler(interceptor)

	// Print startup info
	fmt.Println()
	fmt.Printf("Proxy started on :%d\n", cfg.Proxy.Port)
	fmt.Printf("CA certificate: %s\n", cfg.CA.CertPath)
	fmt.Printf("Loaded fingerprints: %v\n", registry.List())
	if cfg.LiteLLM.Enabled {
		fmt.Printf("LiteLLM: %s\n", cfg.LiteLLM.URL)
	}
	fmt.Println()
	fmt.Println("Configure your coding agent to use this proxy:")
	fmt.Printf("  HTTP_PROXY=http://%s:%d\n", cfg.Proxy.Host, cfg.Proxy.Port)
	fmt.Printf("  HTTPS_PROXY=http://%s:%d\n", cfg.Proxy.Host, cfg.Proxy.Port)
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println()

	// Handle shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start proxy in goroutine
	errChan := make(chan error, 1)
	go func() {
		errChan <- p.Start()
	}()

	// Process captures in background
	go func() {
		for capture := range interceptor.Captures() {
			log.Info().
				Str("agent", capture.Fingerprint.AgentName).
				Str("method", capture.Request.Method).
				Str("url", capture.Request.URL).
				Int("status", capture.Response.StatusCode).
				Msg("Captured request/response")
		}
	}()

	// Wait for signal or error
	select {
	case sig := <-sigChan:
		log.Info().Str("signal", sig.String()).Msg("Shutting down")
	case err := <-errChan:
		if err != nil {
			return fmt.Errorf("proxy error: %w", err)
		}
	}

	// Stop proxy
	if err := p.Stop(); err != nil {
		log.Error().Err(err).Msg("Error stopping proxy")
	}

	// Print stats
	requests, responses := p.Stats()
	fmt.Println()
	fmt.Printf("Session complete. %d requests, %d responses captured.\n", requests, responses)

	// Print discovered endpoints
	fmt.Println()
	fmt.Println("Discovered endpoints:")
	for endpoint, count := range p.Detector().GetEndpoints() {
		fmt.Printf("  %s (%d requests)\n", endpoint, count)
	}

	// Print detected agents
	agents := p.Detector().GetAgents()
	if len(agents) > 0 {
		fmt.Println()
		fmt.Println("Detected agents:")
		for _, agent := range agents {
			fmt.Printf("  %s", agent.AgentName)
			if agent.AgentVersion != "" {
				fmt.Printf(" v%s", agent.AgentVersion)
			}
			fmt.Println()
		}
	}

	return nil
}
