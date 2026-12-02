package palette

import (
	"fmt"
	"strconv"
)

// RGB is a color without an alpha channel.
type RGB struct{ R, G, B uint8 }

// ParseHex parses a color in the form #rrggbb.
func ParseHex(hex string) (RGB, error) {
	if len(hex) != 7 || hex[0] != '#' {
		return RGB{}, fmt.Errorf("color %q does not have the form #rrggbb", hex)
	}
	v, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		return RGB{}, fmt.Errorf("color %q: %w", hex, err)
	}
	return RGB{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v)}, nil
}

// Blend composites fore over back with the opacity alpha and returns the
// resulting color as #rrggbb, for editors without an alpha channel. An
// alpha of 0x4d is about 30%.
func Blend(fore, back string, alpha uint8) (string, error) {
	f, err := ParseHex(fore)
	if err != nil {
		return "", err
	}
	b, err := ParseHex(back)
	if err != nil {
		return "", err
	}
	mix := func(f, b uint8) uint8 {
		return uint8((uint(f)*uint(alpha) + uint(b)*(0xff-uint(alpha)) + 0x7f) / 0xff)
	}
	return fmt.Sprintf("#%02x%02x%02x", mix(f.R, b.R), mix(f.G, b.G), mix(f.B, b.B)), nil
}
