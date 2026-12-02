package palette

import "testing"

func TestBlend(t *testing.T) {
	tests := []struct {
		name  string
		fore  string
		back  string
		alpha uint8
		want  string
	}{
		{"alpha 0 gives the background", "#02a9ff", "#08080a", 0x00, "#08080a"},
		{"alpha 0xff gives the foreground", "#02a9ff", "#08080a", 0xff, "#02a9ff"},
		// This is the selection color of the dark default theme.
		{"30% of the accent on the dark background", "#02a9ff", "#08080a", 0x4d, "#063954"},
		{"uppercase digits", "#FFFFFF", "#000000", 0x80, "#808080"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Blend(tt.fore, tt.back, tt.alpha)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("Blend(%q, %q, %#x) = %q, want %q", tt.fore, tt.back, tt.alpha, got, tt.want)
			}
		})
	}
}

func TestBlendRejectsMalformedColors(t *testing.T) {
	for _, hex := range []string{"", "02a9ff", "#02a9f", "#02a9ffaa", "#zzzzzz"} {
		if _, err := Blend(hex, "#000000", 0x80); err == nil {
			t.Errorf("Blend accepted the foreground %q", hex)
		}
		if _, err := Blend("#000000", hex, 0x80); err == nil {
			t.Errorf("Blend accepted the background %q", hex)
		}
	}
}
