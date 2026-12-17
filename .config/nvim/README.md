# Neovim

A [LazyVim](https://lazyvim.github.io/installation)-based config. Nix installs Neovim: `~/.nix-profile/bin/nvim` is a wrapper around the binary in the Nix store. Plugin specs live in `lua/plugins/`, and LSP server settings in `after/lsp/`.

## Known issues

### macOS 26 kills Neovim at startup (SIGKILL, Code Signature Invalid)

After `:TSUpdate` or a plugin update, re-sign the native libraries that Neovim loads:

```sh
for f in ~/.local/share/nvim/site/parser/*.so; do codesign -fs - "$f"; done
codesign -fs - ~/.local/share/nvim/lazy/telescope-fzf-native.nvim/build/libfzf.so
codesign -fs - ~/.local/share/nvim/lazy/blink.cmp/target/release/libblink_cmp_fuzzy.dylib
```

macOS 26 validates the memory pages of binaries that the linker signed ad hoc. The treesitter parsers in `~/.local/share/nvim/site/parser/` pass the static check of `codesign -vv`, but fail the kernel's page validation when the Nix-store `nvim` loads them with `dlopen`.

### `lsp.log` grows large

terraform-ls, taplo, and helm_ls flood stderr, and Neovim logs each line as `[ERROR]` in `lsp.log`. `vim.lsp.set_log_level("OFF")` in `lua/config/options.lua` silences the log. When you debug an LSP problem, raise the level to `"WARN"` or `"ERROR"`.
