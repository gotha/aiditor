// Package fingerprint provides agent detection and fingerprinting.
package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// AgentFingerprint represents a detected agent with full fingerprint information.
type AgentFingerprint struct {
	ID            string            `json:"id"`
	AgentName     string            `json:"agent_name"`
	AgentVersion  string            `json:"agent_version"`
	AgentMode     string            `json:"agent_mode"`
	Model         string            `json:"model"`
	ConfigHash    string            `json:"config_hash"`
	Endpoints     []string          `json:"endpoints"`
	FirstSeen     time.Time         `json:"first_seen"`
	RawIndicators map[string]string `json:"raw_indicators"`
}

// Detector detects coding agents from HTTP requests.
type Detector struct {
	registry  *Registry
	seen      map[string]*AgentFingerprint
	endpoints map[string]int // endpoint -> count
	mu        sync.RWMutex
}

// NewDetector creates a new agent detector.
func NewDetector(registry *Registry) *Detector {
	return &Detector{
		registry:  registry,
		seen:      make(map[string]*AgentFingerprint),
		endpoints: make(map[string]int),
	}
}

// Detect attempts to identify an agent from an HTTP request.
func (d *Detector) Detect(req *http.Request) *AgentFingerprint {
	host := req.Host
	if host == "" {
		host = req.URL.Host
	}

	// Track endpoint
	d.mu.Lock()
	d.endpoints[host]++
	d.mu.Unlock()

	// Try to match against known agents
	for _, def := range d.registry.All() {
		if fp := d.matchDefinition(def, req, host); fp != nil {
			return fp
		}
	}

	// Return unknown agent fingerprint
	return d.createUnknownFingerprint(req, host)
}

func (d *Detector) matchDefinition(def *Definition, req *http.Request, host string) *AgentFingerprint {
	// Check endpoint patterns
	endpointMatch := false
	for _, ep := range def.Endpoints {
		if ep.Match(host) {
			endpointMatch = true
			break
		}
	}

	// Check header patterns
	headerMatch := false
	matchedHeaders := make(map[string]string)

	for _, hp := range def.Headers {
		for name, values := range req.Header {
			if hp.MatchName(name) {
				for _, value := range values {
					if hp.MatchValue(value) {
						headerMatch = true
						matchedHeaders[name] = value
					}
				}
			}
		}
	}

	// Need at least endpoint or header match
	if !endpointMatch && !headerMatch {
		return nil
	}

	// Extract version from User-Agent or other headers
	version := ""
	if ua := req.Header.Get("User-Agent"); ua != "" {
		version = def.ExtractVersion(ua)
	}

	// Create fingerprint
	fp := &AgentFingerprint{
		AgentName:     def.Name,
		AgentVersion:  version,
		Endpoints:     []string{host},
		FirstSeen:     time.Now(),
		RawIndicators: matchedHeaders,
	}

	// Generate ID based on agent + version
	fp.ID = d.generateID(fp)
	fp.ConfigHash = d.generateConfigHash(matchedHeaders)

	// Check if we've seen this fingerprint before
	d.mu.Lock()
	if existing, ok := d.seen[fp.ID]; ok {
		// Update endpoints if new
		found := false
		for _, ep := range existing.Endpoints {
			if ep == host {
				found = true
				break
			}
		}
		if !found {
			existing.Endpoints = append(existing.Endpoints, host)
		}
		d.mu.Unlock()
		return existing
	}
	d.seen[fp.ID] = fp
	d.mu.Unlock()

	return fp
}

func (d *Detector) createUnknownFingerprint(req *http.Request, host string) *AgentFingerprint {
	indicators := make(map[string]string)
	if ua := req.Header.Get("User-Agent"); ua != "" {
		indicators["User-Agent"] = ua
	}

	fp := &AgentFingerprint{
		AgentName:     "unknown",
		Endpoints:     []string{host},
		FirstSeen:     time.Now(),
		RawIndicators: indicators,
	}
	fp.ID = d.generateID(fp)
	fp.ConfigHash = d.generateConfigHash(indicators)

	return fp
}

func (d *Detector) generateID(fp *AgentFingerprint) string {
	data := fp.AgentName + ":" + fp.AgentVersion
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:8])
}

func (d *Detector) generateConfigHash(indicators map[string]string) string {
	data, _ := json.Marshal(indicators)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:8])
}

// GetEndpoints returns all discovered endpoints with their hit counts.
func (d *Detector) GetEndpoints() map[string]int {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := make(map[string]int, len(d.endpoints))
	for k, v := range d.endpoints {
		result[k] = v
	}
	return result
}

// GetAgents returns all detected agents.
func (d *Detector) GetAgents() []*AgentFingerprint {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := make([]*AgentFingerprint, 0, len(d.seen))
	for _, fp := range d.seen {
		result = append(result, fp)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].AgentName < result[j].AgentName
	})

	return result
}

// SetModel updates the model for a fingerprint.
func (d *Detector) SetModel(fpID, model string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if fp, ok := d.seen[fpID]; ok {
		fp.Model = model
	}
}

// SetMode updates the mode for a fingerprint.
func (d *Detector) SetMode(fpID, mode string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if fp, ok := d.seen[fpID]; ok {
		fp.AgentMode = mode
	}
}

// FormatEndpoints returns a formatted string of discovered endpoints.
func (d *Detector) FormatEndpoints() string {
	endpoints := d.GetEndpoints()
	if len(endpoints) == 0 {
		return "No endpoints discovered"
	}

	var sb strings.Builder
	for ep, count := range endpoints {
		sb.WriteString("  ")
		sb.WriteString(ep)
		sb.WriteString(" (")
		sb.WriteString(fmt.Sprintf("%d", count))
		sb.WriteString(" requests)\n")
	}
	return sb.String()
}

// GetUnknownAgents returns fingerprints for unknown agents.
func (d *Detector) GetUnknownAgents() []*AgentFingerprint {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var unknown []*AgentFingerprint
	for _, fp := range d.seen {
		if fp.AgentName == "unknown" {
			unknown = append(unknown, fp)
		}
	}
	return unknown
}

// GenerateFingerprintYAML generates a YAML fingerprint template from an unknown agent.
func GenerateFingerprintYAML(fp *AgentFingerprint) string {
	var sb strings.Builder
	sb.WriteString("# Auto-generated fingerprint from captured traffic\n")
	sb.WriteString("name: unknown_agent\n")
	sb.WriteString("version_pattern: \"\"\n")
	sb.WriteString("priority: 50\n\n")
	sb.WriteString("endpoints:\n")
	for _, ep := range fp.Endpoints {
		sb.WriteString(fmt.Sprintf("  - pattern: \"%s\"\n", ep))
	}
	sb.WriteString("\nheaders:\n")
	for name, value := range fp.RawIndicators {
		sb.WriteString(fmt.Sprintf("  - name: \"%s\"\n", name))
		sb.WriteString(fmt.Sprintf("    pattern: \"%s\"\n", escapeRegex(value)))
	}
	sb.WriteString("\nmodel_extraction:\n")
	sb.WriteString("  location: body\n")
	sb.WriteString("  json_path: \"$.model\"\n")
	return sb.String()
}

func escapeRegex(s string) string {
	// Escape special regex characters
	special := []string{"\\", ".", "*", "+", "?", "|", "(", ")", "[", "]", "{", "}", "^", "$"}
	result := s
	for _, c := range special {
		result = strings.ReplaceAll(result, c, "\\"+c)
	}
	return result
}
