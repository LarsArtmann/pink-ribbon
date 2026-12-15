{
  lib,
  runCommand,
  librsvg,
}: let
  # SVG generator: mkSvg { frame = n; frames = 12; } returns one SVG string.
  mkSvg = import ./svg.nix {inherit lib;};

  frameCount = 12;
  frames = lib.range 0 (frameCount - 1);
  frameTag = n: lib.strings.fixedWidthString 2 "0" (toString n);

  # The generated SVG text of each frame is handed to the builder as a
  # passed file, so the script below runs rsvg-convert once per frame.
  svgAttrs = builtins.listToAttrs (
    map (n:
      lib.nameValuePair "svg${frameTag n}" (mkSvg {
        frame = n;
        frames = frameCount;
      }))
    frames
  );

  renderFrame = n: let
    tag = frameTag n;
  in ''
    rsvg-convert -f png -w 320 -h 272 "$svg${tag}Path" > "$out/frames/frame-${tag}@2x.png"
  '';
in
  runCommand "pink-ribbon-bow" (
    {
      nativeBuildInputs = [librsvg];
      passAsFile = map (n: "svg${frameTag n}") frames;
    }
    // svgAttrs
  )
  ''
    mkdir -p "$out/frames"
    ${lib.concatStringsSep "\n" (map renderFrame frames)}
    printf '%s' '{"frames":12,"width":160,"height":136,"hotspotX":80,"hotspotY":46,"frameMs":70,"idleFrameMs":220}' > "$out/meta.json"
  ''
