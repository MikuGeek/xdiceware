{
  description = "Generate Chinese Diceware passphrases with Xiaohe shuangpin encodings";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";
  };

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (
        pkgs:
        let
          fs = pkgs.lib.fileset;
        in
        rec {
          xdiceware = pkgs.buildGoModule {
            pname = "xdiceware";
            version = "0.1.0";

            src = fs.toSource {
              root = ./.;
              fileset = fs.unions [
                ./go.mod
                ./cmd
                ./internal
                ./completions
              ];
            };

            vendorHash = null;
            subPackages = [ "cmd/xdiceware" ];
            env.CGO_ENABLED = 0;
            ldflags = [
              "-s"
              "-w"
            ];

            nativeBuildInputs = [ pkgs.installShellFiles ];
            postInstall = ''
              installShellCompletion --fish completions/xdiceware.fish
            '';

            meta = {
              description = "Generate Chinese Diceware passphrases with Xiaohe shuangpin encodings";
              homepage = "https://github.com/MikuGeek/xdiceware";
              license = pkgs.lib.licenses.gpl3Only;
              mainProgram = "xdiceware";
              platforms = systems;
            };
          };

          default = xdiceware;
        }
      );

      apps = forAllSystems (pkgs: rec {
        xdiceware = {
          type = "app";
          program = "${self.packages.${pkgs.stdenv.hostPlatform.system}.xdiceware}/bin/xdiceware";
        };
        default = xdiceware;
      });

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = [
            pkgs.go
            pkgs.fish
          ];
        };
      });

      overlays.default = final: _prev: {
        xdiceware = self.packages.${final.stdenv.hostPlatform.system}.xdiceware;
      };

      homeManagerModules = rec {
        xdiceware = import ./nix/hm-module.nix { inherit self; };
        default = xdiceware;
      };
    };
}
