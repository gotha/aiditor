// Package proxy provides MITM proxy functionality.
package proxy

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/elazarl/goproxy"
	"github.com/rs/zerolog/log"

	"github.com/gotha/aiditor/internal/fingerprint"
)

// Proxy is the MITM proxy server.
type Proxy struct {
	server   *http.Server
	proxy    *goproxy.ProxyHttpServer
	ca       *CAManager
	detector *fingerprint.Detector
	handlers []RequestHandler
	running  bool
	mu       sync.RWMutex

	// Stats
	requestCount  int64
	responseCount int64
}

// RequestHandler is called for each intercepted request/response.
type RequestHandler interface {
	HandleRequest(req *http.Request, fp *fingerprint.AgentFingerprint) error
	HandleResponse(resp *http.Response, req *http.Request, fp *fingerprint.AgentFingerprint) error
}

// Config holds proxy configuration.
type Config struct {
	Host           string
	Port           int
	CertPath       string
	KeyPath        string
	Verbose        bool
	FingerprintDir string
}

// New creates a new proxy server.
func New(cfg *Config, registry *fingerprint.Registry) (*Proxy, error) {
	// Load or generate CA
	ca := NewCAManager(cfg.CertPath, cfg.KeyPath)
	if !ca.Exists() {
		log.Info().Msg("Generating CA certificate...")
		if err := ca.Generate(); err != nil {
			return nil, fmt.Errorf("generating CA: %w", err)
		}
	} else {
		if err := ca.Load(); err != nil {
			return nil, fmt.Errorf("loading CA: %w", err)
		}
	}

	// Create goproxy instance
	proxy := goproxy.NewProxyHttpServer()
	proxy.Verbose = cfg.Verbose

	// Configure HTTPS interception with custom CA
	goproxy.GoproxyCa = tls.Certificate{
		Certificate: [][]byte{ca.cert.Raw},
		PrivateKey:  ca.key,
		Leaf:        ca.cert,
	}

	// Set MITM handler for all HTTPS connections
	proxy.OnRequest().HandleConnect(goproxy.AlwaysMitm)

	p := &Proxy{
		proxy:    proxy,
		ca:       ca,
		detector: fingerprint.NewDetector(registry),
		handlers: make([]RequestHandler, 0),
	}

	// Set up request/response handlers
	proxy.OnRequest().DoFunc(p.handleRequest)
	proxy.OnResponse().DoFunc(p.handleResponse)

	// Create HTTP server
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	p.server = &http.Server{
		Addr:         addr,
		Handler:      proxy,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return p, nil
}

// AddHandler adds a request/response handler.
func (p *Proxy) AddHandler(h RequestHandler) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.handlers = append(p.handlers, h)
}

// Start starts the proxy server.
func (p *Proxy) Start() error {
	p.mu.Lock()
	p.running = true
	p.mu.Unlock()

	log.Info().Str("addr", p.server.Addr).Msg("Starting proxy server")
	return p.server.ListenAndServe()
}

// Stop stops the proxy server.
func (p *Proxy) Stop() error {
	p.mu.Lock()
	p.running = false
	p.mu.Unlock()

	return p.server.Close()
}

// IsRunning returns true if the proxy is running.
func (p *Proxy) IsRunning() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.running
}

// Detector returns the agent detector.
func (p *Proxy) Detector() *fingerprint.Detector {
	return p.detector
}

// CA returns the CA manager.
func (p *Proxy) CA() *CAManager {
	return p.ca
}

// Stats returns proxy statistics.
func (p *Proxy) Stats() (requests, responses int64) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.requestCount, p.responseCount
}

func (p *Proxy) handleRequest(req *http.Request, ctx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
	// Detect agent
	fp := p.detector.Detect(req)

	p.mu.Lock()
	p.requestCount++
	p.mu.Unlock()

	log.Debug().
		Str("method", req.Method).
		Str("url", req.URL.String()).
		Str("agent", fp.AgentName).
		Msg("Request intercepted")

	// Call handlers
	p.mu.RLock()
	handlers := p.handlers
	p.mu.RUnlock()

	for _, h := range handlers {
		if err := h.HandleRequest(req, fp); err != nil {
			log.Error().Err(err).Msg("Handler error on request")
		}
	}

	// Store fingerprint in context for response handler
	ctx.UserData = fp

	return req, nil
}

func (p *Proxy) handleResponse(resp *http.Response, ctx *goproxy.ProxyCtx) *http.Response {
	if resp == nil {
		return nil
	}

	p.mu.Lock()
	p.responseCount++
	p.mu.Unlock()

	// Get fingerprint from context
	fp, _ := ctx.UserData.(*fingerprint.AgentFingerprint)

	log.Debug().
		Int("status", resp.StatusCode).
		Str("url", ctx.Req.URL.String()).
		Msg("Response intercepted")

	// Call handlers
	p.mu.RLock()
	handlers := p.handlers
	p.mu.RUnlock()

	for _, h := range handlers {
		if err := h.HandleResponse(resp, ctx.Req, fp); err != nil {
			log.Error().Err(err).Msg("Handler error on response")
		}
	}

	return resp
}
