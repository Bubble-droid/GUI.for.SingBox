//go:build linux

package theme

import (
	"math"
	"testing"
)

func TestPortalColor(t *testing.T) {
	tests := []struct {
		name     string
		channels []float64
		want     string
	}{
		{name: "valid", channels: []float64{0, 0.5, 1}, want: "#0080ff"},
		{name: "black", channels: []float64{0, 0, 0}, want: "#000000"},
		{name: "white", channels: []float64{1, 1, 1}, want: "#ffffff"},
		{name: "too few", channels: []float64{0.5, 0.5}},
		{name: "too many", channels: []float64{0.5, 0.5, 0.5, 0.5}},
		{name: "negative", channels: []float64{-0.1, 0.5, 0.5}},
		{name: "above one", channels: []float64{0.5, 1.1, 0.5}},
		{name: "nan", channels: []float64{0.5, math.NaN(), 0.5}},
		{name: "infinity", channels: []float64{0.5, math.Inf(1), 0.5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := portalColor(tt.channels); got != tt.want {
				t.Fatalf("portalColor(%v) = %q, want %q", tt.channels, got, tt.want)
			}
		})
	}
}
