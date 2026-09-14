# Module for the NixOS module system:
#   services.konawalls
#
# Writes a system-wide config to /etc/konawalls/config.json and installs
# a wrapper that seeds the user config (~/.config/konawalls/config.json)
# from it on first run, so `konawalls get` works right away.
{ config, lib, pkgs, ... }:

let
  cfg = config.services.konawalls;
  jsonFormat = pkgs.formats.json { };
in
{
  options.services.konawalls = with lib; {
    enable = mkEnableOption "konawalls wallpaper downloader";

    package = mkOption {
      type = types.package;
      default = pkgs.konawalls;
      defaultText = literalExpression "pkgs.konawalls";
      description = "konawalls package to install.";
    };

    settings = mkOption {
      type = jsonFormat.type;
      default = { };
      example = literalExpression ''
        {
          tags = [ "konata_izumi" ];
          limit = 100;
          savePath = "~/Pictures/";
          executeAfter = null;
          defaultProvider = "konachan";
          providers.konachan = {
            tags = [ "konata_izumi" "s" ];
            limit = 100;
          };
        }
      '';
      description = "Konawalls configuration, rendered to config.json.";
    };
  };

  config = lib.mkIf cfg.enable {
    nixpkgs.overlays = [
      (final: prev: {
        konawalls = final.callPackage ../nix/package.nix { };
      })
    ];

    environment.systemPackages = [
      (pkgs.writeShellScriptBin "konawalls" ''
        if [ ! -f "$HOME/.config/konawalls/config.json" ]; then
          mkdir -p "$HOME/.config/konawalls"
          cp /etc/konawalls/config.json "$HOME/.config/konawalls/config.json"
        fi
        exec ${cfg.package}/bin/konawalls "$@"
      '')
    ];

    environment.etc."konawalls/config.json".source =
      jsonFormat.generate "config.json" cfg.settings;
  };
}