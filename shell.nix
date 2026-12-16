# The pink ribbon overlay: a second Quickshell instance plus the tracker it
# spawns. One launcher, `bin/pink-ribbon-cursor`, carries the configuration.
{
  lib,
  stdenvNoCC,
  makeWrapper,
  quickshell,
  pink-ribbon-artwork,
  pink-ribbon-tracker,
  version,
  settings ? {},
}: let
  defaults = {
    # Clock windows (local time) in which the ribbon is always shown.
    windows = [
      "19:00-21:00"
      "01:00-03:00"
    ];
    # Pointer speed from which motion counts as fast, in pixels per second.
    fastPxPerSecond = 1400;
    # How long the ribbon stays after the last fast sample.
    holdMs = 600;
    # How long after the last fast sample a shown ribbon keeps its fast
    # animation before settling into the gentle one.
    calmMs = 400;
    # Pointer speed from which the overlay stops probing the pointer.
    disarmPxPerSecond = 1000;
    # Width of the bow in logical pixels (the artwork is drawn for 160).
    size = 160;
    # Where the bow's knot sits relative to the pointer tip.
    anchorX = 14;
    anchorY = 16;
    # Radius of the click-through hole the overlay keeps around the pointer.
    holeRadius = 48;
    fadeMs = 180;
    debug = false;
  };

  cfg = defaults // settings;

  ms = value: toString value + "ms";

  trackerArgs =
    [
      "--fast"
      (toString cfg.fastPxPerSecond)
      "--hold"
      (ms cfg.holdMs)
      "--calm"
      (ms cfg.calmMs)
      "--disarm"
      (toString cfg.disarmPxPerSecond)
    ]
    ++ lib.concatMap (window: [
      "--window"
      window
    ])
    cfg.windows
    ++ lib.optional cfg.debug "-v";
in
  stdenvNoCC.mkDerivation {
    pname = "pink-ribbon-cursor";
    inherit version;

    src = ./pink-ribbon-cursor;

    nativeBuildInputs = [makeWrapper];

    buildCommand = ''
      mkdir -p "$out/share/pink-ribbon-cursor"
      cp "$src"/shell.qml "$out/share/pink-ribbon-cursor/shell.qml"

      makeWrapper ${lib.getExe quickshell} "$out/bin/pink-ribbon-cursor" \
        --set PINK_RIBBON_ARTWORK "${pink-ribbon-artwork}" \
        --run 'export PINK_RIBBON_META="$(cat "$PINK_RIBBON_ARTWORK/meta.json")"' \
        --set PINK_RIBBON_TRACKER "${lib.getExe pink-ribbon-tracker}" \
        --set PINK_RIBBON_TRACKER_ARGS ${lib.escapeShellArg (builtins.toJSON trackerArgs)} \
        --set PINK_RIBBON_SIZE ${toString cfg.size} \
        --set PINK_RIBBON_ANCHOR_X ${toString cfg.anchorX} \
        --set PINK_RIBBON_ANCHOR_Y ${toString cfg.anchorY} \
        --set PINK_RIBBON_HOLE_RADIUS ${toString cfg.holeRadius} \
        --set PINK_RIBBON_FADE_MS ${toString cfg.fadeMs} \
        --set PINK_RIBBON_DEBUG ${
        if cfg.debug
        then "1"
        else "0"
      } \
        --add-flags "--path $out/share/pink-ribbon-cursor"
    '';

    # The launcher names these store paths; the wrapper's --set carries the
    # reference, this list only documents the closure for readers.
    passthru = {
      inherit pink-ribbon-artwork pink-ribbon-tracker;
      settings = cfg;
    };

    meta = {
      mainProgram = "pink-ribbon-cursor";
      description = "Pink ribbon pointer decoration (Quickshell overlay)";
      homepage = "https://github.com/LarsArtmann/pink-ribbon";
      license = lib.licenses.mit;
      maintainers = [
        {
          name = "Lars Artmann";
          email = "git@lars.software";
          github = "LarsArtmann";
        }
      ];
      platforms = lib.platforms.linux;
    };
  }
