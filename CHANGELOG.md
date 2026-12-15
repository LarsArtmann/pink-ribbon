# Changelog

## 0.1.0 (2026-12-15)

First release.

- Quickshell overlay that draws a fluffy pink bow beside the pointer on every
  screen, on the overlay layer, click-through everywhere.
- `pink-ribbon-tracker`: a Go daemon that integrates unaccelerated libinput
  pointer deltas the way niri does and reports the estimated position as JSON
  lines.
- The hole probe: the overlay takes pointer focus only when its estimate is
  wrong, reads the true position and hands it back as a fix.
- The ribbon shows on fast pointer motion and during clock windows
  (default 19:00 to 21:00 and 01:00 to 03:00 local time).
- NixOS module `services.pink-ribbon-cursor` with a hardened user unit, and
  `nixosModules.default` that enables it on import.
- Two artwork styles drawn in Nix and rendered with librsvg: `satin`
  (default) and `plush`.
