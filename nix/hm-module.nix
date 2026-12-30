{ self }:
{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.programs.xdiceware;
in
{
  options.programs.xdiceware = {
    enable = lib.mkEnableOption "xdiceware";

    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.xdiceware;
      defaultText = lib.literalExpression "xdiceware.packages.\${pkgs.stdenv.hostPlatform.system}.xdiceware";
      description = "The xdiceware package to install.";
    };

    wordlist = lib.mkOption {
      type = lib.types.nullOr (lib.types.either lib.types.path lib.types.str);
      default = null;
      description = "Optional custom wordlist path exported as XDICEWARE_WORDLIST.";
    };
  };

  config = lib.mkIf cfg.enable {
    home.packages = [ cfg.package ];

    home.sessionVariables = lib.mkIf (cfg.wordlist != null) {
      XDICEWARE_WORDLIST = toString cfg.wordlist;
    };
  };
}
