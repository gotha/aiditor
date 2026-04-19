// Package proxy provides MITM proxy functionality.
package proxy

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

// CAManager manages CA certificate generation and loading.
type CAManager struct {
	certPath string
	keyPath  string
	cert     *x509.Certificate
	key      *rsa.PrivateKey
}

// NewCAManager creates a new CA manager.
func NewCAManager(certPath, keyPath string) *CAManager {
	return &CAManager{
		certPath: certPath,
		keyPath:  keyPath,
	}
}

// Generate creates a new CA certificate and private key.
func (m *CAManager) Generate() error {
	// Generate private key
	key, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		return fmt.Errorf("generating private key: %w", err)
	}

	// Generate certificate template
	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return fmt.Errorf("generating serial number: %w", err)
	}

	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"Aiditor CA"},
			CommonName:   "Aiditor Root CA",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().AddDate(10, 0, 0), // 10 years
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            1,
	}

	// Create certificate
	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return fmt.Errorf("creating certificate: %w", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(m.certPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating CA directory: %w", err)
	}

	// Write certificate
	certFile, err := os.Create(m.certPath)
	if err != nil {
		return fmt.Errorf("creating cert file: %w", err)
	}
	defer certFile.Close()

	if err := pem.Encode(certFile, &pem.Block{Type: "CERTIFICATE", Bytes: certDER}); err != nil {
		return fmt.Errorf("encoding certificate: %w", err)
	}

	// Write private key
	keyFile, err := os.OpenFile(m.keyPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("creating key file: %w", err)
	}
	defer keyFile.Close()

	keyDER := x509.MarshalPKCS1PrivateKey(key)
	if err := pem.Encode(keyFile, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: keyDER}); err != nil {
		return fmt.Errorf("encoding private key: %w", err)
	}

	m.cert = template
	m.key = key

	return nil
}

// Load reads existing CA certificate and key from disk.
func (m *CAManager) Load() error {
	// Read certificate
	certPEM, err := os.ReadFile(m.certPath)
	if err != nil {
		return fmt.Errorf("reading certificate: %w", err)
	}

	certBlock, _ := pem.Decode(certPEM)
	if certBlock == nil {
		return fmt.Errorf("decoding certificate PEM")
	}

	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return fmt.Errorf("parsing certificate: %w", err)
	}

	// Read private key
	keyPEM, err := os.ReadFile(m.keyPath)
	if err != nil {
		return fmt.Errorf("reading private key: %w", err)
	}

	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		return fmt.Errorf("decoding private key PEM")
	}

	key, err := x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
	if err != nil {
		return fmt.Errorf("parsing private key: %w", err)
	}

	m.cert = cert
	m.key = key

	return nil
}

// Exists checks if CA files already exist.
func (m *CAManager) Exists() bool {
	_, certErr := os.Stat(m.certPath)
	_, keyErr := os.Stat(m.keyPath)
	return certErr == nil && keyErr == nil
}

// CertPath returns the certificate file path.
func (m *CAManager) CertPath() string {
	return m.certPath
}

// KeyPath returns the key file path.
func (m *CAManager) KeyPath() string {
	return m.keyPath
}

// Certificate returns the loaded certificate.
func (m *CAManager) Certificate() *x509.Certificate {
	return m.cert
}

// PrivateKey returns the loaded private key.
func (m *CAManager) PrivateKey() *rsa.PrivateKey {
	return m.key
}
