// Package fingerprint provides agent detection and fingerprinting.
package fingerprint

import (
	"regexp"
)

// EndpointPattern defines a pattern for matching endpoints.
type EndpointPattern struct {
	Pattern string `yaml:"pattern"`
	regex   *regexp.Regexp
}

// Compile compiles the endpoint pattern regex.
func (p *EndpointPattern) Compile() error {
	// Convert glob-style pattern to regex
	pattern := p.Pattern
	pattern = regexp.QuoteMeta(pattern)
	pattern = "^" + pattern + "$"
	pattern = regexp.MustCompile(`\\\*`).ReplaceAllString(pattern, ".*")

	r, err := regexp.Compile(pattern)
	if err != nil {
		return err
	}
	p.regex = r
	return nil
}

// Match checks if the given host matches this pattern.
func (p *EndpointPattern) Match(host string) bool {
	if p.regex == nil {
		return false
	}
	return p.regex.MatchString(host)
}

// HeaderPattern defines a pattern for matching HTTP headers.
type HeaderPattern struct {
	Name    string `yaml:"name"`
	Pattern string `yaml:"pattern"`
	regex   *regexp.Regexp
}

// Compile compiles the header pattern regex.
func (p *HeaderPattern) Compile() error {
	// Handle wildcard in header name
	namePattern := p.Name
	namePattern = regexp.QuoteMeta(namePattern)
	namePattern = regexp.MustCompile(`\\\*`).ReplaceAllString(namePattern, ".*")

	// Compile value pattern
	valuePattern := p.Pattern
	valuePattern = regexp.QuoteMeta(valuePattern)
	valuePattern = regexp.MustCompile(`\\\*`).ReplaceAllString(valuePattern, ".*")

	r, err := regexp.Compile(valuePattern)
	if err != nil {
		return err
	}
	p.regex = r

	// Store compiled name pattern
	p.Name = namePattern
	return nil
}

// MatchName checks if the given header name matches this pattern.
func (p *HeaderPattern) MatchName(name string) bool {
	matched, _ := regexp.MatchString("(?i)^"+p.Name+"$", name)
	return matched
}

// MatchValue checks if the given header value matches this pattern.
func (p *HeaderPattern) MatchValue(value string) bool {
	if p.regex == nil {
		return false
	}
	return p.regex.MatchString(value)
}

// ModelExtraction defines how to extract the model name from requests.
type ModelExtraction struct {
	Location string `yaml:"location"` // "body", "header", "query"
	JSONPath string `yaml:"json_path"` // e.g., "$.model"
	Header   string `yaml:"header"`    // header name if location is "header"
	Query    string `yaml:"query"`     // query param if location is "query"
}
