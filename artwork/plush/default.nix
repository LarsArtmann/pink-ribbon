# Renders the plush pink ribbon bow sprite frames to PNG with librsvg.
# Call it as: pkgs.callPackage ./artwork/default.nix { }
{
  lib,
  runCommand,
  librsvg,
}: let
  frames = 12;
  mkSvg = import ./svg.nix;
  pad = i: lib.fixedWidthString 2 "0" (toString i);
  frameSvgs =
    lib.genList (i:
      mkSvg lib {
        inherit frames;
        frame = i;
      })
    frames;
  # Hand each SVG to the builder through an environment variable so no
  # shell quoting or heredoc tricks are needed.
  svgEnv = builtins.listToAttrs (lib.imap0 (i: svg: {
      name = "svg${pad i}";
      value = svg;
    })
    frameSvgs);
in
  runCommand "pink-ribbon-artwork" svgEnv ''
    mkdir -p $out/frames
    for i in 0 1 2 3 4 5 6 7 8 9 10 11; do
      n=$(printf '%02d' "$i")
      v="svg$n"
      printf '%s' "''${!v}" > "$n.svg"
      ${librsvg}/bin/rsvg-convert --width 320 --height 272 "$n.svg" --output "$out/frames/frame-$n@2x.png"
    done
    printf '%s' '{"frames":12,"width":160,"height":136,"hotspotX":80,"hotspotY":46,"frameMs":70,"idleFrameMs":220}' > "$out/meta.json"
  ''
