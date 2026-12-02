# Monochromator for Emacs

## Installation

**You need the tree-sitter modes with `treesit-font-lock-level` set to `4`.**

Most languages have two major modes in Emacs. The classic ones, like `python-mode`, don't highlight function calls, operators, or punctuation. The tree-sitter ones, like `python-ts-mode`, do, but only at level 4, and the default is 3. You need both, or the themes can't show the structure of your code.

The tree-sitter modes ship with Emacs 29 and later. Each mode needs a grammar for its language, which you can install with `M-x treesit-install-language-grammar`.

This example `init.el` uses `package-vc`, the built-in package manager for Git repositories, to install the themes and set the level:

```elisp
;; The themes live in a subdirectory of the repo
(unless (package-installed-p 'monochromator)
  (package-vc-install '(monochromator :url "https://github.com/josiasbeem/monochromator"
                                      :lisp-dir "editors/emacs/themes")))

;; Makes the tree-sitter modes highlight operators, punctuation, and function calls
(setq treesit-font-lock-level 4)

(load-theme 'monochromator-dark t)
```

The theme name is the file name without `-theme.el`, for example `monochromator-light` or `monochromator-dark-amber`.

With [Doom Emacs](https://github.com/doomemacs/doomemacs), add this package to your `packages.el`:

```elisp
(package! monochromator
  :recipe (:host github
           :repo "josiasbeem/monochromator"
           :files ("editors/emacs/themes/*.el")))
```

Then set the theme and level in your `config.el`:

```elisp
(setq doom-theme 'monochromator-dark
      treesit-font-lock-level 4)
```

Alternatively, copy the files from [`themes`](./themes) into a folder in your Emacs config, such as `~/.emacs.d/themes`, and add this line before the `load-theme` line from the example:

```elisp
(add-to-list 'custom-theme-load-path "~/.emacs.d/themes")
```

## Font

[Monochromator Mono](https://github.com/josiasbeem/monochromator-mono) is the matching code font. It's optional, since the theme works with any font.

To use it, add this line to your `init.el`:

```elisp
(set-face-attribute 'default nil :family "Monochromator Mono")
```

In a terminal, Emacs uses the terminal's font, so set **Monochromator Mono** in your terminal's settings.
