# Monochromator for Helix

## Installation

Copy the files from [`themes`](./themes) into the `themes` folder of your Helix config:

- Linux and macOS: `~/.config/helix/themes`
- Windows: `%AppData%\helix\themes`

Then set the theme in your `config.toml`. The theme name is the file name without `.toml`, for example `monochromator-light` or `monochromator-dark-amber`.

```toml
theme = "monochromator-dark"

[editor]
# Needed if Helix doesn't detect your terminal's true color support
true-color = true
```

## Font

[Monochromator Mono](https://github.com/josiasbeem/monochromator-mono) is the matching code font. It's optional, since the theme works with any font.

Helix uses your terminal's font, so set **Monochromator Mono** in your terminal's settings.
