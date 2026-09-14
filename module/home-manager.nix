{ config, lib, pkgs, ... }:

let
  cfg = config.programs.konawalls;
  jsonFormat = pkgs.formats.json { };
in
{
  options.programs.konawalls = with lib; {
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
      description = "konawalls configuration, rendered to ~/.config/konawalls/config.json.";
    };
  };

  config = lib.mkIf cfg.enable {
    home.packages = [ cfg.package ];

    xdg.configFile."konawalls/config.json".source =
      jsonFormat.generate "config.json" cfg.settings;
  };
}
