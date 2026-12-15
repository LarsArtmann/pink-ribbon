# Renders one style of the pink ribbon bow sprite to PNG frames.
# Call it as: pkgs.callPackage ./artwork { style = "satin"; }
{
  lib,
  runCommand,
  librsvg,
  style ? "satin",
}:
assert lib.elem style [
  "satin"
  "plush"
]
|| throw "pink-ribbon artwork: unknown style ${style}, want satin or plush";
  import ./${style} {inherit lib runCommand librsvg;}
