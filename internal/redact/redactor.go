// Package redact provides credential redaction functionality.
package redact

import (
	"encoding/json"
	"regexp"
	"strings"
)

// Redactor redacts sensitive information from captures.
type Redactor struct {
	headerPatterns []*regexp.Regexp
	bodyPatterns   []*regexp.Regexp
	urlPatterns    []*regexp.Regexp
	placeholder    string
}

// DefaultRedactor creates a redactor with default patterns.
func DefaultRedactor() *Redactor {
	return &Redactor{
		headerPatterns: []*regexp.Regexp{
			regexp.MustCompile(`(?i)^authorization$`),
			regexp.MustCompile(`(?i)^x-api-key$`),
			regexp.MustCompile(`(?i)^api-key$`),
			regexp.MustCompile(`(?i)^x-auth-token$`),
			regexp.MustCompile(`(?i)^cookie$`),
			regexp.MustCompile(`(?i)^set-cookie$`),
			regexp.MustCompile(`(?i)^x-access-token$`),
			regexp.MustCompile(`(?i)^x-refresh-token$`),
		},
		bodyPatterns: []*regexp.Regexp{
			regexp.MustCompile(`"api_key"\s*:\s*"[^"]+"`),
			regexp.MustCompile(`"apiKey"\s*:\s*"[^"]+"`),
			regexp.MustCompile(`"secret"\s*:\s*"[^"]+"`),
			regexp.MustCompile(`"password"\s*:\s*"[^"]+"`),
			regexp.MustCompile(`"token"\s*:\s*"[^"]+"`),
			regexp.MustCompile(`"access_token"\s*:\s*"[^"]+"`),
			regexp.MustCompile(`"refresh_token"\s*:\s*"[^"]+"`),
			regexp.MustCompile(`sk-[a-zA-Z0-9]{20,}`),
			regexp.MustCompile(`sk-ant-[a-zA-Z0-9-]{20,}`),
		},
		urlPatterns: []*regexp.Regexp{
			regexp.MustCompile(`([?&])(key|token|api_key|apiKey|secret)=([^&]+)`),
		},
		placeholder: "[REDACTED]",
	}
}

// RedactHeaders redacts sensitive headers.
func (r *Redactor) RedactHeaders(headers map[string]string) map[string]string {
	result := make(map[string]string, len(headers))
	for k, v := range headers {
		redacted := false
		for _, pattern := range r.headerPatterns {
			if pattern.MatchString(k) {
				// Preserve header structure but redact value
				if strings.HasPrefix(strings.ToLower(v), "bearer ") {
					result[k] = "Bearer " + r.placeholder
				} else if strings.HasPrefix(strings.ToLower(v), "basic ") {
					result[k] = "Basic " + r.placeholder
				} else {
					result[k] = r.placeholder
				}
				redacted = true
				break
			}
		}
		if !redacted {
			result[k] = v
		}
	}
	return result
}

// RedactBody redacts sensitive data from request/response body.
func (r *Redactor) RedactBody(body []byte) []byte {
	if len(body) == 0 {
		return body
	}

	result := string(body)
	for _, pattern := range r.bodyPatterns {
		result = pattern.ReplaceAllStringFunc(result, func(match string) string {
			// Try to preserve JSON structure
			if strings.Contains(match, ":") {
				parts := strings.SplitN(match, ":", 2)
				return parts[0] + `: "` + r.placeholder + `"`
			}
			return r.placeholder
		})
	}
	return []byte(result)
}

// RedactURL redacts sensitive query parameters from URLs.
func (r *Redactor) RedactURL(url string) string {
	result := url
	for _, pattern := range r.urlPatterns {
		result = pattern.ReplaceAllString(result, "${1}${2}="+r.placeholder)
	}
	return result
}

// RedactJSON redacts sensitive fields from a JSON object.
func (r *Redactor) RedactJSON(data []byte) ([]byte, error) {
	var obj map[string]any
	if err := json.Unmarshal(data, &obj); err != nil {
		// Not valid JSON, use pattern-based redaction
		return r.RedactBody(data), nil
	}

	r.redactObject(obj)
	return json.Marshal(obj)
}

func (r *Redactor) redactObject(obj map[string]any) {
	sensitiveKeys := map[string]bool{
		"api_key": true, "apiKey": true, "api-key": true,
		"secret": true, "password": true, "token": true,
		"access_token": true, "refresh_token": true,
		"authorization": true, "auth": true,
	}

	for k, v := range obj {
		if sensitiveKeys[strings.ToLower(k)] {
			obj[k] = r.placeholder
			continue
		}

		switch val := v.(type) {
		case map[string]any:
			r.redactObject(val)
		case []any:
			for _, item := range val {
				if m, ok := item.(map[string]any); ok {
					r.redactObject(m)
				}
			}
		case string:
			// Check for inline API keys
			for _, pattern := range r.bodyPatterns {
				if pattern.MatchString(val) {
					obj[k] = r.placeholder
					break
				}
			}
		}
	}
}

// Placeholder returns the placeholder string used for redaction.
func (r *Redactor) Placeholder() string {
	return r.placeholder
}
