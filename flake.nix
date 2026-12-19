{
  description = "Pink ribbon pointer decoration for Wayland: a fluffy bow that follows the pointer (Quickshell overlay + libinput tracker)";

  inputs.nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";

  # The docs gate (T3): `docs-gates run .` becomes a flake check, so doc rot
  # fails the same gate the tests fail. The tool is public, so CI can fetch
  # it; its nixpkgs follows ours, so one go derivation is shared.
  inputs.docs-gates.url = "github:Artmann-Technologies/docs-gates";
  inputs.docs-gates.inputs.nixpkgs.follows = "nixpkgs";

  outputs = {
    self,
    nixpkgs,
    docs-gates,
  }: let
    inherit (nixpkgs) lib;
    version = "0.1.3";

    systems = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    forAllSystems = lib.genAttrs systems;
    pkgsFor = system: nixpkgs.legacyPackages.${system};

    packagesFor = pkgs: rec {
      pink-ribbon-artwork = pkgs.callPackage ./artwork {};
      pink-ribbon-tracker = pkgs.callPackage ./nix/package.nix {inherit version;};
      pink-ribbon-cursor = pkgs.callPackage ./shell.nix {
        inherit
          pink-ribbon-artwork
          pink-ribbon-tracker
          version
          ;
      };
      default = pink-ribbon-cursor;
    };

    # Evaluates the module against a stub user list: the real NixOS module
    # set is not needed to prove the unit and the input-group assertion.
    evalModule = pkgs: extraGroups: let
      stub = {
        options = {
          users.users = lib.mkOption {
            type = lib.types.attrsOf (lib.types.submodule {
              options.extraGroups = lib.mkOption {
                type = lib.types.listOf lib.types.str;
                default = [];
              };
            });
            default = {};
          };
          # NixOS declares these two options in its base module; the check
          # declares the same shape so the module evaluates on its own.
          assertions = lib.mkOption {
            type = lib.types.listOf (lib.types.submodule {
              options = {
                assertion = lib.mkOption {type = lib.types.bool;};
                message = lib.mkOption {type = lib.types.str;};
              };
            });
            default = [];
          };
          systemd.user.services = lib.mkOption {
            type = lib.types.attrsOf (lib.types.submodule {
              options = {
                description = lib.mkOption {type = lib.types.str;};
                after = lib.mkOption {
                  type = lib.types.listOf lib.types.str;
                  default = [];
                };
                partOf = lib.mkOption {
                  type = lib.types.listOf lib.types.str;
                  default = [];
                };
                wantedBy = lib.mkOption {
                  type = lib.types.listOf lib.types.str;
                  default = [];
                };
                restartTriggers = lib.mkOption {
                  type = lib.types.listOf lib.types.unspecified;
                  default = [];
                };
                serviceConfig = lib.mkOption {
                  type = lib.types.attrsOf lib.types.unspecified;
                  default = {};
                };
                unitConfig = lib.mkOption {
                  type = lib.types.attrsOf lib.types.unspecified;
                  default = {};
                };
              };
            });
            default = {};
          };
        };
        config.users.users.alice = {inherit extraGroups;};
      };
    in
      lib.evalModules {
        specialArgs = {inherit pkgs;};
        modules = [
          self.nixosModules.default
          stub
        ];
      };

    unitOf = evaluated: let
      unit = evaluated.config.systemd.user.services.pink-ribbon-cursor;
    in {
      inherit (unit) wantedBy after;
      execStart = unit.serviceConfig.ExecStart;
      memoryMax = unit.serviceConfig.MemoryMax;
      # evalModules does not enforce assertions itself; NixOS does it when it
      # builds the system, so the check reads them here.
      failedAssertions = map (a: a.message) (
        lib.filter (a: !a.assertion) evaluated.config.assertions
      );
    };
  in {
    packages = forAllSystems (system: packagesFor (pkgsFor system));

    # nixosModules.default enables the ribbon on import (enable can still be
    # set to false); nixosModules.pink-ribbon-cursor is the plain module.
    nixosModules = {
      pink-ribbon-cursor = import ./module.nix;
      default = {
        imports = [self.nixosModules.pink-ribbon-cursor];
        services.pink-ribbon-cursor.enable = lib.mkDefault true;
      };
    };

    checks = forAllSystems (
      system: let
        pkgs = pkgsFor system;
        packages = packagesFor pkgs;
        missingGroup = builtins.tryEval (
          unitOf (evalModule pkgs ["wheel"])
        );
      in {
        inherit (packages) pink-ribbon-tracker pink-ribbon-cursor;

        artwork-contract =
          pkgs.runCommand "pink-ribbon-artwork-contract"
          {
            nativeBuildInputs = [
              pkgs.imagemagick
              pkgs.jq
            ];
            artwork = packages.pink-ribbon-artwork;
          }
          ''
            set -e
            count=$(ls "$artwork/frames" | wc -l)
            [ "$count" = 12 ] || { echo "FAIL: expected 12 frames, got $count"; exit 1; }
            for frame in "$artwork"/frames/*.png; do
              size=$(magick identify -format '%wx%h' "$frame")
              [ "$size" = 320x272 ] || { echo "FAIL: $frame is $size"; exit 1; }
            done
            jq -e '.frames == 12 and .width == 160 and .height == 136
              and (.hotspotX | type == "number") and (.hotspotY | type == "number")
              and (.frameMs | type == "number") and (.idleFrameMs | type == "number")' \
              "$artwork/meta.json" > /dev/null \
              || { echo "FAIL: meta.json does not carry the sprite contract"; exit 1; }
            mkdir -p "$out"
            echo "artwork contract holds: 12 frames of 320x272" > "$out/verdict"
          '';

        module-unit =
          pkgs.runCommand "pink-ribbon-module-check"
          {
            nativeBuildInputs = [pkgs.jq];
            unit = builtins.toJSON (unitOf (evalModule pkgs ["input"]));
            missingGroup =
              if missingGroup.success
              then builtins.toJSON missingGroup.value.failedAssertions
              else builtins.toJSON ["evaluation failed: ${missingGroup.value}"];
          }
          ''
            set -e
            check() {
              echo "$unit" | jq -e "$1" > /dev/null \
                || { echo "FAIL: unit check '$1' rejected: $unit"; exit 1; }
            }
            check '.wantedBy == ["graphical-session.target"]'
            check '.after == ["graphical-session.target"]'
            check '.execStart | endswith("/bin/pink-ribbon-cursor")'
            check '.memoryMax == "512M"'
            check '.failedAssertions == []'
            echo "$missingGroup" | jq -e 'length == 1 and (.[0] | contains("input group"))' > /dev/null \
              || { echo "FAIL: the module did not refuse a system without an input-group user: $missingGroup"; exit 1; }
            echo "$unit" > "$out"
          '';

        formatting =
          pkgs.runCommand "pink-ribbon-formatting"
          {
            nativeBuildInputs = [pkgs.alejandra];
            src = lib.cleanSource ./.;
          }
          ''
            alejandra --check "$src"
            touch "$out"
          '';

        docs-gates =
          pkgs.runCommand "pink-ribbon-docs-gates"
          {
            nativeBuildInputs = [docs-gates.packages.${system}.default];
            src = lib.cleanSource ./.;
            passthru.absorb = "checked in a writable tree: the freshness rules read mtimes";
          }
          ''
            set -e
            export HOME="$TMPDIR"
            docs-gates run "$src"
            mkdir -p "$out"
            echo "docs-gates: PASS" > "$out/verdict"
          '';
      }
    );

    formatter = forAllSystems (system: (pkgsFor system).alejandra);

    devShells = forAllSystems (
      system: let
        pkgs = pkgsFor system;
      in {
        default = pkgs.mkShell {
          packages = [
            pkgs.go
            pkgs.gopls
            pkgs.pkg-config
            pkgs.libinput
            pkgs.udev
            pkgs.quickshell
            pkgs.alejandra
            pkgs.govulncheck
          ];
        };
      }
    );
  };
}
