package emacs

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"generate/palette"
)

func TestStyleLisp(t *testing.T) {
	tests := []struct {
		name  string
		style style
		want  string
	}{
		{"empty", style{}, "nil"},
		{"colors", style{fg: fg, bg: bg}, "(:foreground ,fg :background ,bg)"},
		{
			"opaque style resets the attributes it doesn't set",
			syntaxStyle(fgContrast, bold),
			"(:foreground ,fg-contrast :weight bold :slant normal :underline nil)",
		},
		{
			"opaque style with an underline",
			syntaxStyle(literalColor, underline),
			"(:foreground ,literal :weight normal :slant normal :underline t)",
		},
		{"wavy underline", style{wave: red}, "(:underline (:style wave :color ,red))"},
		{
			"parent, box, and height",
			style{fg: fgMuted, box: border, inherit: "tab-line", height: 0.9},
			"(:inherit tab-line :foreground ,fg-muted :box (:line-width -1 :color ,border) :height 0.9)",
		},
		{
			"strikethrough and extend",
			style{bg: bgLine, attrs: []attr{strikethrough, extend}},
			"(:background ,bg-line :strike-through t :extend t)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.style.lisp(); got != tt.want {
				t.Errorf("lisp() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestRenderThemeRejectsBrokenThemes(t *testing.T) {
	tests := []struct {
		name   string
		style  style
		colors map[color]string
	}{
		{"color that is not in the palette", style{fg: literalColor}, map[color]string{fg: "#cbccd0"}},
		{"palette entry that is not a hex color", style{fg: fg}, map[color]string{fg: "white"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			broken := theme{name: "test", faces: map[string]style{"default": tt.style}, colors: tt.colors}
			if text, err := renderTheme(broken); err == nil {
				t.Errorf("renderTheme accepted the theme:\n%s", text)
			}
		})
	}
}

var (
	colorReference = regexp.MustCompile(`,([a-z-]+)`)
	colorBinding   = regexp.MustCompile(`\(([a-z-]+) "#[0-9a-f]{6}"\)`)
)

func uniqueMatches(pattern *regexp.Regexp, text string) []string {
	var found []string
	for _, match := range pattern.FindAllStringSubmatch(text, -1) {
		found = append(found, match[1])
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// Emacs only finds a theme if the file name and the three names in the file
// match. An unbound color fails when Emacs loads the file, and an unused one
// makes the byte compiler warn.
func TestGenerate(t *testing.T) {
	cfg, err := palette.Load(filepath.Join("..", "..", "palette"))
	if err != nil {
		t.Fatal(err)
	}
	outputDir := t.TempDir()
	if err := Generate(cfg, outputDir); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatal(err)
	}
	plainAndVariants := 1 + len(cfg.Variants)
	if want := 2 * plainAndVariants; len(entries) != want {
		t.Fatalf("Generate wrote %d files, want %d", len(entries), want)
	}

	for _, entry := range entries {
		t.Run(entry.Name(), func(t *testing.T) {
			name, isTheme := strings.CutSuffix(entry.Name(), "-theme.el")
			if !isTheme {
				t.Fatal("the file name does not end with -theme.el")
			}
			data, err := os.ReadFile(filepath.Join(outputDir, entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			text := string(data)

			for _, form := range []string{
				";;; " + name + "-theme.el --- ",
				"(deftheme " + name + "\n",
				"(custom-theme-set-faces\n   '" + name + "\n",
				"(provide-theme '" + name + ")\n",
				";;; " + name + "-theme.el ends here\n",
			} {
				if !strings.Contains(text, form) {
					t.Errorf("the file does not contain %q", form)
				}
			}

			// A plain count is enough: strings and comments in a theme file
			// contain no parentheses.
			if open, closed := strings.Count(text, "("), strings.Count(text, ")"); open != closed {
				t.Errorf("%d opening and %d closing parentheses", open, closed)
			}

			used, bound := uniqueMatches(colorReference, text), uniqueMatches(colorBinding, text)
			if !slices.Equal(used, bound) {
				t.Errorf("the faces use the colors %v, but the file binds %v", used, bound)
			}
			if strings.HasSuffix(name, "-plain") && slices.Contains(bound, string(literalColor)) {
				t.Error("a plain theme uses the literal color")
			}
		})
	}
}
