# pink-ribbon

A big fluffy pink bow that follows your mouse pointer on Wayland.

![The bow on a dark and on a light background](docs/preview.png)

The bow appears beside the pointer when you move it fast, and it stays for the
whole clock window you configure. By default that is every day from 19:00 to
21:00 and from 01:00 to 03:00 local time. It is drawn above every window and
never takes a click: the screen under it stays fully usable.

It is one NixOS module away:

```nix
# inputs
pink-ribbon.url = "github:LarsArtmann/pink-ribbon";

# modules, one line: imports the module and enables it
inputs.pink-ribbon.nixosModules.default
```

Requires Quickshell, libinput and a wlroots layer shell compositor (niri is
what it was built and tested on).

## Run it without NixOS

```sh
nix profile install github:LarsArtmann/pink-ribbon   # puts pink-ribbon-cursor on PATH
nix run github:LarsArtmann/pink-ribbon               # or run it in the foreground
```

Both start the overlay with the default settings. The user must be in the
`input` group: the tracker reads pointer motion through libinput.

## How it works

Three pieces, all in this repository:

- **The tracker** (Go, this module): reads unaccelerated pointer deltas from
  libinput and integrates them the way the compositor does. It prints the
  estimated position as JSON lines, about every 4 ms when something moves. It
  also decides when the ribbon shows: after fast motion, and during clock
  windows.
- **The overlay** (`pink-ribbon-cursor/shell.qml`): a second Quickshell
  instance with one transparent panel per screen on the overlay layer. It
  spawns the tracker, draws the bow at the reported position and plays a
  twelve-frame flutter.
- **The hole probe**: dead reckoning drifts, so the overlay keeps its input
  region as "the whole screen minus a hole around the estimate". While the
  estimate is right, the pointer sits in the hole and the overlay has no focus.
  The moment the pointer is elsewhere (a drift, a warp by the compositor), the
  overlay gains focus, reads the exact position and sends it back as a fix.
  While a button is held or the pointer is very fast, the overlay drops its
  input region completely, so no click can be lost.

The artwork is generated: `artwork/satin/svg.nix` and
`artwork/plush/svg.nix` draw every frame as a pure function of the frame
index, and librsvg renders them to PNG.

## NixOS options

All options live under `services.pink-ribbon-cursor`.

| Option                                 | Default                           | Meaning                                                      |
| -------------------------------------- | --------------------------------- | ------------------------------------------------------------ |
| `enable`                               | `false`                           | Turn it on (`nixosModules.default` sets it)                  |
| `style`                                | `"satin"`                         | `satin` (vivid, glossy, furry edge) or `plush` (soft pastel) |
| `settings.windows`                     | `[ "19:00-21:00" "01:00-03:00" ]` | Clock windows in which the ribbon always shows               |
| `settings.fastPxPerSecond`             | `1400`                            | Pointer speed that counts as fast                            |
| `settings.holdMs`                      | `600`                             | How long the ribbon stays after the last fast sample         |
| `settings.calmMs`                      | `400`                             | How long the fast animation runs after the last fast sample  |
| `settings.disarmPxPerSecond`           | `1000`                            | Speed from which the overlay stops probing the pointer       |
| `settings.size`                        | `160`                             | Width of the bow in logical pixels                           |
| `settings.anchorX`, `settings.anchorY` | `14`, `16`                        | Where the bow's knot sits relative to the pointer tip        |
| `settings.holeRadius`                  | `48`                              | Radius of the click-through hole around the pointer          |
| `settings.fadeMs`                      | `180`                             | Fade in and out                                              |
| `settings.debug`                       | `false`                           | Verbose journal                                              |
| `extraServiceConfig`                   | `{}`                              | Extra lines for the user unit                                |
| `allowMissingInputGroup`               | `false`                           | Skip the input-group assertion                               |

Example with other clock windows:

```nix
services.pink-ribbon-cursor.settings.windows = [ "12:00-13:00" ];
```

The service is a user unit, `pink-ribbon-cursor.service`, started with
`graphical-session.target`. A switch does not start a newly added user unit on
a running session: start it once with
`systemctl --user start pink-ribbon-cursor.service`, or log in again.

The bow is a layer-shell surface with the namespace `pink-ribbon:cursor`. To
keep it out of screencasts and recordings while screenshots still capture it,
add a niri layer rule:

```kdl
layer-rule {
    match namespace="pink-ribbon:cursor"
    block-out-from "screencast"
}
```

## Known limits

- Rotated outputs are verified (2026-12-19, transform 90 measured live): the
  layout rectangles the overlay reports equal niri's logical rectangles in
  both orientations, and niri adds pointer deltas raw, which is exactly what
  the tracker integrates. See FEATURES.md and AGENTS.md design facts.
- The tracker integrates unaccelerated pointer deltas; your compositor
  applies its acceleration profile to what it actually draws. With niri's
  default `flat` profile at speed 0 the two coincide. With another profile
  the estimate is still corrected by the hole probe within a few
  milliseconds, but it may lag during the fastest motion. Reading the
  profile was decided against (AGENTS.md "Deliberate non-fixes"); FEATURES.md
  carries the row.
- A click can reach the overlay only in the few milliseconds between the
  pointer entering its region and the overlay releasing it. The overlay logs
  such a click as a warning.

## Development

```sh
nix develop                                   # go, gopls, libinput, quickshell
go test ./...                                 # Go module at the repo root
nix build .#checks.x86_64-linux               # Go tests in the sandbox, artwork contract, module shape
nix fmt -- <files>                            # Alejandra
nix run .                                     # the overlay, from the tree
```

The layout of the repository:

| Path                  | What it is                                                                            |
| --------------------- | ------------------------------------------------------------------------------------- |
| `flake.nix`           | Packages, module, checks, dev shell                                                   |
| `module.nix`          | The NixOS module                                                                      |
| `shell.nix`           | The launcher package: env plus a wrapped Quickshell                                   |
| `nix/package.nix`     | The tracker's Go package: cgo, race-tested in the sandbox                             |
| `pink-ribbon-cursor/` | The overlay QML                                                                       |
| `cmd/`, `internal/`   | The Go tracker: the daemon plus its estimate, libinput, policy, wire and app packages |
| `artwork/`            | The two styles and the selector                                                       |
| `tools/`              | QML introspection against Quickshell's `.qmltypes`, and the first mask probe          |

`AGENTS.md` holds the engineering notes for AI sessions, `STACK.md` the
decision record behind the dependencies.

## License

MIT, see [LICENSE](LICENSE).
