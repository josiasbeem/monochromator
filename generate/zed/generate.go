// Package zed generates the Zed theme files from the palette.
package zed

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"generate/palette"
)

func plainSyntax(p palette.Palette) map[string]any {
	return map[string]any{
		"comment": map[string]any{"color": p.FGMuted, "font_style": "italic"},
	}
}

func defaultSyntax(p palette.Palette, accentName string) map[string]any {
	literal := p.Literal[accentName]
	syntax := plainSyntax(p)
	// Zed themes can't underline text, so types get the keyword color
	// without bold.
	maps.Copy(syntax, map[string]any{
		"attribute":             map[string]any{"color": p.FGPunctuation},
		"boolean":               map[string]any{"color": literal},
		"constant":              map[string]any{"color": p.FG},
		"constant.builtin":      map[string]any{"color": literal},
		"constructor":           map[string]any{"color": p.FGContrast, "font_style": "italic"},
		"emphasis":              map[string]any{"color": p.FG, "font_style": "italic"},
		"emphasis.strong":       map[string]any{"color": p.FGStrong, "font_weight": 700},
		"function":              map[string]any{"color": p.FGContrast, "font_style": "italic"},
		"function.decorator":    map[string]any{"color": p.FGPunctuation},
		"keyword":               map[string]any{"color": p.FGStrong, "font_weight": 700},
		"keyword.jsdoc":         map[string]any{"color": p.FGMuted, "font_style": "italic", "font_weight": 700},
		"keyword.operator":      map[string]any{"color": p.FGPunctuation},
		"lifetime":              map[string]any{"color": p.FGStrong},
		"number":                map[string]any{"color": literal},
		"operator":              map[string]any{"color": p.FGPunctuation},
		"property":              map[string]any{"color": p.FG},
		"punctuation":           map[string]any{"color": p.FGPunctuation},
		"selector":              map[string]any{"color": p.FGStrong, "font_weight": 700},
		"string":                map[string]any{"color": literal},
		"string.escape":         map[string]any{"color": p.Placeholder[accentName], "font_weight": 700},
		"string.special":        map[string]any{"color": literal},
		"string.special.symbol": map[string]any{"color": p.FG},
		"tag":                   map[string]any{"color": p.FGStrong, "font_weight": 700},
		"text.literal":          map[string]any{"color": literal},
		"title":                 map[string]any{"color": p.FGStrong, "font_weight": 700},
		"type":                  map[string]any{"color": p.FGStrong},
		"type.class.definition": map[string]any{"color": p.FG},
		"type.unit":             map[string]any{"color": literal},
		"variable":              map[string]any{"color": p.FG},
		"variable.special":      map[string]any{"color": p.FGPunctuation},
	})
	return syntax
}

// Color values with eight hex digits carry an alpha channel: the last
// two digits set the opacity ("4d" is about 30%).

func buildStyle(mode string, p palette.Palette, syntax map[string]any, accent, hover string) map[string]any {
	selection := p.BGSelection
	if accent != "" {
		selection = accent + "4d"
	}
	return map[string]any{
		"accents":                       []string{p.Blue, p.Magenta, p.Green, p.Cyan, p.Yellow}, // Zed draws the Git graph in these colors.
		"background":                    p.BG,
		"border":                        p.BGSecondary,
		"border.disabled":               p.BGSecondary,
		"border.focused":                p.Border,
		"border.selected":               p.Border,
		"border.transparent":            "#00000000",
		"border.variant":                "#00000000",
		"conflict":                      p.Orange,
		"created":                       p.Green,
		"deleted":                       p.Red,
		"drop_target.background":        p.BGSelection + "80",
		"editor.active_line.background": p.BGLine,
		"editor.active_line_number":     p.FG,
		"editor.active_wrap_guide":      p.FGMuted + "50",
		"editor.background":             p.BG,
		"editor.document_highlight.bracket_background": p.BGSelection,
		"editor.document_highlight.read_background":    p.BGSelection + "80",
		"editor.document_highlight.write_background":   p.Blue + "40",
		"editor.foreground":                            p.FG,
		"editor.gutter.background":                     p.BG,
		"editor.highlighted_line.background":           p.BGSecondary,
		"editor.indent_guide":                          palette.Pick(mode, p.FGMuted+"40", p.FGMuted+"50"),
		"editor.indent_guide_active":                   palette.Pick(mode, p.FGMuted+"73", p.FGMuted),
		"editor.invisible":                             p.FGMuted,
		"editor.line_number":                           p.FGMuted,
		"editor.subheader.background":                  p.BGSecondary,
		"editor.wrap_guide":                            p.FGMuted + "30",
		"element.active":                               p.BGSelection,
		"element.background":                           p.BGSelection,
		"element.disabled":                             p.BGSecondary,
		"element.hover":                                hover,
		"element.selected":                             p.BGSelection,
		"elevated_surface.background":                  p.BGSecondary,
		"ghost_element.active":                         p.BGSelection,
		"ghost_element.background":                     "#00000000",
		"ghost_element.disabled":                       p.BGSecondary,
		"ghost_element.hover":                          hover,
		"ghost_element.selected":                       p.BGSelection,
		"error":                                        p.Red,
		"hidden":                                       p.FGMuted,
		"hint":                                         p.FGMuted,
		"hint.background":                              p.BGSelection + "66",
		"icon":                                         p.FG,
		"icon.accent":                                  p.FG,
		"icon.disabled":                                p.FGMuted,
		"icon.muted":                                   p.FGMuted,
		"icon.placeholder":                             p.FGMuted,
		"ignored":                                      p.FGMuted,
		"info":                                         p.Blue,
		"info.background":                              p.BGSelection,
		"link_text.hover":                              p.Blue,
		"modified":                                     p.Orange,
		"panel.background":                             p.BGSecondary,
		"players": []any{
			map[string]any{"cursor": p.FG, "selection": selection, "background": p.FG},
			map[string]any{"cursor": p.Blue, "selection": p.Blue + "30", "background": p.Blue},
			map[string]any{"cursor": p.Red, "selection": p.Red + "30", "background": p.Red},
			map[string]any{"cursor": p.Green, "selection": p.Green + "30", "background": p.Green},
			map[string]any{"cursor": p.Yellow, "selection": p.Yellow + "30", "background": p.Yellow},
			map[string]any{"cursor": p.Cyan, "selection": p.Cyan + "30", "background": p.Cyan},
			map[string]any{"cursor": p.Magenta, "selection": p.Magenta + "30", "background": p.Magenta},
			map[string]any{"cursor": p.Orange, "selection": p.Orange + "30", "background": p.Orange},
		},
		"predictive":                        p.FGMuted,
		"renamed":                           p.Green,
		"scrollbar.thumb.active_background": palette.Pick(mode, p.BGElevated+"90", p.FGMuted+"70"),
		"scrollbar.thumb.background":        palette.Pick(mode, p.BGElevated+"43", p.BGSelection+"60"),
		"scrollbar.thumb.hover_background":  palette.Pick(mode, p.BGElevated+"70", p.FGMuted+"50"),
		"scrollbar.track.background":        "#00000000",
		"scrollbar.track.border":            p.BGSecondary,
		"search.match_background":           p.BGSelection,
		"status_bar.background":             p.BGSecondary,
		"success":                           p.Green,
		"surface.background":                p.BGSecondary,
		"syntax":                            syntax,
		"tab.active_background":             p.BG,
		"tab.inactive_background":           p.BGSecondary,
		"tab_bar.background":                p.BGSecondary,
		"terminal.ansi.black":               palette.Pick(mode, p.BG, p.FG),
		"terminal.ansi.blue":                p.Blue,
		"terminal.ansi.bright_black":        p.FGMuted,
		"terminal.ansi.bright_blue":         p.Blue,
		"terminal.ansi.bright_cyan":         p.Cyan,
		"terminal.ansi.bright_green":        p.Green,
		"terminal.ansi.bright_magenta":      p.Magenta,
		"terminal.ansi.bright_red":          p.Red,
		"terminal.ansi.bright_white":        palette.Pick(mode, p.FG, "#ffffff"),
		"terminal.ansi.bright_yellow":       p.Yellow,
		"terminal.ansi.cyan":                p.Cyan,
		"terminal.ansi.green":               p.Green,
		"terminal.ansi.magenta":             p.Magenta,
		"terminal.ansi.red":                 p.Red,
		"terminal.ansi.white":               p.FGMuted,
		"terminal.ansi.yellow":              p.Yellow,
		"terminal.background":               p.BG,
		"terminal.bright_foreground":        p.FGContrast,
		"terminal.dim_foreground":           p.FGMuted,
		"terminal.foreground":               p.FG,
		"text":                              p.FG,
		"text.accent":                       p.FGContrast,
		"text.disabled":                     p.FGMuted,
		"text.muted":                        p.FGMuted,
		"text.placeholder":                  p.FGMuted,
		"title_bar.background":              p.BGSecondary,
		"title_bar.inactive_background":     p.BGSecondary,
		"toolbar.background":                p.BGSecondary,
		"unreachable":                       p.FGMuted,
		"version_control.added":             p.Green,
		"version_control.deleted":           p.Red,
		"version_control.modified":          p.Orange,
		"warning":                           p.Orange,
	}
}

func buildThemeFamily(familyName string, theme map[string]any) map[string]any {
	return map[string]any{
		"$schema": "https://zed.dev/schema/themes/v0.2.0.json",
		"name":    familyName,
		"author":  "Josias Beem <josias@beem.at>",
		"themes":  []any{theme},
	}
}

func buildTheme(name, mode string, style map[string]any) map[string]any {
	return map[string]any{
		"name":       name,
		"appearance": mode,
		"style":      style,
	}
}

func writeJSON(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Generate writes the Zed theme files for both modes into outputDir:
// one plain theme and one theme family file for each variant.
func Generate(cfg *palette.Config, outputDir string) error {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("creating directory %s: %w", outputDir, err)
	}

	for _, mode := range []string{"dark", "light"} {
		p := cfg.Palettes[mode]
		modeLabel := palette.Pick(mode, "Dark", "Light")

		// Opaque, because Zed also draws the border of a hovered row in this color.
		hover, err := palette.Blend(p.BGSelection, p.BGSecondary, 0x80)
		if err != nil {
			return fmt.Errorf("mixing the hover color: %w", err)
		}

		if err := writeJSON(filepath.Join(outputDir, mode+"-plain.json"), buildThemeFamily(
			"Monochromator "+modeLabel+" Plain",
			buildTheme(
				"Monochromator "+modeLabel+" Plain",
				mode,
				buildStyle(mode, p, plainSyntax(p), "", hover),
			),
		)); err != nil {
			return fmt.Errorf("writing %s-plain.json: %w", mode, err)
		}

		for _, v := range cfg.Variants {
			accent, err := p.Color(v.Color)
			if err != nil {
				return fmt.Errorf("resolving accent for variant %q: %w", v.Name, err)
			}

			var themeName string
			if v.Name == "default" {
				themeName = "Monochromator " + modeLabel
			} else {
				label := strings.ToUpper(v.Name[:1]) + v.Name[1:]
				themeName = "Monochromator " + modeLabel + " " + label
			}

			if err := writeJSON(filepath.Join(outputDir, mode+"-"+v.Name+".json"), buildThemeFamily(
				themeName,
				buildTheme(
					themeName,
					mode,
					buildStyle(mode, p, defaultSyntax(p, v.Color), accent, hover),
				),
			)); err != nil {
				return fmt.Errorf("writing %s-%s.json: %w", mode, v.Name, err)
			}
		}
	}

	return nil
}
