# dotfiles

## Bootstrap

Prerequisites:
- `nix` installed

1. Clone this repository into your home directory.
2. Set up home-manager:

```shell
nix run home-manager/master -- init --switch
```

Run `home-manager switch` for subsequent package updates.

3. Once shell aliases are loaded, launch Neovim with `n`.
