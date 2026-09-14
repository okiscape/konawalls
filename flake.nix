{
  description = "konawalls - CLI Tool for quick wallpapers installation";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];

      forAllSystems = f:
        nixpkgs.lib.genAttrs systems (system:
          f {
            inherit system;
            pkgs = import nixpkgs { inherit system; };
          }
        );
    in
    {
      packages = forAllSystems ({ pkgs, ... }: rec {
        default = pkgs.callPackage ./nix/package.nix { };
        konawalls = default;
      });

      apps = forAllSystems ({ pkgs, system, ... }: {
        default = {
          type = "app";
          program = "${self.packages.${system}.default}/bin/konawalls";
        };
      });

      overlays.default = (final: prev: {
        konawalls = final.callPackage ./nix/package.nix { };
      });

      nixosModules = {
        konawalls = import ./module/module.nix;
        default = import ./module/module.nix;
      };

      homeManagerModules = {
        konawalls = import ./module/home-manager.nix;
        default = import ./module/home-manager.nix;
      };

      devShells = forAllSystems ({ pkgs, ... }: {
        default = pkgs.mkShell {
          packages = with pkgs; [
            go
            gopls
            gotools
            git
          ];
        };
      });

      formatter = forAllSystems ({ pkgs, ... }: pkgs.nixfmt-rfc-style);
    };
}