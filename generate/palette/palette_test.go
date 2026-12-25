package palette

import (
	"strings"
	"testing"
)

func validPalette() Palette {
	return Palette{
		BGLine:        "#1a1a1e",
		Blue:          "#02a9ff",
		FGPunctuation: "#94949b",
		FGStrong:      "#f4f4f5",
		Placeholder:   map[string]string{"blue": "#3aa7ef"},
		Interpolation: map[string]string{"blue": "#84bdeb"},
	}
}

func TestValidateCodeColors(t *testing.T) {
	tests := []struct {
		name    string
		change  func(dark, light *Palette)
		wantErr string
	}{
		{"complete", func(dark, light *Palette) {}, ""},
		{"missing punctuation", func(dark, light *Palette) { dark.FGPunctuation = "" }, `"dark" palette: fg_punctuation`},
		{"malformed punctuation", func(dark, light *Palette) { light.FGPunctuation = "94949b" }, `"light" palette: fg_punctuation`},
		{"missing strong text", func(dark, light *Palette) { light.FGStrong = "" }, `"light" palette: fg_strong`},
		{"missing accent", func(dark, light *Palette) { light.Blue = "" }, `"light" palette: blue`},
		{"missing placeholder", func(dark, light *Palette) { delete(dark.Placeholder, "blue") }, `"dark" palette: placeholder.blue`},
		{"missing interpolation", func(dark, light *Palette) { delete(light.Interpolation, "blue") }, `"light" palette: interpolation.blue`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dark, light := validPalette(), validPalette()
			tt.change(&dark, &light)
			cfg := Config{
				Palettes: map[string]Palette{"dark": dark, "light": light},
				Variants: []Variant{{Name: "default", Color: "blue"}},
			}
			err := cfg.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want no error", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Validate() = %v, want an error with %q", err, tt.wantErr)
			}
		})
	}
}
