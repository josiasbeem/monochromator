# Monochromator for Neovim

## Installation

**You must install the tree-sitter parsers for your languages.**

Neovim includes parsers for only a small number of languages, for example Lua and Markdown. For all other languages, Neovim uses its old syntax highlighting. This highlighting does not show functions, types, and punctuation. For this reason, the color schemes cannot show the structure of your code.

The parsers come from [nvim-treesitter](https://github.com/nvim-treesitter/nvim-treesitter). nvim-treesitter needs the `tree-sitter` command and a C compiler.

This example `init.lua` uses `vim.pack`, the built-in plugin manager of Neovim 0.12 and later. It installs the color schemes, nvim-treesitter, and the parsers:

```lua
-- The color schemes are in a subdirectory of the repository
vim.pack.add({ "https://github.com/josiasbeem/monochromator" }, {
  load = function(plugin)
    vim.opt.rtp:append(plugin.path .. "/editors/neovim")
  end,
})

-- This makes sure that Neovim uses the theme if it does not detect the true color support of your terminal
vim.o.termguicolors = true
vim.cmd.colorscheme("monochromator-dark")

vim.pack.add({ "https://github.com/nvim-treesitter/nvim-treesitter" })
-- Put the languages that you use into the list
require("nvim-treesitter").install({ "lua", "go", "python", "rust" })
vim.api.nvim_create_autocmd("FileType", {
  callback = function(args)
    pcall(vim.treesitter.start, args.buf)
  end,
})
```

Neovim uses the file name as the color scheme name, for example `monochromator-light` or `monochromator-dark-amber`.

With [lazy.nvim](https://github.com/folke/lazy.nvim), install nvim-treesitter as its README tells you. Then use this plugin specification for the color schemes:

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

As an alternative, copy the color scheme files from [`colors`](./colors) into the `colors` directory of your Neovim configuration:

- Linux and macOS: `~/.config/nvim/colors`
- Windows: `%LocalAppData%\nvim\colors`

Then add the `termguicolors` line and the `colorscheme` line of the example to your `init.lua`.

## Font

[Monochromator Mono](https://github.com/josiasbeem/monochromator-mono) is the matching code font. You do not need it, because the theme works with every font.

Neovim uses the font of your terminal. Set **Monochromator Mono** as the font in the settings of your terminal.
