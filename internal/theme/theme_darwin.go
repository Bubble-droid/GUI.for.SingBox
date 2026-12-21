//go:build darwin

package theme

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
)

var macOSAccentColors = map[int]string{
	-1: "#989898", // Graphite
	0:  "#ff5257", // Red
	1:  "#f7821b", // Orange
	2:  "#ffc600", // Yellow
	3:  "#62ba46", // Green
	4:  "#007aff", // Blue
	5:  "#a550a7", // Purple
	6:  "#f74f9e", // Pink
}

func accentColor() string {
	cmd := exec.Command("/usr/bin/defaults", "read", "-g", "AppleAccentColor")
	out, err := cmd.Output()
	if err != nil {
		// An unset value is macOS's "Multicolor" choice, which falls back to
		// blue for apps without their own accent color.
		return macOSAccentColors[4]
	}

	index, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		return ""
	}
	if color, ok := macOSAccentColors[index]; ok {
		return color
	}
	return macOSAccentColors[4]
}

func watchColors(ctx context.Context, onChange func(Colors)) {
	pollColors(ctx, onChange)
}
