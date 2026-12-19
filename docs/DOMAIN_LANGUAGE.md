# Domain Language

The ubiquitous language of pink-ribbon: what each term means here, and where
it lives in the code. Use these names in code, docs and commits.

## The pieces

- **Bow / ribbon** — the sprite drawn beside the pointer. The repository is
  named after it. The artwork is 12 frames on a logical 160x136 canvas
  (`artwork/*/svg.nix`, `meta.json`).
- **Tracker** — the Go daemon (`cmd/pink-ribbon-tracker`) that reads pointer
  motion and reports the estimated position as JSON lines to stdout. The
  overlay owns the process: when its stdin closes, the tracker exits.
- **Overlay** — the second Quickshell instance (`pink-ribbon-cursor/shell.qml`)
  that draws the bow on the overlay layer of every screen and talks to the
  tracker over stdin and stdout.
- **Launcher** — `bin/pink-ribbon-cursor`, the wrapped Quickshell from
  `shell.nix` that carries the resolved `settings` in its environment. A
  `makeWrapper --set` cannot be overridden from the calling environment.
- **Hole probe** — the overlay's input region, "the whole screen minus a hole
  around the estimate". While the estimate is right the pointer sits in the
  hole and clicks pass through; when the pointer is elsewhere the surface
  gains pointer focus and reads the exact position. It has three modes
  (`internal/wire/wire.go`): `full` (unknown position, no button held),
  `off` (button held, or speed at or above the disarm threshold), `hole`
  (otherwise).

## Position

- **Dead reckoning / estimate** — the position obtained by adding
  unaccelerated deltas the way the compositor does (`internal/estimate`).
  Speed is measured over a 120 ms window (`estimate.SpeedWindow`).
- **Fix** — an exact pointer position the overlay read while it had pointer
  focus, sent to the tracker and adopted immediately. A fix farther than 4 px
  from the estimate is a jump and resets the speed samples.
- **Warp** — a compositor-initiated pointer move (focus change with
  `warp-mouse-to-focus`). Invisible to libinput; the probe catches it because
  the pointer leaves the hole.
- **Output / layout** — one screen in compositor logical coordinates, and the
  set of them (`estimate.Output`, `estimate.Layout`). Motion is clipped to the
  output it started on, per axis, mirroring niri.
- **Pointer screen** — the output the estimate currently lies on. The bow
  draws only there.

## Time

- **Clock window** — a `HH:MM-HH:MM` span in local time in which the ribbon
  always shows (`internal/policy.Window`). It may cross midnight; the minute
  of day keeps it half open. Defaults: 19:00-21:00 and 01:00-03:00
  (`policy.DefaultWindows`).
- **Hidden / Idle / Flutter** — the display state machine
  (`internal/policy.State`): not shown, shown with the gentle animation, shown
  with the fast animation. The journal prints them as state 0, 1, 2.
- **Fast** — motion at or above `fastPxPerSecond` (default 1400 px/s). It
  flutters immediately.
- **Hold** — how long the ribbon stays after the last fast sample
  (default 600 ms).
- **Calm** — how long the fast animation keeps running after the last fast
  sample before settling into the gentle one (default 400 ms).
- **Disarm** — the speed (default 1000 px/s) from which the overlay drops its
  input region entirely, so a fast pointer can never be caught by the probe.

## Styles and frames

- **Satin** — the default artwork: vivid, glossy, furry edge
  (`artwork/satin`).
- **Plush** — the soft pastel style (`artwork/plush`).
- **Frame** — one of the 12 animation frames; `frameMs` (70) paces the
  flutter, `idleFrameMs` (220) the gentle loop (`meta.json`, written by
  `artwork/*/default.nix`).
