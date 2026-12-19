# NixOS module: one user unit that runs the pink ribbon overlay for every
# user who reaches graphical-session.target.
{
  config,
  lib,
  pkgs,
  ...
}: let
  cfg = config.services.pink-ribbon-cursor;
  version = "0.1.2";

  setting = description: {
    type = lib.types.nullOr (lib.types.oneOf [
      lib.types.int
      lib.types.bool
      lib.types.str
    ]);
    default = null;
    inherit description;
  };

  window = lib.types.strMatching "^([01][0-9]|2[0-3]):[0-5][0-9]-([01][0-9]|2[0-3]):[0-5][0-9]$";

  # Every setting left at null takes the package default (see shell.nix).
  package = cfg.package.override {
    settings = lib.filterAttrs (_: value: value != null) cfg.settings;
  };
in {
  options.services.pink-ribbon-cursor = {
    enable = lib.mkEnableOption "the pink ribbon that follows the pointer";

    style = lib.mkOption {
      type = lib.types.enum [
        "satin"
        "plush"
      ];
      default = "satin";
      description = ''
        The bow artwork: satin is a vivid glossy bow with a furry edge, plush a
        soft pastel bow.
      '';
    };

    package = lib.mkOption {
      type = lib.types.package;
      default = pkgs.callPackage ./shell.nix {
        inherit version;
        pink-ribbon-artwork = pkgs.callPackage ./artwork {inherit (cfg) style;};
        pink-ribbon-tracker = pkgs.callPackage ./nix/package.nix {inherit version;};
      };
      description = ''
        The overlay launcher. It must accept a `settings` override argument,
        which this module uses to apply the settings below.
      '';
    };

    settings = {
      windows = lib.mkOption {
        type = lib.types.nullOr (lib.types.listOf window);
        default = null;
        example = [
          "19:00-21:00"
          "01:00-03:00"
        ];
        description = "Clock windows (local time) in which the ribbon is always shown.";
      };
      fastPxPerSecond = lib.mkOption (setting "Pointer speed from which motion counts as fast, in pixels per second.");
      holdMs = lib.mkOption (setting "How long the ribbon stays after the last fast sample, in milliseconds.");
      calmMs = lib.mkOption (setting "How long after the last fast sample the ribbon settles into its gentle animation, in milliseconds.");
      disarmPxPerSecond = lib.mkOption (setting "Pointer speed from which the overlay stops probing the pointer, in pixels per second.");
      size = lib.mkOption (setting "Width of the bow in logical pixels (the artwork is drawn for 160).");
      anchorX = lib.mkOption (setting "Where the bow's knot sits relative to the pointer tip, x in logical pixels.");
      anchorY = lib.mkOption (setting "Where the bow's knot sits relative to the pointer tip, y in logical pixels.");
      holeRadius = lib.mkOption (setting "Radius of the click-through hole the overlay keeps around the pointer, in logical pixels.");
      fadeMs = lib.mkOption (setting "Fade in and out time of the ribbon, in milliseconds.");
      debug = lib.mkOption (setting "Verbose logging of the overlay and the tracker.");
    };

    allowMissingInputGroup = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = ''
        Skip the check that at least one user is in the input group.
        The tracker reads pointer motion through libinput and needs that group.
      '';
    };

    extraServiceConfig = lib.mkOption {
      type = lib.types.attrsOf lib.types.unspecified;
      default = {};
      example = lib.literalExpression ''
        {
          MemoryMax = "128M";
        }
      '';
      description = "Extra lines for the unit's serviceConfig.";
    };
  };

  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion =
          cfg.allowMissingInputGroup
          || lib.any (user: builtins.elem "input" user.extraGroups) (
            lib.attrValues config.users.users
          );
        message = ''
          services.pink-ribbon-cursor: no user is in the input group, so the
          tracker cannot read pointer motion. Add "input" to the user's
          extraGroups, or set allowMissingInputGroup = true when another rule
          grants access to /dev/input.
        '';
      }
    ];

    systemd.user.services.pink-ribbon-cursor = {
      description = "Pink ribbon pointer decoration";
      after = ["graphical-session.target"];
      partOf = ["graphical-session.target"];
      wantedBy = ["graphical-session.target"];
      restartTriggers = ["${package}"];
      serviceConfig =
        {
          Type = "simple";
          ExecStart = lib.getExe package;
          Restart = "always";
          RestartSec = "3s";
          # Measured 2026-12-16: the overlay with the tracker child and its
          # Qt caches sits at 255 to 268 MB, i.e. at a 256M ceiling. 512M
          # gives the Qt allocator headroom while still bounding the unit.
          MemoryMax = "512M";
          NoNewPrivileges = true;
          PrivateTmp = true;
          ProtectKernelTunables = true;
          ProtectKernelModules = true;
          ProtectControlGroups = true;
          LockPersonality = true;
          RestrictRealtime = true;
          RestrictSUIDSGID = true;
          RestrictAddressFamilies = [
            "AF_UNIX"
            "AF_NETLINK"
          ];
          SystemCallArchitectures = "native";
          UMask = "0077";
        }
        // cfg.extraServiceConfig;
      unitConfig = {
        StartLimitBurst = 5;
        StartLimitIntervalSec = 120;
      };
    };
  };
}
