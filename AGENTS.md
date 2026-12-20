# AGENTS.md: pink-ribbon

A fluffy pink bow that follows the pointer on Wayland (niri): a Go tracker
that integrates libinput pointer deltas, and a Quickshell overlay that draws
the bow and reads the true pointer position through a "hole probe". One NixOS
module, one line to import. The user-facing description is `README.md`, the
dependency decisions are in `STACK.md`.

## Layout

| Path                             | What it is                                                                              |
| -------------------------------- | --------------------------------------------------------------------------------------- |
| `flake.nix`                      | Packages, the NixOS module, the checks, the dev shell                                   |
| `module.nix`                     | `services.pink-ribbon-cursor`: options and the hardened user unit                       |
| `shell.nix`                      | The launcher: environment from `settings`, wrapped Quickshell, `bin/pink-ribbon-cursor` |
| `nix/package.nix`                | The tracker's Go package: cgo, the `libinput` tag, `-race` tests in the sandbox         |
| `pink-ribbon-cursor/shell.qml`   | The overlay                                                                             |
| `cmd/pink-ribbon-tracker`        | The daemon: flags, libinput loop, stdin lines, 20 ms tick                               |
| `internal/estimate`              | Dead reckoning: outputs, motion, fixes, speed over a 120 ms window                      |
| `internal/libinput`              | cgo binding of libinput's udev seat backend                                             |
| `internal/policy`                | Clock windows and the Hidden/Idle/Flutter state machine                                 |
| `internal/wire`                  | The JSON lines between overlay and tracker                                              |
| `internal/app`                   | Ties them together: events, lines, reports                                              |
| `artwork/satin`, `artwork/plush` | SVG generators per style; `artwork/default.nix` selects by `style`                      |
| `tools/`                         | QML introspection against Quickshell's `.qmltypes`, and the first mask probe            |

## Commands

```sh
nix flake check -L                       # Go tests in the sandbox, artwork contract, module shape, formatting
nix build .#pink-ribbon-cursor --no-link # the launcher
nix run .                                # the overlay from the tree, in the foreground
nix fmt -- <files>                       # Alejandra on exactly these files
go vet ./... && go test -tags libinput ./... -count=1 -cover
```

CI (`.github/workflows/check.yml`) runs `nix flake check -L` and the race
stub tests on every push and pull request, and Dependabot updates the pinned
Actions weekly.

On a host without the dev shell, the Go tests need
`PKG_CONFIG_PATH` with `libinput-dev` and `systemd-minimal-libs-dev`, and
`LD_LIBRARY_PATH` with their libraries at run time.

## Design facts, each verified live on 2026-12-15 (rotation 2026-12-19)

- **The hole probe.** The overlay's input region is the whole screen minus a
  hole at the estimate. Arming it delivers `entered` with exact window-local
  coordinates within 12 to 36 ms without pointer motion, because niri
  re-evaluates focus on every region commit. Moving the hole under the pointer
  delivers `exited` about 21 ms later.
- **Coordinates.** Window-local coordinates equal compositor logical
  coordinates on this setup (3072x1728 on DP-1). Quickshell reports `dpr=2`
  but the mapping is the identity, offset by `screen.x` and `screen.y`.
- **Rotated outputs.** Verified live on 2026-12-19 by rotating DP-1 to
  transform 90 over IPC (`niri msg output DP-1 transform 90`, restored right
  after): Quickshell reports the transformed logical size (1728x3072),
  identical to niri's `logical` rectangle in both orientations, and back to
  3072x1728 after restore. Together with the motion model below this is why
  no transform mapping belongs in the estimate; a rotation fires
  `onScreensChanged`, the overlay re-sends the layout, and a pointer outside
  the new layout goes unknown until the next fix.
- **niri's motion model** (`src/input/mod.rs`, 2414 to 2545; re-verified
  against main 2026-12-19): new position is the old one plus the delta VERBATIM
  (`new_pos = pos + event.delta()`), and neither niri nor smithay applies the
  output transform to relative deltas anywhere in the motion path
  (smithay's only adjustment is the client scale). With no output under it,
  the position is clipped to the previous output per axis, else centred on
  the first output. The tracker mirrors niri exactly: raw deltas, logical
  rectangles.
- **Acceleration.** The tracker integrates unaccelerated deltas; niri applies
  libinput's profile to what it draws. The owner's niri runs
  `accel-profile "flat"` with speed 0, where the two coincide (niri config
  read 2026-12-19). niri's IPC exposes no input configuration (verified
  against niri-ipc's `Request` and `Event` enums, 2026-12-19), so the
  profile cannot be read; see "Deliberate non-fixes".
- **Probe modes.** `full` while the position is unknown and no button is held,
  `off` while a button is held or the speed is at or above `--disarm`
  (1000 px/s), `hole` otherwise.
- **QtQuick.** `MouseArea.entered()` and `exited()` carry no argument: read
  `mouseX` and `mouseY`. Under the Quickshell import, `Image.PreserveFit`
  resolves to undefined; leaving `fillMode` alone is right when width and
  height scale by the same factor.
- **libinput 1.31.** `libinput_get_next_timeout` no longer exists: poll with
  timeout -1. Every event must be freed with `libinput_event_destroy`. Creating
  a context for a seat that does not exist does not fail; it simply has no
  devices.
- **The pointer is not always where the last fix said.** A compositor warp
  (focus change with `warp-mouse-to-focus`) is invisible to libinput; the
  probe catches it because the pointer leaves the hole.

## Traps

- `nix fmt` with no path runs Alejandra on stdin and fails with "unexpected
  end of file". Always pass the files after `--`.
- `lib.getExe` refuses a package without `meta.mainProgram`.
- A `makeWrapper` `--set` cannot be overridden from the calling environment.
  Configuration goes through `.override { settings = {...}; }`, never through
  environment variables.
- `nix flake check` reads the TRACKED tree. A new file must be added with
  `git add` before any nix command can see it.
- `scratch/` (test harnesses, screenshots, the locally built tracker) and
  `.tq/` (the auto-commit lease) are ignored and must never be committed: the
  scratch holds screenshots of the user's screen.
- Quickshell is in the nix store and not on `PATH`:
  `ls -d /nix/store/*-quickshell-0.3.2/bin/quickshell`.
- `systemctl --user` from an agent shell needs
  `XDG_RUNTIME_DIR=/run/user/1000` and
  `DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus`.
- The libinput package is cgo and needs the libinput and libudev development
  headers, but only under `-tags libinput`: the real file carries
  `//go:build linux && cgo` plus the tag, `libinput_stub.go` (`!cgo || !linux`)
  answers `ErrNoCGO`. Plain `go build`, `go vet`, BuildFlow and CI compile the
  stub and need no headers, which is also why their race tests run anywhere.
  The flake always builds and tests the cgo path.
- cgo refuses a bare `C.errno` with "cannot refer to errno directly": pass an
  out-param through the C preamble instead, the way `pink_open` takes
  `int *err` and `pink_wait` takes `int *out_errno` (the poll error message
  comes from that field).
- `encoding/json/v2` needs `go 1.27` in `go.mod`; the compiler refuses
  it under an older directive with "requires go1.27 or later".
- `.buildflow.yml` skips `pytest-test` (no Python here). Run `buildflow`
  rather than the individual linters. `docs-gates annotate .` is the docs gate; it rejects any
  word glued to an inline code span, so write `` `git add` `` with a space
  after it.
- The release version lives twice: `flake.nix` and `module.nix`. They diverged
  silently once (the module's default package sat at 0.1.0 while the flake
  moved to 0.1.2, spotted 2026-12-16): bump both. Both sit at 0.1.3 since
  2026-12-19.
- Release ritual (owner ruling 2026-12-20): cut FULL GitHub releases, never
  `--prerelease` (the go-release skill's v0.x default is overruled here), and
  paste the tagged changelog section VERBATIM as the release notes — no
  hand-cropped "curated" summary. Before pushing the tag, grep the tagged
  tree (`git show v<ver>:CHANGELOG.md`) for the folded bullets, not just the
  section header.
- Deliberate non-fixes, so a later session does not "repair" them:
  art-dupl calls the stub's `Event`/`EventType` duplicates of the cgo file's
  (they must mirror it); go-auto-upgrade wants `samber/lo` for one for-range
  (the project is standard library only); govulncheck reports stdlib
  GO-2026-7038 in `encoding/json/v2` (fixed in go 1.27.5, the pinned nixpkgs
  carries 1.27.4; the message here is a few hundred bytes; CI runs
  govulncheck as a non-blocking step for exactly this reason).
- More deliberate non-fixes from the 2026-12-19 sweep, do not "repair":
  the rotated-output transform mapping does NOT belong in `internal/estimate`
  (niri adds deltas raw, see design facts; adding one would break the
  estimate); the pointer acceleration profile stays unread (no IPC source,
  see design facts and ROADMAP); erraudit's "bare error interface" warnings
  on `run` and `App.Line` (advisory only, the signatures are clear);
  go-structure-linter wants `assets/` and `scripts/` directories for
  scratch files and a testdata move for the stub (noise; the layout table in
  the README is the contract).

## Testing by hand

A clock window that contains the current hour shows the bow without motion.
Build a launcher with one, run it under the unit's sandbox and take a cropped
screenshot (`grim -g "x,y wxh"`; crop before viewing, the screen is the
user's):

```sh
nix build --impure --no-link --print-out-paths --expr \
  '(builtins.getFlake "path:.").packages.x86_64-linux.pink-ribbon-cursor.override
     { settings = { windows = [ "21:00-22:00" ]; debug = true; }; }'
```

With `debug = true` the journal carries a tick every two seconds: shown, state,
probe, known position and screen. State 0 is hidden, 1 the gentle animation,
2 the fast one.
