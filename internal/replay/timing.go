// Package replay provides session replay functionality.
package replay

import (
	"time"
)

// Timing controls replay timing.
type Timing struct {
	multiplier float64
}

// NewTiming creates a new timing controller.
func NewTiming(multiplier float64) *Timing {
	if multiplier <= 0 {
		multiplier = 1.0
	}
	return &Timing{
		multiplier: multiplier,
	}
}

// CalculateDelay calculates the delay between two timestamps.
func (t *Timing) CalculateDelay(prev, current time.Time) time.Duration {
	if prev.IsZero() {
		return 0
	}

	originalDelay := current.Sub(prev)
	if originalDelay <= 0 {
		return 0
	}

	// Apply multiplier (higher = faster replay)
	adjustedDelay := time.Duration(float64(originalDelay) / t.multiplier)

	// Cap at reasonable max to avoid very long waits
	maxDelay := 5 * time.Second
	if adjustedDelay > maxDelay {
		adjustedDelay = maxDelay
	}

	return adjustedDelay
}

// Multiplier returns the timing multiplier.
func (t *Timing) Multiplier() float64 {
	return t.multiplier
}

// SetMultiplier sets the timing multiplier.
func (t *Timing) SetMultiplier(m float64) {
	if m > 0 {
		t.multiplier = m
	}
}

// TimingPresets provides common timing configurations.
var TimingPresets = map[string]float64{
	"realtime": 1.0,
	"fast":     2.0,
	"faster":   5.0,
	"instant":  100.0,
}

// GetPreset returns a timing preset by name.
func GetPreset(name string) float64 {
	if m, ok := TimingPresets[name]; ok {
		return m
	}
	return 1.0
}
