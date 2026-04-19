package cmd

import (
	"fmt"
	"runtime"

	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"

	"github.com/gotha/aiditor/internal/proxy"
)

var generateCA bool

var caCmd = &cobra.Command{
	Use:   "ca",
	Short: "Manage CA certificate",
	Long:  "Commands for managing the aiditor CA certificate used for HTTPS interception.",
}

var caInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install CA certificate to system trust store",
	Long: `Install the aiditor CA certificate to your system's trust store.
This is required for HTTPS interception to work without certificate errors.

Use --generate to create a new CA certificate if one doesn't exist.`,
	RunE: runCAInstall,
}

var caShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show CA certificate information",
	RunE:  runCAShow,
}

func init() {
	rootCmd.AddCommand(caCmd)
	caCmd.AddCommand(caInstallCmd)
	caCmd.AddCommand(caShowCmd)

	caInstallCmd.Flags().BoolVar(&generateCA, "generate", false, "generate new CA certificate if missing")
}

func runCAInstall(cmd *cobra.Command, args []string) error {
	cfg := GetConfig()
	ca := proxy.NewCAManager(cfg.CA.CertPath, cfg.CA.KeyPath)

	// Check if CA exists
	if !ca.Exists() {
		if !generateCA {
			return fmt.Errorf("CA certificate not found at %s\nUse --generate to create one", cfg.CA.CertPath)
		}

		log.Info().Msg("Generating new CA certificate...")
		if err := ca.Generate(); err != nil {
			return fmt.Errorf("generating CA: %w", err)
		}
		log.Info().Str("cert", cfg.CA.CertPath).Msg("CA certificate generated")
	} else {
		if err := ca.Load(); err != nil {
			return fmt.Errorf("loading CA: %w", err)
		}
		log.Info().Str("cert", cfg.CA.CertPath).Msg("CA certificate found")
	}

	// Print installation instructions
	fmt.Println()
	fmt.Println("CA Certificate:", cfg.CA.CertPath)
	fmt.Println()
	fmt.Println("To install the CA certificate:")
	fmt.Println()

	switch runtime.GOOS {
	case "darwin":
		fmt.Println("  macOS:")
		fmt.Printf("    sudo security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain %s\n", cfg.CA.CertPath)
		fmt.Println()
		fmt.Println("  Or double-click the certificate in Finder and add to System keychain, then trust it.")
	case "linux":
		fmt.Println("  Ubuntu/Debian:")
		fmt.Printf("    sudo cp %s /usr/local/share/ca-certificates/aiditor.crt\n", cfg.CA.CertPath)
		fmt.Println("    sudo update-ca-certificates")
		fmt.Println()
		fmt.Println("  RHEL/CentOS:")
		fmt.Printf("    sudo cp %s /etc/pki/ca-trust/source/anchors/\n", cfg.CA.CertPath)
		fmt.Println("    sudo update-ca-trust")
	default:
		fmt.Println("  Please manually install the CA certificate to your system trust store.")
	}

	fmt.Println()
	fmt.Println("For browsers, you may also need to import the certificate in browser settings.")
	fmt.Println()
	fmt.Println("⚠️  WARNING: This CA certificate enables HTTPS interception.")
	fmt.Println("   Only install it if you trust this tool and understand the implications.")

	return nil
}

func runCAShow(cmd *cobra.Command, args []string) error {
	cfg := GetConfig()
	ca := proxy.NewCAManager(cfg.CA.CertPath, cfg.CA.KeyPath)

	if !ca.Exists() {
		fmt.Println("CA certificate not found.")
		fmt.Printf("Path: %s\n", cfg.CA.CertPath)
		fmt.Println()
		fmt.Println("Run 'aiditor ca install --generate' to create one.")
		return nil
	}

	if err := ca.Load(); err != nil {
		return fmt.Errorf("loading CA: %w", err)
	}

	cert := ca.Certificate()
	fmt.Println("CA Certificate Information:")
	fmt.Println("  Subject:", cert.Subject.CommonName)
	fmt.Println("  Organization:", cert.Subject.Organization)
	fmt.Println("  Valid From:", cert.NotBefore.Format("2006-01-02"))
	fmt.Println("  Valid Until:", cert.NotAfter.Format("2006-01-02"))
	fmt.Println("  Serial Number:", cert.SerialNumber.String())
	fmt.Println()
	fmt.Println("Files:")
	fmt.Println("  Certificate:", cfg.CA.CertPath)
	fmt.Println("  Private Key:", cfg.CA.KeyPath)

	return nil
}
