//go:build !linux && !windows && !darwin

package theme

import "context"

func accentColor() string {
	return ""
}

func watchColors(ctx context.Context, onChange func(Colors)) {}
