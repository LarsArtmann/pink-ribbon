# STACK: pink-ribbon

> The deliberate foundation of this project: every significant dependency was
> chosen, not accumulated. Written 2026-12-15 by hand along the shape of the
> stack-selection skill (profile: session helper daemon with a desktop
> overlay). This is a LIVING document: update the row when the reason changes,
> delete the row when the dependency goes.

## Profile

| Axis         | Answer                                                               |
| ------------ | -------------------------------------------------------------------- |
| Shape        | Two session helpers: a Go daemon (stdin/stdout JSON lines) and a QML |
|              | overlay in a second Quickshell instance                              |
| Domain       | Pointer decoration on the niri Wayland compositor                    |
| Persistence  | None                                                                 |
| Interfaces   | libinput (udev seat), Wayland layer shell, JSON lines on pipes       |
| Scale target | One user, one desk                                                   |
| Constraints  | nix build, no binary blobs in git, click-through by construction     |

## Chosen foundation

| Category            | Choice (first-party = star)            | Why this, not that                                                                                                                                                                                                                                                                     | Owning skill / docs    | Revisit when                                                     |
| ------------------- | -------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------- | ---------------------------------------------------------------- |
| Pointer input       | libinput 1.31 through cgo              | The only API that delivers unaccelerated deltas before the compositor applies them. Rejected: niri IPC (has focus and output events, no pointer motion), the virtual-pointer protocol (moves the pointer instead of reading it), raw evdev (rebuilds libinput's seat and HID handling) | SystemNix desktop docs | Wayland ships raw pointer motion to clients                      |
| Tracker language    | Go, standard library only              | Zero dependencies (`vendorHash = null`), fast builds, tests next to the code. Rejected: Rust and C (no gain for about a thousand lines)                                                                                                                                                | how-to-golang          | A dependency becomes unavoidable                                 |
| Overlay             | Quickshell 0.3.2                       | Already runs the desktop shell; a second instance is one QML file with layer, mask and process types. Rejected: a hand-written Wayland client in C or Rust, a niri plugin (there is no plugin API)                                                                                     | SystemNix desktop docs | The compositor gains a pointer decoration API                    |
| Artwork             | Nix-generated SVG, librsvg             | Reproducible, reviewable diffs, the animation is a pure function of the frame index. Rejected: committed PNGs (binary diffs, no review)                                                                                                                                                |                        | An artist wants a real tool chain                                |
| Service integration | Plain NixOS module                     | One user unit, one line to import. Rejected: flake-parts (nothing here is per-system)                                                                                                                                                                                                  | nix-review             | A Home Manager or Darwin variant is wanted                       |
| Quality gate        | `nix flake check`, in CI on every push | The Go tests run in the sandbox, the artwork contract and the module shape are checked beside them; `.github/workflows/check.yml` runs the same gate plus the race tests. Rejected: a separate CI lint matrix for a repo this size                                                     |                        | A second, heavier gate (for example govulncheck) is wanted in CI |

## Deliberately excluded

| Candidate                     | Reason                                                                                             |
| ----------------------------- | -------------------------------------------------------------------------------------------------- |
| go-appkit preset              | Fleet default for services. Declined: this is not a service. There is no HTTP, no health endpoint, |
|                               | no persistence and no dependency injection to wire; the preset would be dead code here             |
| cmdguard                      | The tracker has eight flags and one command; the standard flag package is enough                   |
| flake-parts                   | One module, two package systems, no auto-discovery                                                 |
| treefmt                       | Alejandra alone formats every Nix file; gofmt the Go files                                         |
| Compositor-side cursor themes | niri cannot draw a sprite over the hardware cursor; a layer surface is the only surface above it   |

## Decision log

- 2026-12-15: Initial selection. The hole probe replaced two earlier designs
  (full-screen capture, which swallowed clicks, and a virtual-pointer snap).
