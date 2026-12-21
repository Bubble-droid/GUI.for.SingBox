package bridge

import "github.com/Bubble-droid/GUI.for.SingBox/internal/theme"

// GetDynamicColors returns the accent palette for the Dynamic color option.
func (a *App) GetDynamicColors() DynamicColors {
	colors := theme.GetColors()
	return DynamicColors{
		Primary:   colors.Primary,
		Secondary: colors.Secondary,
	}
}
