// Package emacs generates the Emacs theme files from the palette.
package emacs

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
	bg             color = "bg"
	bgLine         color = "bg-line"
	bgSecondary    color = "bg-secondary"
	bgSelection    color = "bg-selection"
	blue           color = "blue"
	border         color = "border"
	button         color = "button"
	buttonText     color = "button-text"
	cyan           color = "cyan"
	diffAdd        color = "diff-add"
	diffChange     color = "diff-change"
	diffDelete     color = "diff-delete"
	diffText       color = "diff-text"
	diffTextAdd    color = "diff-text-add"
	diffTextDelete color = "diff-text-delete"
	fg             color = "fg"
	fgContrast     color = "fg-contrast"
	fgFaint        color = "fg-faint"
	fgMuted        color = "fg-muted"
	fgPunctuation  color = "fg-punctuation"
	fgStrong       color = "fg-strong"
	green          color = "green"
	inlayHint      color = "inlay-hint"
	inlayText      color = "inlay-hint-text"
	literalColor   color = "literal"
	magenta        color = "magenta"
	markBlue       color = "mark-blue"
	markCyan       color = "mark-cyan"
	markGreen      color = "mark-green"
	markMagenta    color = "mark-magenta"
	markOrange     color = "mark-orange"
	markYellow     color = "mark-yellow"
	orange         color = "orange"
	placeholder    color = "placeholder"
	red            color = "red"
	reference      color = "reference"
	search         color = "search"
	selection      color = "selection"
	terminalBlack  color = "terminal-black"
	terminalWhite  color = "terminal-white"
	yellow         color = "yellow"
)

type attr string

const (
	bold          attr = "bold"
	extend        attr = "extend"
	italic        attr = "italic"
	strikethrough attr = "strikethrough"
	underline     attr = "underline"
)

// A theme replaces the whole default definition of a face. So an empty
// style clears a face, and inherit and height repeat the default font setup.
type style struct {
	fg      color
	bg      color
	wave    color
	box     color
	attrs   []attr
	inherit string
	height  float64
	opaque  bool
}

// Emacs merges the attributes of all faces on a character, so a function
// name in a bold heading would end up bold and italic. An opaque style
// also resets the attributes it doesn't set.
func syntaxStyle(fg color, attrs ...attr) style {
	return style{fg: fg, attrs: attrs, opaque: true}
}

var commentFaces = []string{
	"font-lock-comment-delimiter-face",
	"font-lock-comment-face",
	"font-lock-doc-face",
	"font-lock-doc-markup-face",
}

// Emacs has default colors for the syntax faces, so the plain variant has
// to reset them all to the text color. Only comments keep their style.
func plainSyntax() map[string]style {
	syntax := map[string]style{}
	for face := range defaultSyntax() {
		syntax[face] = syntaxStyle(fg)
	}
	for _, face := range commentFaces {
		syntax[face] = syntaxStyle(fgMuted, italic)
	}
	return syntax
}

func defaultSyntax() map[string]style {
	var (
		gray           = syntaxStyle(fgPunctuation)
		boldItalicGray = syntaxStyle(fgMuted, bold, italic)
		italicGray     = syntaxStyle(fgMuted, italic)
		text           = syntaxStyle(fg)
		boldText       = syntaxStyle(fgStrong, bold)
		italicText     = syntaxStyle(fgContrast, italic)
		underlineText  = syntaxStyle(fgStrong, underline)
		literal        = syntaxStyle(literalColor)
		boldLiteral    = syntaxStyle(placeholder, bold)
	)
	return map[string]style{
		"font-lock-bracket-face":           gray,
		"font-lock-builtin-face":           italicText,
		"font-lock-comment-delimiter-face": italicGray,
		"font-lock-comment-face":           italicGray,
		// Not a literal: modes also use this face for namespaces and constant names.
		"font-lock-constant-face":             text,
		"font-lock-delimiter-face":            gray,
		"font-lock-doc-face":                  italicGray,
		"font-lock-doc-markup-face":           boldItalicGray,
		"font-lock-escape-face":               boldLiteral,
		"font-lock-function-call-face":        italicText,
		"font-lock-function-name-face":        italicText,
		"font-lock-keyword-face":              boldText,
		"font-lock-misc-punctuation-face":     boldLiteral,
		"font-lock-negation-char-face":        gray,
		"font-lock-number-face":               literal,
		"font-lock-operator-face":             gray,
		"font-lock-preprocessor-face":         boldText,
		"font-lock-property-name-face":        text,
		"font-lock-property-use-face":         text,
		"font-lock-punctuation-face":          gray,
		"font-lock-regexp-face":               literal,
		"font-lock-regexp-grouping-backslash": boldLiteral,
		"font-lock-regexp-grouping-construct": boldLiteral,
		"font-lock-string-face":               literal,
		"font-lock-type-face":                 underlineText,
		"font-lock-variable-name-face":        text,
		"font-lock-variable-use-face":         text,
		"font-lock-warning-face":              syntaxStyle(orange),

		"bat-label-face":                      text,
		"c-annotation-face":                   gray,
		"cperl-array-face":                    text,
		"cperl-hash-face":                     text,
		"cperl-nonoverridable-face":           italicText,
		"css-property":                        text,
		"css-proprietary-property":            text,
		"css-selector":                        boldText,
		"elisp-shorthand-font-lock-face":      gray,
		"ld-script-location-counter":          text,
		"nxml-attribute-local-name":           text,
		"nxml-attribute-value":                literal,
		"nxml-attribute-value-delimiter":      literal,
		"nxml-cdata-section-content":          literal,
		"nxml-delimited-data":                 text,
		"nxml-delimiter":                      gray,
		"nxml-element-local-name":             boldText,
		"nxml-element-prefix":                 boldText,
		"nxml-name":                           text,
		"nxml-processing-instruction-content": text,
		"nxml-prolog-literal-content":         literal,
		"nxml-prolog-literal-delimiter":       literal,
		"nxml-ref":                            boldLiteral,
		"org-block":                           text,
		"org-checkbox":                        gray,
		"org-code":                            literal,
		"org-document-info":                   text,
		"org-document-title":                  boldText,
		"org-done":                            syntaxStyle(fgPunctuation, bold),
		"org-drawer":                          gray,
		"org-ellipsis":                        gray,
		"org-formula":                         gray,
		"org-headline-done":                   gray,
		"org-headline-todo":                   boldText,
		"org-latex-and-related":               text,
		"org-quote":                           italicGray,
		"org-special-keyword":                 gray,
		"org-table":                           text,
		"org-tag":                             gray,
		"org-todo":                            boldText,
		"org-verbatim":                        literal,
		"org-verse":                           italicGray,
		"outline-1":                           boldText,
		"outline-2":                           boldText,
		"outline-3":                           boldText,
		"outline-4":                           boldText,
		"outline-5":                           boldText,
		"outline-6":                           boldText,
		"outline-7":                           boldText,
		"outline-8":                           boldText,
		"perl-non-scalar-variable":            text,
		"sgml-namespace":                      text,
		"sh-escaped-newline":                  gray,
		"sh-heredoc":                          literal,
		"sh-quoted-exec":                      text,
		"tex-math":                            text,
		"texinfo-heading":                     boldText,
		"typescript-ts-jsx-attribute-face":    text,
		"typescript-ts-jsx-tag-face":          boldText,
	}
}

func buildUI() map[string]style {
	var (
		heading = style{fg: fgContrast, attrs: []attr{bold}}
		muted   = style{fg: fgMuted}
		plain   = style{fg: fg}
		strong  = style{fg: fgContrast}
	)
	return map[string]style{
		"ansi-color-black":                      {fg: terminalBlack, bg: terminalBlack},
		"ansi-color-blue":                       {fg: blue, bg: blue},
		"ansi-color-bright-black":               {fg: fgMuted, bg: fgMuted},
		"ansi-color-bright-blue":                {fg: blue, bg: blue},
		"ansi-color-bright-cyan":                {fg: cyan, bg: cyan},
		"ansi-color-bright-green":               {fg: green, bg: green},
		"ansi-color-bright-magenta":             {fg: magenta, bg: magenta},
		"ansi-color-bright-red":                 {fg: red, bg: red},
		"ansi-color-bright-white":               {fg: terminalWhite, bg: terminalWhite},
		"ansi-color-bright-yellow":              {fg: yellow, bg: yellow},
		"ansi-color-cyan":                       {fg: cyan, bg: cyan},
		"ansi-color-green":                      {fg: green, bg: green},
		"ansi-color-magenta":                    {fg: magenta, bg: magenta},
		"ansi-color-red":                        {fg: red, bg: red},
		"ansi-color-white":                      {fg: fgMuted, bg: fgMuted},
		"ansi-color-yellow":                     {fg: yellow, bg: yellow},
		"apropos-misc-button":                   {inherit: "button"},
		"blink-matching-paren-offscreen":        strong,
		"bookmark-face":                         muted,
		"breakpoint-disabled":                   muted,
		"breakpoint-enabled":                    {fg: red},
		"calendar-month-header":                 heading,
		"calendar-weekday-header":               muted,
		"calendar-weekend-header":               muted,
		"child-frame-border":                    {bg: border},
		"compilation-column-number":             muted,
		"compilation-info":                      strong,
		"compilation-line-number":               muted,
		"compilation-mode-line-exit":            {fg: green},
		"compilation-mode-line-fail":            {fg: red},
		"compilation-mode-line-run":             {fg: orange},
		"completion-preview-exact":              {fg: fg, attrs: []attr{underline}},
		"completions-common-part":               strong,
		"confusingly-reordered":                 {wave: red},
		"cua-global-mark":                       {fg: bg, bg: fg},
		"cua-rectangle":                         {bg: selection},
		"cua-rectangle-noselect":                {bg: bgSelection},
		"cursor":                                {bg: fg},
		"custom-button":                         {fg: buttonText, bg: button},
		"custom-button-mouse":                   {fg: bg, bg: fg},
		"custom-button-pressed":                 {fg: bg, bg: fgMuted},
		"custom-button-pressed-unraised":        {fg: fgMuted, attrs: []attr{underline}},
		"custom-changed":                        {fg: orange},
		"custom-comment":                        {bg: bgSecondary},
		"custom-comment-tag":                    muted,
		"custom-group-tag":                      {fg: fgContrast, attrs: []attr{bold}, inherit: "variable-pitch", height: 1.2},
		"custom-group-tag-1":                    {fg: fgContrast, attrs: []attr{bold}, inherit: "variable-pitch", height: 1.2},
		"custom-invalid":                        {fg: red},
		"custom-modified":                       {fg: orange},
		"custom-rogue":                          {fg: red},
		"custom-set":                            {fg: green},
		"custom-state":                          muted,
		"custom-themed":                         muted,
		"custom-variable-obsolete":              muted,
		"custom-variable-tag":                   heading,
		"default":                               {fg: fg, bg: bg},
		"diary":                                 strong,
		"diff-added":                            {bg: diffAdd, attrs: []attr{extend}},
		"diff-changed":                          {bg: diffChange, attrs: []attr{extend}},
		"diff-changed-unspecified":              {bg: bgSecondary, attrs: []attr{extend}},
		"diff-error":                            {fg: red},
		"diff-file-header":                      heading,
		"diff-function":                         plain,
		"diff-header":                           muted,
		"diff-hunk-header":                      muted,
		"diff-indicator-added":                  {fg: green, bg: diffAdd},
		"diff-indicator-changed":                {fg: orange, bg: diffChange},
		"diff-indicator-removed":                {fg: red, bg: diffDelete},
		"diff-refine-added":                     {bg: diffTextAdd},
		"diff-refine-changed":                   {bg: diffText},
		"diff-refine-removed":                   {bg: diffTextDelete},
		"diff-removed":                          {bg: diffDelete, attrs: []attr{extend}},
		"dired-broken-symlink":                  {fg: red},
		"dired-directory":                       strong,
		"dired-header":                          heading,
		"dired-mark":                            strong,
		"dired-marked":                          {fg: fgContrast, bg: bgSelection},
		"dired-perm-write":                      strong,
		"dired-symlink":                         {attrs: []attr{italic}},
		"edebug-disabled-breakpoint":            {bg: bgSecondary},
		"ediff-current-diff-A":                  {bg: diffDelete, attrs: []attr{extend}},
		"ediff-current-diff-Ancestor":           {bg: reference, attrs: []attr{extend}},
		"ediff-current-diff-B":                  {bg: diffAdd, attrs: []attr{extend}},
		"ediff-current-diff-C":                  {bg: diffChange, attrs: []attr{extend}},
		"ediff-even-diff-A":                     {bg: bgSecondary, attrs: []attr{extend}},
		"ediff-even-diff-Ancestor":              {bg: bgSecondary, attrs: []attr{extend}},
		"ediff-even-diff-B":                     {bg: bgSecondary, attrs: []attr{extend}},
		"ediff-even-diff-C":                     {bg: bgSecondary, attrs: []attr{extend}},
		"ediff-fine-diff-A":                     {bg: diffTextDelete},
		"ediff-fine-diff-Ancestor":              {bg: bgSelection},
		"ediff-fine-diff-B":                     {bg: diffTextAdd},
		"ediff-fine-diff-C":                     {bg: diffText},
		"ediff-odd-diff-A":                      {bg: bgSecondary, attrs: []attr{extend}},
		"ediff-odd-diff-Ancestor":               {bg: bgSecondary, attrs: []attr{extend}},
		"ediff-odd-diff-B":                      {bg: bgSecondary, attrs: []attr{extend}},
		"ediff-odd-diff-C":                      {bg: bgSecondary, attrs: []attr{extend}},
		"eglot-diagnostic-tag-deprecated-face":  {attrs: []attr{strikethrough}},
		"eglot-diagnostic-tag-unnecessary-face": {},
		"eglot-highlight-symbol-face":           {bg: reference},
		"eglot-inlay-hint-face":                 {fg: inlayText, bg: inlayHint, height: 0.8},
		"eglot-mode-line":                       {},
		"emoji-with-derivations":                {bg: bgSecondary, inherit: "emoji"},
		"error":                                 {fg: red},
		"ert-test-result-expected":              {bg: diffTextAdd},
		"ert-test-result-unexpected":            {bg: diffTextDelete},
		"escape-glyph":                          muted,
		"eshell-ls-archive":                     {fg: magenta},
		"eshell-ls-backup":                      muted,
		"eshell-ls-clutter":                     muted,
		"eshell-ls-directory":                   {fg: blue},
		"eshell-ls-executable":                  {fg: green},
		"eshell-ls-missing":                     {fg: red},
		"eshell-ls-product":                     muted,
		"eshell-ls-readonly":                    plain,
		"eshell-ls-special":                     {fg: yellow},
		"eshell-ls-symlink":                     {fg: cyan},
		"eshell-ls-unreadable":                  muted,
		"eshell-prompt":                         strong,
		"fill-column-indicator":                 {fg: bgSecondary},
		"flymake-error":                         {wave: red},
		"flymake-note":                          {wave: blue},
		"flymake-note-echo":                     {fg: blue},
		"flymake-note-echo-at-eol":              {fg: blue, inherit: "flymake-end-of-line-diagnostics-face"},
		"flymake-warning":                       {wave: orange},
		"flyspell-duplicate":                    {wave: orange},
		"flyspell-incorrect":                    {wave: red},
		"fringe":                                {fg: fgMuted, bg: bg},
		"header-line":                           {fg: fg, bg: bgSecondary},
		"header-line-highlight":                 {bg: bgSelection},
		"help-key-binding":                      {fg: fg, bg: bg, box: fgMuted, inherit: "fixed-pitch"},
		"hexl-ascii-region":                     {bg: bgSelection},
		"hi-aquamarine":                         {bg: markCyan},
		"hi-blue":                               {bg: markBlue},
		"hi-blue-b":                             {fg: blue, attrs: []attr{bold}},
		"hi-green":                              {bg: markGreen},
		"hi-green-b":                            {fg: green, attrs: []attr{bold}},
		"hi-pink":                               {bg: markMagenta},
		"hi-red-b":                              {fg: red, attrs: []attr{bold}},
		"hi-salmon":                             {bg: markOrange},
		"hi-yellow":                             {bg: markYellow},
		"highlight":                             {bg: bgSelection},
		"highlight-changes":                     {fg: orange},
		"highlight-changes-delete":              {fg: red, attrs: []attr{underline}},
		"hl-line":                               {bg: bgLine, attrs: []attr{extend}},
		"holiday":                               {bg: bgSelection},
		"homoglyph":                             muted,
		"ibuffer-locked-buffer":                 muted,
		"icon-button":                           {fg: fg, bg: bgSecondary, box: border, inherit: "icon"},
		"ido-indicator":                         {fg: bg, bg: fg},
		"ido-only-match":                        {fg: green},
		"ido-subdir":                            strong,
		"ido-virtual":                           muted,
		"info-menu-star":                        muted,
		"info-node":                             {fg: fgContrast, attrs: []attr{bold, italic}},
		"info-title-1":                          {fg: fgContrast, attrs: []attr{bold}, inherit: "info-title-2", height: 1.2},
		"info-title-2":                          {fg: fgContrast, attrs: []attr{bold}, inherit: "info-title-3", height: 1.2},
		"isearch":                               {bg: bgSelection, box: fgMuted},
		"isearch-fail":                          {fg: red},
		"isearch-group-1":                       {bg: bgSelection},
		"isearch-group-2":                       {bg: border},
		"kmacro-menu-mark":                      strong,
		"lazy-highlight":                        {bg: search},
		"line-number":                           {fg: fgMuted, bg: bg, inherit: "default"},
		"line-number-current-line":              {fg: fg, inherit: "line-number"},
		"line-number-major-tick":                {fg: fg, bg: bgSecondary, inherit: "line-number"},
		"line-number-minor-tick":                {bg: bgSecondary, inherit: "line-number"},
		"link":                                  {attrs: []attr{underline}},
		"link-visited":                          {fg: fgMuted, attrs: []attr{underline}},
		"log-edit-header":                       muted,
		"log-edit-summary":                      strong,
		"log-edit-unknown-header":               muted,
		"log-view-commit-body":                  plain,
		"log-view-file":                         heading,
		"log-view-message":                      heading,
		"makefile-makepp-perl":                  {bg: bgSecondary},
		"makefile-space":                        {bg: diffDelete},
		"match":                                 {bg: search},
		"minibuffer-prompt":                     strong,
		"mode-line":                             {fg: fg, bg: bgSecondary},
		"mode-line-highlight":                   {bg: bgSelection},
		"mode-line-inactive":                    {fg: fgMuted, bg: bgSecondary},
		"nobreak-hyphen":                        muted,
		"nobreak-space":                         {fg: fgMuted, attrs: []attr{underline}},
		"nxml-glyph":                            {fg: fg, bg: bgSecondary},
		"org-agenda-dimmed-todo-face":           muted,
		"org-agenda-done":                       muted,
		"org-agenda-restriction-lock":           {bg: bgSecondary},
		"org-agenda-structure":                  heading,
		"org-clock-overlay":                     {bg: bgSelection},
		"org-column":                            {bg: bgSecondary},
		"org-column-title":                      {bg: bgSecondary, attrs: []attr{bold, underline}},
		"org-date":                              {attrs: []attr{underline}},
		"org-date-selected":                     {fg: bg, bg: fgContrast},
		"org-dispatcher-highlight":              {fg: fgContrast, bg: bgSelection, attrs: []attr{bold}},
		"org-footnote":                          {attrs: []attr{underline}},
		"org-habit-alert-face":                  {bg: yellow},
		"org-habit-alert-future-face":           {bg: markYellow},
		"org-habit-clear-face":                  {bg: blue},
		"org-habit-clear-future-face":           {bg: markBlue},
		"org-habit-overdue-face":                {bg: red},
		"org-habit-overdue-future-face":         {bg: diffTextDelete},
		"org-habit-ready-face":                  {bg: green},
		"org-habit-ready-future-face":           {bg: diffTextAdd},
		"org-hide":                              {fg: bg},
		"org-mode-line-clock-overrun":           {fg: red, inherit: "mode-line"},
		"org-scheduled":                         plain,
		"org-scheduled-previously":              {fg: orange},
		"org-scheduled-today":                   strong,
		"org-sexp-date":                         plain,
		"org-table-header":                      {fg: fg, bg: bgSecondary},
		"org-time-grid":                         muted,
		"org-upcoming-deadline":                 {fg: orange},
		"package-help-section-name":             heading,
		"package-status-built-in":               muted,
		"package-status-held":                   plain,
		"package-status-incompat":               muted,
		"package-status-installed":              plain,
		"pulse-highlight-start-face":            {bg: bgSelection},
		"reb-match-0":                           {bg: bgSelection},
		"reb-match-1":                           {bg: markBlue},
		"reb-match-2":                           {bg: markGreen},
		"reb-match-3":                           {bg: markOrange},
		"region":                                {bg: selection, attrs: []attr{extend}},
		"rng-error":                             {wave: red},
		"scroll-bar":                            {fg: bgSelection, bg: bg},
		"secondary-selection":                   {bg: bgSelection, attrs: []attr{extend}},
		"separator-line":                        {bg: border, height: 0.1},
		"shadow":                                muted,
		"show-paren-match":                      {bg: bgSelection},
		"show-paren-match-expression":           {bg: reference},
		"show-paren-mismatch":                   {fg: red, bg: bgSelection},
		"smerge-base":                           {bg: diffChange, attrs: []attr{extend}},
		"smerge-lower":                          {bg: diffAdd, attrs: []attr{extend}},
		"smerge-markers":                        {fg: fgMuted, bg: bgSecondary, attrs: []attr{extend}},
		"smerge-refined-added":                  {bg: diffTextAdd},
		"smerge-refined-removed":                {bg: diffTextDelete},
		"smerge-upper":                          {bg: diffDelete, attrs: []attr{extend}},
		"success":                               {fg: green},
		"tab-bar":                               {fg: fgMuted, bg: bgSecondary, inherit: "variable-pitch"},
		"tab-bar-tab":                           {fg: fg, bg: bg, inherit: "tab-bar"},
		"tab-bar-tab-inactive":                  {inherit: "tab-bar"},
		"tab-line":                              {fg: fgMuted, bg: bgSecondary, inherit: "variable-pitch", height: 0.9},
		"tab-line-close-highlight":              {fg: red},
		"tab-line-highlight":                    {fg: fg, bg: bgSelection},
		"tab-line-tab":                          {inherit: "tab-line"},
		"tab-line-tab-current":                  {fg: fg, bg: bg, inherit: "tab-line-tab"},
		"tab-line-tab-inactive":                 {inherit: "tab-line-tab"},
		"tab-line-tab-inactive-alternate":       {inherit: "tab-line-tab-inactive"},
		"tab-line-tab-modified":                 {attrs: []attr{italic}},
		"textsec-suspicious":                    {wave: red},
		"tool-bar":                              {fg: fg, bg: bgSecondary},
		"tooltip":                               {fg: fg, bg: bgSecondary, inherit: "variable-pitch"},
		"trailing-whitespace":                   {bg: diffDelete},
		"transient-argument":                    heading,
		"transient-disabled-suffix":             {fg: red},
		"transient-enabled-suffix":              {fg: green},
		"transient-higher-level":                {box: border},
		"transient-key":                         strong,
		"transient-key-exit":                    strong,
		"transient-key-noop":                    muted,
		"transient-key-return":                  strong,
		"transient-key-stay":                    strong,
		"transient-mismatched-key":              {box: magenta},
		"transient-nonstandard-key":             {box: cyan},
		"transient-value":                       heading,
		"tty-menu-disabled-face":                {fg: fgMuted, bg: bgSecondary},
		"tty-menu-enabled-face":                 {fg: fg, bg: bgSecondary},
		"tty-menu-selected-face":                {fg: fg, bg: bgSelection},
		"vc-dir-directory":                      strong,
		"vc-dir-file":                           plain,
		"vc-dir-header":                         muted,
		"vc-dir-mark-indicator":                 strong,
		"vc-dir-status-edited":                  {fg: orange},
		"vc-dir-status-up-to-date":              muted,
		"vc-dir-status-warning":                 {fg: red},
		"vertical-border":                       {fg: bgSecondary},
		"warning":                               {fg: orange},
		"which-func":                            plain,
		"which-key-command-description-face":    plain,
		"which-key-group-description-face":      strong,
		"which-key-key-face":                    strong,
		"which-key-separator-face":              muted,
		"whitespace-big-indent":                 {bg: diffDelete},
		"whitespace-empty":                      {bg: diffChange},
		"whitespace-hspace":                     {fg: fgFaint},
		"whitespace-indentation":                {fg: fgFaint, bg: diffChange},
		"whitespace-line":                       {bg: diffChange},
		"whitespace-missing-newline-at-eof":     {bg: diffChange},
		"whitespace-newline":                    {fg: fgFaint},
		"whitespace-space":                      {fg: fgFaint},
		"whitespace-space-after-tab":            {fg: fgFaint, bg: diffChange},
		"whitespace-space-before-tab":           {fg: fgFaint, bg: diffChange},
		"whitespace-tab":                        {fg: fgFaint},
		"whitespace-trailing":                   {bg: diffDelete},
		"widget-button-pressed":                 muted,
		"widget-documentation":                  plain,
		"widget-field":                          {bg: bgSecondary},
		"widget-single-line-field":              {bg: bgSecondary},
		"window-divider":                        {fg: bgSecondary},
		"window-divider-first-pixel":            {fg: bgSecondary},
		"window-divider-last-pixel":             {fg: bgSecondary},
		"window-tool-bar-button":                {fg: fg, bg: bgSecondary, inherit: "tab-line"},
		"window-tool-bar-button-disabled":       {fg: fgMuted, bg: bgSecondary, inherit: "tab-line"},
		"window-tool-bar-button-hover":          {fg: fg, bg: bgSelection, inherit: "tab-line"},
		"woman-addition":                        {fg: orange},
		"woman-bold":                            heading,
		"woman-italic":                          {attrs: []attr{italic}},
		"woman-unknown":                         muted,
	}
}

// Emacs has no alpha channel, so translucent colors are blended with the
// background. An empty accentName gives the colors of the plain theme.
func buildPalette(mode string, p palette.Palette, accentName string) (map[color]string, error) {
	colors := map[color]string{
		bg:            p.BG,
		bgLine:        p.BGLine,
		bgSecondary:   p.BGSecondary,
		bgSelection:   p.BGSelection,
		blue:          p.Blue,
		border:        p.Border,
		button:        p.BGElevated,
		buttonText:    palette.Pick(mode, p.FG, "#ffffff"),
		cyan:          p.Cyan,
		fg:            p.FG,
		fgContrast:    p.FGContrast,
		fgMuted:       p.FGMuted,
		green:         p.Green,
		magenta:       p.Magenta,
		orange:        p.Orange,
		red:           p.Red,
		selection:     p.BGSelection,
		terminalBlack: palette.Pick(mode, p.BG, p.FG),
		terminalWhite: palette.Pick(mode, p.FG, "#ffffff"),
		yellow:        p.Yellow,
	}

	type mix struct {
		name  color
		fore  string
		alpha uint8
	}
	mixes := []mix{
		{diffAdd, p.Green, 0x26},
		{diffChange, p.Orange, 0x26},
		{diffDelete, p.Red, 0x26},
		{diffText, p.Orange, 0x4d},
		{diffTextAdd, p.Green, 0x4d},
		{diffTextDelete, p.Red, 0x4d},
		{fgFaint, p.FGMuted, 0x50},
		{inlayHint, p.BGSelection, palette.Pick[uint8](mode, 0x66, 0xbf)},
		{markBlue, p.Blue, 0x4d},
		{markCyan, p.Cyan, 0x4d},
		{markGreen, p.Green, 0x4d},
		{markMagenta, p.Magenta, 0x4d},
		{markOrange, p.Orange, 0x4d},
		{markYellow, p.Yellow, 0x4d},
		{reference, p.BGSelection, 0x80},
		{search, p.BGSelection, 0xbf},
	}
	if accentName != "" {
		accentHex, err := p.Color(accentName)
		if err != nil {
			return nil, fmt.Errorf("resolving accent: %w", err)
		}
		colors[fgPunctuation] = p.FGPunctuation
		colors[fgStrong] = p.FGStrong
		colors[literalColor] = p.Literal[accentName]
		colors[placeholder] = p.Placeholder[accentName]
		mixes = append(mixes, mix{selection, accentHex, 0x4d})
	}

	for _, m := range mixes {
		hex, err := palette.Blend(m.fore, p.BG, m.alpha)
		if err != nil {
			return nil, fmt.Errorf("mixing %s: %w", m.name, err)
		}
		colors[m.name] = hex
	}

	// The hint's text sits on its box, not on the editor background.
	inlayTextHex, err := palette.Blend(p.FG, colors[inlayHint], 0xbf)
	if err != nil {
		return nil, fmt.Errorf("mixing %s: %w", inlayText, err)
	}
	colors[inlayText] = palette.Pick(mode, p.FGMuted, inlayTextHex)
	return colors, nil
}

func (s style) has(a attr) bool {
	return slices.Contains(s.attrs, a)
}

// lisp returns the face's attribute list. Colors are palette variables, so
// the caller has to backquote the list.
func (s style) lisp() string {
	var fields []string
	if s.inherit != "" {
		fields = append(fields, ":inherit "+s.inherit)
	}
	if s.fg != "" {
		fields = append(fields, ":foreground ,"+string(s.fg))
	}
	if s.bg != "" {
		fields = append(fields, ":background ,"+string(s.bg))
	}

	switch {
	case s.has(bold):
		fields = append(fields, ":weight bold")
	case s.opaque:
		fields = append(fields, ":weight normal")
	}
	switch {
	case s.has(italic):
		fields = append(fields, ":slant italic")
	case s.opaque:
		fields = append(fields, ":slant normal")
	}
	switch {
	case s.wave != "":
		fields = append(fields, ":underline (:style wave :color ,"+string(s.wave)+")")
	case s.has(underline):
		fields = append(fields, ":underline t")
	case s.opaque:
		fields = append(fields, ":underline nil")
	}

	if s.has(strikethrough) {
		fields = append(fields, ":strike-through t")
	}
	if s.box != "" {
		fields = append(fields, ":box (:line-width -1 :color ,"+string(s.box)+")")
	}
	if s.height != 0 {
		fields = append(fields, ":height "+strconv.FormatFloat(s.height, 'g', -1, 64))
	}
	if s.has(extend) {
		fields = append(fields, ":extend t")
	}

	if len(fields) == 0 {
		return "nil"
	}
	return "(" + strings.Join(fields, " ") + ")"
}

type theme struct {
	name  string
	title string
	mode  string
	// Emacs toggles between the dark and light theme of a family.
	family string
	faces  map[string]style
	colors map[color]string
}

func renderTheme(t theme) (string, error) {
	for c, hex := range t.colors {
		if _, err := palette.ParseHex(hex); err != nil {
			return "", fmt.Errorf("palette entry %q: %w", c, err)
		}
	}

	for face, s := range t.faces {
		for _, c := range []color{s.fg, s.bg, s.wave, s.box} {
			if _, ok := t.colors[c]; c != "" && !ok {
				return "", fmt.Errorf("face %s: color %q is not in the palette", face, c)
			}
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, ";;; %s-theme.el --- %s theme  -*- lexical-binding: t; -*-\n\n", t.name, t.title)
	b.WriteString(";; URL: https://github.com/josiasbeem/monochromator\n")
	b.WriteString(";; SPDX-License-Identifier: MIT\n\n")
	b.WriteString(";;; Commentary:\n\n")
	b.WriteString(";; Generated from the palette in the Monochromator repository. Do not edit.\n\n")
	b.WriteString(";;; Code:\n\n")

	fmt.Fprintf(&b, "(deftheme %s\n", t.name)
	fmt.Fprintf(&b, "  \"%s, a distraction-free monochrome coding theme.\"\n", t.title)
	fmt.Fprintf(&b, "  :background-mode '%s\n", t.mode)
	b.WriteString("  :kind 'color-scheme\n")
	fmt.Fprintf(&b, "  :family '%s)\n\n", t.family)

	b.WriteString("(let (")
	for i, c := range slices.Sorted(maps.Keys(t.colors)) {
		if i > 0 {
			b.WriteString("\n      ")
		}
		fmt.Fprintf(&b, "(%s %q)", c, t.colors[c])
	}
	b.WriteString(")\n")
	fmt.Fprintf(&b, "  (custom-theme-set-faces\n   '%s", t.name)
	for _, face := range slices.Sorted(maps.Keys(t.faces)) {
		fmt.Fprintf(&b, "\n   `(%s ((t %s)))", face, t.faces[face].lisp())
	}
	b.WriteString("))\n\n")

	// Package managers copy this form into the autoloads, so load-theme finds
	// the themes without any setup.
	b.WriteString(";;;###autoload\n")
	b.WriteString("(when (and (boundp 'custom-theme-load-path) load-file-name)\n")
	b.WriteString("  (add-to-list 'custom-theme-load-path\n")
	b.WriteString("               (file-name-as-directory (file-name-directory load-file-name))))\n\n")
	fmt.Fprintf(&b, "(provide-theme '%s)\n\n", t.name)
	fmt.Fprintf(&b, ";;; %s-theme.el ends here\n", t.name)
	return b.String(), nil
}

func writeTheme(outputDir string, t theme) error {
	text, err := renderTheme(t)
	if err != nil {
		return err
	}
	// Emacs only finds a theme in a file named "<theme>-theme.el".
	return os.WriteFile(filepath.Join(outputDir, t.name+"-theme.el"), []byte(text), 0o644)
}

// Generate writes the theme files for both modes into outputDir: one plain
// theme and one per variant, named like "monochromator-dark-amber".
func Generate(cfg *palette.Config, outputDir string) error {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("creating directory %s: %w", outputDir, err)
	}

	for _, mode := range []string{"dark", "light"} {
		p := cfg.Palettes[mode]
		modeLabel := palette.Pick(mode, "Dark", "Light")

		colors, err := buildPalette(mode, p, "")
		if err != nil {
			return fmt.Errorf("building %s plain palette: %w", mode, err)
		}
		faces := buildUI()
		maps.Copy(faces, plainSyntax())
		plain := theme{
			name:   "monochromator-" + mode + "-plain",
			title:  "Monochromator " + modeLabel + " Plain",
			mode:   mode,
			family: "monochromator-plain",
			faces:  faces,
			colors: colors,
		}
		if err := writeTheme(outputDir, plain); err != nil {
			return fmt.Errorf("writing %s: %w", plain.name, err)
		}

		for _, v := range cfg.Variants {
			variant := theme{
				name:   "monochromator-" + mode,
				title:  "Monochromator " + modeLabel,
				mode:   mode,
				family: "monochromator",
			}
			if v.Name != "default" {
				variant.name += "-" + v.Name
				variant.title += " " + strings.ToUpper(v.Name[:1]) + v.Name[1:]
				variant.family += "-" + v.Name
			}

			variant.colors, err = buildPalette(mode, p, v.Color)
			if err != nil {
				return fmt.Errorf("building %s palette: %w", variant.name, err)
			}
			variant.faces = buildUI()
			maps.Copy(variant.faces, defaultSyntax())
			if err := writeTheme(outputDir, variant); err != nil {
				return fmt.Errorf("writing %s: %w", variant.name, err)
			}
		}
	}

	return nil
}
