# Monochromator for Neovim

## Installation

**You need the tree-sitter parsers for your languages.**

Neovim only ships parsers for a few languages, such as Lua and Markdown. Every other language falls back to the old syntax highlighting, which doesn't pick out functions, types, or punctuation. Without those, the color schemes can't show the structure of your code.

The parsers come from [nvim-treesitter](https://github.com/nvim-treesitter/nvim-treesitter), which needs the `tree-sitter` CLI and a C compiler.

This example `init.lua` uses `vim.pack`, the built-in plugin manager in Neovim 0.12 and later, to install the color schemes, nvim-treesitter, and the parsers:

```lua
-- The color schemes live in a subdirectory of the repo
vim.pack.add({ "https://github.com/josiasbeem/monochromator" }, {
  load = function(plugin)
    vim.opt.rtp:append(plugin.path .. "/editors/neovim")
  end,
})

-- Needed if Neovim doesn't detect your terminal's true color support
vim.o.termguicolors = true
vim.cmd.colorscheme("monochromator-dark")

vim.pack.add({ "https://github.com/nvim-treesitter/nvim-treesitter" })
-- List the languages you use
require("nvim-treesitter").install({ "lua", "go", "python", "rust" })
vim.api.nvim_create_autocmd("FileType", {
  callback = function(args)
    pcall(vim.treesitter.start, args.buf)
  end,
})
```

The color scheme name is the file name without `.lua`, for example `monochromator-light` or `monochromator-dark-amber`.

With [lazy.nvim](https://github.com/folke/lazy.nvim), set up nvim-treesitter as described in its README, then use this spec for the color schemes:

```lua
{
  url = "https://github.com/josiasbeem/monochromator",
  lazy = false,
  priority = 1000,
  config = function(plugin)
    vim.opt.rtp:append(plugin.dir .. "/editors/neovim")
    vim.o.termguicolors = true
    vim.cmd.colorscheme("monochromator-dark")
  end,
}
```

Alternatively, copy the files from [`colors`](./colors) into the `colors` folder of your Neovim config:

- Linux and macOS: `~/.config/nvim/colors`
- Windows: `%LocalAppData%\nvim\colors`

Then add the `termguicolors` and `colorscheme` lines from the example to your `init.lua`.

## Font

[Monochromator Mono](https://github.com/josiasbeem/monochromator-mono) is the matching code font. It's optional, since the theme works with any font.

Neovim uses your terminal's font, so set **Monochromator Mono** in your terminal's settings.
