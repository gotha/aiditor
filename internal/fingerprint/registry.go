// Package fingerprint provides agent detection and fingerprinting.
package fingerprint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"

	"gopkg.in/yaml.v3"
)

// Definition represents a fingerprint definition for an agent.
type Definition struct {
	Name            string            `yaml:"name"`
	VersionPattern  string            `yaml:"version_pattern"`
	Endpoints       []EndpointPattern `yaml:"endpoints"`
	Headers         []HeaderPattern   `yaml:"headers"`
	ModelExtraction ModelExtraction   `yaml:"model_extraction"`
	Priority        int               `yaml:"priority"`

	versionRegex *regexp.Regexp
}

// Compile compiles all patterns in the definition.
func (d *Definition) Compile() error {
	// Compile version pattern
	if d.VersionPattern != "" {
		r, err := regexp.Compile(d.VersionPattern)
		if err != nil {
			return fmt.Errorf("compiling version pattern: %w", err)
		}
		d.versionRegex = r
	}

	// Compile endpoint patterns
	for i := range d.Endpoints {
		if err := d.Endpoints[i].Compile(); err != nil {
			return fmt.Errorf("compiling endpoint pattern %d: %w", i, err)
		}
	}

	// Compile header patterns
	for i := range d.Headers {
		if err := d.Headers[i].Compile(); err != nil {
			return fmt.Errorf("compiling header pattern %d: %w", i, err)
		}
	}

	return nil
}

// ExtractVersion extracts version from a string using the version pattern.
func (d *Definition) ExtractVersion(s string) string {
	if d.versionRegex == nil {
		return ""
	}
	matches := d.versionRegex.FindStringSubmatch(s)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// Registry manages fingerprint definitions.
type Registry struct {
	definitions map[string]*Definition
	mu          sync.RWMutex
}

// NewRegistry creates a new fingerprint registry.
func NewRegistry() *Registry {
	return &Registry{
		definitions: make(map[string]*Definition),
	}
}

// LoadFromDirectory loads all fingerprint definitions from a directory.
func (r *Registry) LoadFromDirectory(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No fingerprints directory is OK
		}
		return fmt.Errorf("reading fingerprints directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if filepath.Ext(name) != ".yaml" && filepath.Ext(name) != ".yml" {
			continue
		}

		// Skip template file
		if name == "_template.yaml" || name == "_template.yml" {
			continue
		}

		path := filepath.Join(dir, name)
		if err := r.LoadFromFile(path); err != nil {
			return fmt.Errorf("loading %s: %w", name, err)
		}
	}

	return nil
}

// LoadFromFile loads a fingerprint definition from a YAML file.
func (r *Registry) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}

	var def Definition
	if err := yaml.Unmarshal(data, &def); err != nil {
		return fmt.Errorf("parsing YAML: %w", err)
	}

	if err := def.Compile(); err != nil {
		return fmt.Errorf("compiling patterns: %w", err)
	}

	r.mu.Lock()
	r.definitions[def.Name] = &def
	r.mu.Unlock()

	return nil
}

// Get returns a fingerprint definition by name.
func (r *Registry) Get(name string) (*Definition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	def, ok := r.definitions[name]
	return def, ok
}

// List returns all fingerprint definition names.
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.definitions))
	for name := range r.definitions {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// All returns all fingerprint definitions sorted by priority (highest first).
func (r *Registry) All() []*Definition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	defs := make([]*Definition, 0, len(r.definitions))
	for _, def := range r.definitions {
		defs = append(defs, def)
	}

	sort.Slice(defs, func(i, j int) bool {
		return defs[i].Priority > defs[j].Priority
	})

	return defs
}

// Count returns the number of loaded definitions.
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.definitions)
}
