# Changelog

All notable changes to the Monochromator color schemes for Neovim are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.3.0] - 2026-12-15

### Changed

- Lighter background and cursor line in the dark themes
- Softer literals in the dark themes
- Softer keywords and types, no longer pure white or pure black
- Punctuation, operators, and brackets now have more contrast than comments
- Escapes and placeholders are now bold instead of underlined
- Quieter inlay hints and indent guides in the dark themes
- More contrast for inlay hints in the light themes, for the text and for the box

## [0.2.0] - 2026-10-24

### Changed

- Darker accent colors in the light themes. Literals now have at least 6.8:1 contrast on the cursor line, and color-blind readers can tell them apart from comments
- The light Amethyst theme now uses the violet of the dark theme
- Brighter red in the dark themes (`#fe303a` -> `#ff4a4b`)
- Quieter cursor line in the dark themes (`#202024` -> `#161619`)
- More even blue tint in the grays, with the same lightness
- The repository is now on GitHub, so plugin managers clone `https://github.com/josiasbeem/monochromator`

## [0.1.0] - 2026-10-15

### Added

- First release

[0.3.0]: https://github.com/josiasbeem/monochromator/compare/neovim/v0.2.0...neovim/v0.3.0
[0.2.0]: https://github.com/josiasbeem/monochromator/compare/neovim/v0.1.0...neovim/v0.2.0
[0.1.0]: https://github.com/josiasbeem/monochromator/tree/neovim/v0.1.0
