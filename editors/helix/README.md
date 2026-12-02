# Monochromator for Helix

## Installation

Copy the theme files from [`themes`](./themes) into the `themes` directory of your Helix configuration:

- Linux and macOS: `~/.config/helix/themes`
- Windows: `%AppData%\helix\themes`

Then set the theme in your `config.toml`. Helix uses the file name as the theme name, for example `monochromator-light` or `monochromator-dark-amber`.

```toml
theme = "monochromator-dark"

[editor]
# This makes sure that Helix uses the theme if it does not detect the true color support of your terminal
true-color = true
```

## Font

[Monochromator Mono](https://github.com/josiasbeem/monochromator-mono) is the matching code font. You do not need it, because the theme works with every font.

Helix uses the font of your terminal. Set **Monochromator Mono** as the font in the settings of your terminal.
