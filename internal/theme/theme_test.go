package theme

import "testing"

func TestColorsFromAccent(t *testing.T) {
	tests := []struct {
		name   string
		accent string
		want   Colors
	}{
		{
			name:   "normalizes case and whitespace",
			accent: " #007AFF ",
			want:   Colors{Primary: "#007aff", Secondary: "#0055b3"},
		},
		{
			name:   "shades each channel",
			accent: "#ff5257",
			want:   Colors{Primary: "#ff5257", Secondary: "#b3393d"},
		},
		{
			name:   "black stays black",
			accent: "#000000",
			want:   Colors{Primary: "#000000", Secondary: "#000000"},
		},
		{name: "empty", accent: ""},
		{name: "short", accent: "#fff"},
		{name: "missing hash", accent: "123456"},
		{name: "invalid digit", accent: "#12345g"},
		{name: "too long", accent: "#1234567"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := colorsFromAccent(tt.accent); got != tt.want {
				t.Fatalf("colorsFromAccent(%q) = %+v, want %+v", tt.accent, got, tt.want)
			}
		})
	}
}
