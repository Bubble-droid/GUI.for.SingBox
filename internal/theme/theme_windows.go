//go:build windows

package theme

import (
	"context"

	"golang.org/x/sys/windows/registry"
)

func accentColor() string {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\DWM`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()

	value, _, err := key.GetIntegerValue("AccentColor")
	if err != nil {
		return ""
	}

	// DWM stores AccentColor as an ABGR DWORD.
	return hexColor(uint8(value), uint8(value>>8), uint8(value>>16))
}

func watchColors(ctx context.Context, onChange func(Colors)) {
	pollColors(ctx, onChange)
}
