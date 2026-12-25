// Package palette loads and validates the shared color palette from
// the palette/ directory.
package palette

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Palette is the full color set for one mode (dark or light). BGLine is
// the background of the cursor line. It has its own key because
// BGSecondary also colors the sidebar, and in dark mode that step is too
// strong for a line inside the code.
type Palette struct {
	BG          string `json:"bg"`
	BGSecondary string `json:"bg_secondary"`
	BGSelection string `json:"bg_selection"`
	BGElevated  string `json:"bg_elevated"`
	BGLine      string `json:"bg_line"`
	FG          string `json:"fg"`
	FGContrast  string `json:"fg_contrast"`
	FGMuted     string `json:"fg_muted"`
	Border      string `json:"border"`
	Red         string `json:"red"`
	Orange      string `json:"orange"`
	Yellow      string `json:"yellow"`
	Green       string `json:"green"`
	Cyan        string `json:"cyan"`
	Blue        string `json:"blue"`
	Magenta     string `json:"magenta"`

	FGPunctuation string `json:"fg_punctuation"`
	FGStrong      string `json:"fg_strong"`

	// Keyed by accent color name, such as "cyan".
	Placeholder map[string]string `json:"placeholder"`
	// Interpolation is 60% accent and 40% FG, mixed in OKLab.
	Interpolation map[string]string `json:"interpolation"`
}

// Variant is one accent-color variant of the theme.
type Variant struct {
	// Name is the lowercase variant name. The name "default" is special:
	// it produces the base theme without a name suffix.
	Name string `json:"name"`
	// Color is the name of a Palette accent color, such as "cyan".
	Color string `json:"color"`
}

// Color returns the hex value of the named accent color. Valid names
// are red, orange, yellow, green, cyan, blue, and magenta.
func (p Palette) Color(name string) (string, error) {
	switch name {
	case "red":
		return p.Red, nil
	case "orange":
		return p.Orange, nil
	case "yellow":
		return p.Yellow, nil
	case "green":
		return p.Green, nil
	case "cyan":
		return p.Cyan, nil
	case "blue":
		return p.Blue, nil
	case "magenta":
		return p.Magenta, nil
	default:
		return "", fmt.Errorf("unknown color %q", name)
	}
}

// Config is the parsed content of the palette directory.
type Config struct {
	// Palettes maps a mode ("dark" or "light") to its color set.
	Palettes map[string]Palette
	Variants []Variant
}

// Validate checks that both mode palettes exist and have a line
// background and the colors for code, that a "default" variant exists,
// and that each variant has a name and a known color.
func (c *Config) Validate() error {
	for _, mode := range []string{"dark", "light"} {
		p, ok := c.Palettes[mode]
		if !ok {
			return fmt.Errorf("missing %q palette", mode)
		}
		if p.BGLine == "" {
			return fmt.Errorf("%q palette has no bg_line", mode)
		}
		if _, err := ParseHex(p.FGPunctuation); err != nil {
			return fmt.Errorf("%q palette: fg_punctuation: %w", mode, err)
		}
		if _, err := ParseHex(p.FGStrong); err != nil {
			return fmt.Errorf("%q palette: fg_strong: %w", mode, err)
		}
	}

	if len(c.Variants) == 0 {
		return fmt.Errorf("no variants defined")
	}

	hasDefault := false
	for i, v := range c.Variants {
		if v.Name == "" {
			return fmt.Errorf("variant %d has empty name", i)
		}
		if v.Name == "default" {
			hasDefault = true
		}
		for _, mode := range []string{"dark", "light"} {
			accent, err := c.Palettes[mode].Color(v.Color)
			if err != nil {
				return fmt.Errorf("variant %q: %w", v.Name, err)
			}
			if _, err := ParseHex(accent); err != nil {
				return fmt.Errorf("%q palette: %s: %w", mode, v.Color, err)
			}
			if _, err := ParseHex(c.Palettes[mode].Placeholder[v.Color]); err != nil {
				return fmt.Errorf("%q palette: placeholder.%s: %w", mode, v.Color, err)
			}
			if _, err := ParseHex(c.Palettes[mode].Interpolation[v.Color]); err != nil {
				return fmt.Errorf("%q palette: interpolation.%s: %w", mode, v.Color, err)
			}
		}
	}

	if !hasDefault {
		return fmt.Errorf("missing \"default\" variant")
	}

	return nil
}

// Load reads base.json and variants.json from paletteDir and
// validates the combined config.
func Load(paletteDir string) (*Config, error) {
	baseData, err := os.ReadFile(filepath.Join(paletteDir, "base.json"))
	if err != nil {
		return nil, fmt.Errorf("loading base palette: %w", err)
	}
	var palettes map[string]Palette
	if err := json.Unmarshal(baseData, &palettes); err != nil {
		return nil, fmt.Errorf("parsing base palette: %w", err)
	}

	varData, err := os.ReadFile(filepath.Join(paletteDir, "variants.json"))
	if err != nil {
		return nil, fmt.Errorf("loading variants: %w", err)
	}
	var variants []Variant
	if err := json.Unmarshal(varData, &variants); err != nil {
		return nil, fmt.Errorf("parsing variants: %w", err)
	}

	cfg := &Config{Palettes: palettes, Variants: variants}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

// Pick returns dark if mode is "dark" and light for any other mode.
func Pick[T any](mode string, dark, light T) T {
	if mode == "dark" {
		return dark
	}
	return light
}
