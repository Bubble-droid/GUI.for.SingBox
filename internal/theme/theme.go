// Package theme reads the desktop accent color and reports changes.
package theme

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	dynamicColorsEvent   = "dynamicColorsChanged"
	pollInterval         = 5 * time.Second
	secondaryShadeFactor = 0.7
)

// Colors is the primary/secondary palette derived from the desktop accent.
type Colors struct {
	Primary   string `json:"primary"`
	Secondary string `json:"secondary"`
}

// GetColors returns the desktop accent palette. Unsupported desktops or
// missing accent colors yield empty strings so the frontend can fall back.
func GetColors() Colors {
	return colorsFromAccent(accentColor())
}

// StartWatch emits dynamicColorsChanged when the desktop accent color changes.
func StartWatch(ctx context.Context) {
	watchColors(ctx, func(colors Colors) {
		runtime.EventsEmit(ctx, dynamicColorsEvent, colors)
	})
}

func pollColors(ctx context.Context, onChange func(Colors)) {
	go func() {
		current := colorsFromAccent(accentColor())
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				next := colorsFromAccent(accentColor())
				if next == current {
					continue
				}
				current = next
				onChange(next)
			}
		}
	}()
}

func colorsFromAccent(accent string) Colors {
	accent = strings.ToLower(strings.TrimSpace(accent))
	if len(accent) != 7 || accent[0] != '#' {
		return Colors{}
	}
	value, err := strconv.ParseUint(accent[1:], 16, 32)
	if err != nil {
		return Colors{}
	}

	shade := func(channel uint8) uint8 {
		return uint8(math.Round(float64(channel) * secondaryShadeFactor))
	}
	return Colors{
		Primary: accent,
		Secondary: hexColor(
			shade(uint8(value>>16)),
			shade(uint8(value>>8)),
			shade(uint8(value)),
		),
	}
}

func hexColor(r, g, b uint8) string {
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}
