{
  description = "My home-manager configurations for multiple devices";

  inputs = {
    # Specify the source of Home Manager and Nixpkgs.
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";
    home-manager = {
      url = "github:nix-community/home-manager";
      inputs.nixpkgs.follows = "nixpkgs";
    };
    disko = {
      url = "github:nix-community/disko/latest";
      inputs.nixpkgs.follows = "nixpkgs";
    };
    ha = {
      url = "github:kawarimidoll/ha";
      flake = false;
    };
  };

  outputs =
    { nixpkgs, home-manager, ... }@inputs:
    {
      # Windows Desktop (WSL2 Ubuntu)
      homeConfigurations."moto" = home-manager.lib.homeManagerConfiguration {
        pkgs = nixpkgs.legacyPackages.x86_64-linux;
        modules = [
          ./hosts/wsl.nix
          ./hosts/common.nix
        ];
        extraSpecialArgs = {
          inherit inputs;
          username = "moto";
          homeDirectory = "/home/moto";
        };
      };
      # The same desktop after its move from Windows
      nixosConfigurations."moto-ws" = nixpkgs.lib.nixosSystem {
        modules = [ ./hosts/nixos ];
        specialArgs = {
          inherit inputs;
          username = "moto";
        };
      };
      # Work MacBook Pro
      homeConfigurations."toki" = home-manager.lib.homeManagerConfiguration {
        pkgs = nixpkgs.legacyPackages.aarch64-darwin;
        modules = [
          ./hosts/macos.nix
          ./hosts/common.nix
        ];
        extraSpecialArgs = {
          inherit inputs;
          username = "toki";
          homeDirectory = "/Users/toki";
        };
      };
    };
}
