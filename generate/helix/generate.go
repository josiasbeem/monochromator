// Package helix generates the Helix theme files from the palette.
package helix

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"generate/palette"
)

type color string

const (
	accent        color = "accent"
	bg            color = "bg"
	bgLine        color = "bg_line"
	bgSecondary   color = "bg_secondary"
	bgSelection   color = "bg_selection"
	blue          color = "blue"
	border        color = "border"
	fgFaint       color = "fg_faint"
	fg            color = "fg"
	fgContrast    color = "fg_contrast"
	fgMuted       color = "fg_muted"
	fgPunctuation color = "fg_punctuation"
	fgStrong      color = "fg_strong"
	green         color = "green"
	inlayHint     color = "inlay_hint"
	inlayText     color = "inlay_hint_text"
	literal       color = "literal"
	orange        color = "orange"
	placeholder   color = "placeholder"
	red           color = "red"
	selection     color = "selection"
)

type modifier string

const (
	bold       modifier = "bold"
	crossedOut modifier = "crossed_out"
	italic     modifier = "italic"
)

type underlineStyle string

const (
	curl underlineStyle = "curl"
	line underlineStyle = "line"
)

type style struct {
	fg             color
	bg             color
	underline      underlineStyle
	underlineColor color
	modifiers      []modifier
}

func plainSyntax() map[string]style {
	return map[string]style{
		"comment": {fg: fgMuted, modifiers: []modifier{italic}},
		// Helix gives unused variables like "_" this scope. Without this
		// entry, they would look like comments.
		"comment.unused": {fg: fg},
	}
}

// "punctuation.special" is left undefined: TypeScript uses it for entire
// class fields, and Helix applies its modifiers to every token inside.
func defaultSyntax() map[string]style {
	syntax := plainSyntax()
	maps.Copy(syntax, map[string]style{
		"attribute":                 {fg: fgPunctuation},
		"constant":                  {fg: fg},
		"constant.builtin":          {fg: literal},
		"constant.character":        {fg: literal},
		"constant.character.escape": {fg: placeholder, modifiers: []modifier{bold}},
		"constant.numeric":          {fg: literal},
		"constructor":               {fg: fgContrast, modifiers: []modifier{italic}},
		"function":                  {fg: fgContrast, modifiers: []modifier{italic}},
		"keyword":                   {fg: fgStrong, modifiers: []modifier{bold}},
		"keyword.operator":          {fg: fgPunctuation},
		// Rust gives the "&" in reference types this scope. It's an operator,
		// so it isn't bold.
		"keyword.storage.modifier.ref": {fg: fgPunctuation},
		"label":                        {fg: fgStrong, modifiers: []modifier{bold}},
		"markup.bold":                  {fg: fgStrong, modifiers: []modifier{bold}},
		"markup.heading":               {fg: fgStrong, modifiers: []modifier{bold}},
		"markup.heading.marker":        {fg: fgPunctuation},
		"markup.italic":                {fg: fg, modifiers: []modifier{italic}},
		"markup.link.url":              {underline: line},
		"markup.list":                  {fg: fgPunctuation},
		"markup.quote":                 {fg: fgMuted, modifiers: []modifier{italic}},
		"markup.raw":                   {fg: literal},
		// Code blocks contain other languages, so their base is the text color.
		"markup.raw.block":      {fg: fg},
		"markup.strikethrough":  {modifiers: []modifier{crossedOut}},
		"namespace":             {fg: fg},
		"operator":              {fg: fgPunctuation},
		"punctuation":           {fg: fgPunctuation},
		"string":                {fg: literal},
		"string.special.symbol": {fg: fg},
		"tag":                   {fg: fgStrong, modifiers: []modifier{bold}},
		"type":                  {fg: fgStrong, underline: line},
		"variable":              {fg: fg},
		"variable.builtin":      {fg: fgPunctuation},
	})
	return syntax
}

// "special" is left undefined because the pickers also use it for the
// matched characters. The fg of "ui.background" and "ui.popup" sets the
// color of the picker and popup borders.
func buildUI(jumpLabel color) map[string]style {
	return map[string]style{
		"diagnostic.deprecated":    {modifiers: []modifier{crossedOut}},
		"diagnostic.error":         {underline: curl, underlineColor: red},
		"diagnostic.hint":          {underline: curl, underlineColor: fgMuted},
		"diagnostic.info":          {underline: curl, underlineColor: blue},
		"diagnostic.warning":       {underline: curl, underlineColor: orange},
		"diff.delta":               {fg: orange},
		"diff.delta.moved":         {fg: green},
		"diff.minus":               {fg: red},
		"diff.plus":                {fg: green},
		"error":                    {fg: red},
		"hint":                     {fg: fgMuted},
		"info":                     {fg: blue},
		"ui.background":            {fg: border, bg: bg},
		"ui.bufferline":            {fg: fgMuted, bg: bgSecondary},
		"ui.bufferline.active":     {fg: fg, bg: bg},
		"ui.bufferline.background": {bg: bgSecondary},
		"ui.cursor":                {fg: bg, bg: fgMuted},
		"ui.cursor.match":          {bg: bgSelection},
		"ui.cursor.primary":        {fg: bg, bg: fg},
		"ui.cursorline.primary":    {bg: bgLine},
		"ui.help":                  {fg: fg, bg: bgSecondary},
		"ui.highlight":             {bg: bgSecondary},
		"ui.linenr":                {fg: fgMuted},
		"ui.linenr.selected":       {fg: fg},
		"ui.menu":                  {fg: fg, bg: bgSecondary},
		"ui.menu.scroll":           {fg: bgSelection, bg: bgSecondary},
		"ui.menu.selected":         {fg: fg, bg: bgSelection},
		"ui.popup":                 {fg: border, bg: bgSecondary},
		"ui.popup.info":            {fg: fg, bg: bgSecondary},
		"ui.selection":             {bg: selection},
		"ui.statusline":            {fg: fg, bg: bgSecondary},
		"ui.statusline.inactive":   {fg: fgMuted, bg: bgSecondary},
		"ui.text":                  {fg: fg},
		"ui.text.focus":            {fg: fg, bg: bgSelection},
		"ui.text.inactive":         {fg: fgMuted},
		"ui.virtual":               {fg: fgFaint},
		"ui.virtual.inlay-hint":    {fg: inlayText, bg: inlayHint},
		"ui.virtual.jump-label":    {fg: bg, bg: jumpLabel, modifiers: []modifier{bold}},
		"ui.virtual.ruler":         {bg: bgSecondary},
		"ui.window":                {fg: border},
		"warning":                  {fg: orange},
	}
}

// Helix has no alpha channel, so the generator blends the transparent
// VS Code colors with the background. 0x4d is about 30%. An empty
// accentName gives the colors of the plain theme.
func buildPalette(mode string, p palette.Palette, accentName string) (map[color]string, error) {
	colors := map[color]string{
		bg:          p.BG,
		bgLine:      p.BGLine,
		bgSecondary: p.BGSecondary,
		bgSelection: p.BGSelection,
		blue:        p.Blue,
		border:      p.Border,
		fg:          p.FG,
		fgContrast:  p.FGContrast,
		fgMuted:     p.FGMuted,
		green:       p.Green,
		orange:      p.Orange,
		red:         p.Red,
		selection:   p.BGSelection,
	}

	faintHex, err := blend(p.FGMuted, p.BG, palette.Pick[uint8](mode, 0x40, 0x50))
	if err != nil {
		return nil, fmt.Errorf("mixing faint color: %w", err)
	}
	colors[fgFaint] = faintHex

	// An inlay hint's box is the selection gray, as in VS Code. The text
	// sits on the box, so the box is the background it's blended with.
	inlayHex, err := blend(p.BGSelection, p.BG, palette.Pick[uint8](mode, 0x66, 0xbf))
	if err != nil {
		return nil, fmt.Errorf("mixing inlay hint color: %w", err)
	}
	colors[inlayHint] = inlayHex
	inlayTextHex, err := blend(p.FG, inlayHex, 0xbf)
	if err != nil {
		return nil, fmt.Errorf("mixing inlay hint text color: %w", err)
	}
	colors[inlayText] = palette.Pick(mode, p.FGMuted, inlayTextHex)

	if accentName != "" {
		accentHex, err := p.Color(accentName)
		if err != nil {
			return nil, fmt.Errorf("resolving accent: %w", err)
		}
		selectionHex, err := blend(accentHex, p.BG, 0x4d)
		if err != nil {
			return nil, fmt.Errorf("mixing selection color: %w", err)
		}
		colors[accent] = accentHex
		colors[fgPunctuation] = p.FGPunctuation
		colors[fgStrong] = p.FGStrong
		colors[literal] = p.Literal[accentName]
		colors[placeholder] = p.Placeholder[accentName]
		colors[selection] = selectionHex
	}

	return colors, nil
}

type rgb struct{ r, g, b uint8 }

func parseHex(hex string) (rgb, error) {
	if len(hex) != 7 || hex[0] != '#' {
		return rgb{}, fmt.Errorf("color %q does not have the form #rrggbb", hex)
	}
	v, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		return rgb{}, fmt.Errorf("color %q: %w", hex, err)
	}
	return rgb{r: uint8(v >> 16), g: uint8(v >> 8), b: uint8(v)}, nil
}

func blend(fore, back string, alpha uint8) (string, error) {
	f, err := parseHex(fore)
	if err != nil {
		return "", err
	}
	b, err := parseHex(back)
	if err != nil {
		return "", err
	}
	mix := func(f, b uint8) uint8 {
		return uint8((uint(f)*uint(alpha) + uint(b)*(0xff-uint(alpha)) + 0x7f) / 0xff)
	}
	return fmt.Sprintf("#%02x%02x%02x", mix(f.r, b.r), mix(f.g, b.g), mix(f.b, b.b)), nil
}

func (s style) toml() string {
	var fields []string
	if s.fg != "" {
		fields = append(fields, fmt.Sprintf("fg = %q", s.fg))
	}
	if s.bg != "" {
		fields = append(fields, fmt.Sprintf("bg = %q", s.bg))
	}
	if s.underline != "" {
		underline := fmt.Sprintf("style = %q", s.underline)
		if s.underlineColor != "" {
			underline = fmt.Sprintf("color = %q, %s", s.underlineColor, underline)
		}
		fields = append(fields, "underline = { "+underline+" }")
	}
	if len(s.modifiers) > 0 {
		quoted := make([]string, len(s.modifiers))
		for i, m := range s.modifiers {
			quoted[i] = strconv.Quote(string(m))
		}
		fields = append(fields, "modifiers = ["+strings.Join(quoted, ", ")+"]")
	}
	return "{ " + strings.Join(fields, ", ") + " }"
}

// The [palette] table must come last, since a TOML table holds every key
// that follows its header.
func renderTheme(styles map[string]style, colors map[color]string) (string, error) {
	for c, hex := range colors {
		if _, err := parseHex(hex); err != nil {
			return "", fmt.Errorf("palette entry %q: %w", c, err)
		}
	}

	var b strings.Builder
	for _, scope := range slices.Sorted(maps.Keys(styles)) {
		s := styles[scope]
		for _, c := range []color{s.fg, s.bg, s.underlineColor} {
			if _, ok := colors[c]; c != "" && !ok {
				return "", fmt.Errorf("scope %q: color %q is not in the palette", scope, c)
			}
		}
		fmt.Fprintf(&b, "%q = %s\n", scope, s.toml())
	}

	b.WriteString("\n[palette]\n")
	for _, c := range slices.Sorted(maps.Keys(colors)) {
		fmt.Fprintf(&b, "%s = %q\n", c, colors[c])
	}
	return b.String(), nil
}

func writeTheme(path string, styles map[string]style, colors map[color]string) error {
	text, err := renderTheme(styles, colors)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// Generate writes the Helix theme files for both modes into outputDir:
// one plain theme and one theme for each variant. The file name is the
// theme name, such as "monochromator-dark-amber".
func Generate(cfg *palette.Config, outputDir string) error {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("creating directory %s: %w", outputDir, err)
	}

	for _, mode := range []string{"dark", "light"} {
		p := cfg.Palettes[mode]

		colors, err := buildPalette(mode, p, "")
		if err != nil {
			return fmt.Errorf("building %s plain palette: %w", mode, err)
		}
		styles := buildUI(fgContrast)
		maps.Copy(styles, plainSyntax())
		plainPath := filepath.Join(outputDir, "monochromator-"+mode+"-plain.toml")
		if err := writeTheme(plainPath, styles, colors); err != nil {
			return fmt.Errorf("writing %s: %w", plainPath, err)
		}

		for _, v := range cfg.Variants {
			fileName := "monochromator-" + mode
			if v.Name != "default" {
				fileName += "-" + v.Name
			}

			colors, err := buildPalette(mode, p, v.Color)
			if err != nil {
				return fmt.Errorf("building %s palette: %w", fileName, err)
			}
			styles := buildUI(accent)
			maps.Copy(styles, defaultSyntax())
			path := filepath.Join(outputDir, fileName+".toml")
			if err := writeTheme(path, styles, colors); err != nil {
				return fmt.Errorf("writing %s: %w", path, err)
			}
		}
	}

	return nil
}
