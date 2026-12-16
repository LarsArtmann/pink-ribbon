# TODO List

> Short-term, actionable, bounded work items, each with the evidence that it is open.
> For long-term vision and unrefined ideas, use ROADMAP.md.

## Open

| Task                                                                                              | Status     | Effort | Evidence                                                                                                                                                                |
| ------------------------------------------------------------------------------------------------- | ---------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Explain the four runs of 2026-12-15 between 17:12 and 17:40 that logged state 1 but showed no bow | [watch]    | 1h     | `nix build .#pink-ribbon-cursor` launches showed nothing in three crops; every run after 17:59 rendered. Read the deployed unit's `tick` lines before changing anything |
| Support rotated outputs: map the estimate through the output transform                            | TODO       | 3h     | `tracker/internal/estimate` assumes identical axes; untested on a rotated screen                                                                                        |
| Read the pointer acceleration profile from the compositor instead of assuming `flat`              | [decision] | 2h     | niri's config carries the profile; the tracker integrates unaccelerated deltas only                                                                                     |
| A GitHub Actions workflow that runs `nix flake check` on every push                               | TODO       | 30min  | No workflow exists under `.github/workflows/`                                                                                                                           |
| Soften the fur outline of the `plush` style                                                       | TODO       | 1h     | `artwork/plush/svg.nix`: the edge reads slightly rough at 2x on a light background                                                                                      |
| Satisfy the curated golangci set (86 warnings: dynamic `fmt.Errorf` messages and friends)         | TODO       | 2h     | `buildflow -s golangci-lint` after `.golangci.yml` came from `golangci-lint-auto-configure`; the gate passes on error severity, the warnings remain                     |
| Cover the two error paths the Close/Flush fixes added (cmd coverage 28.4 -> 27.3 %)               | TODO       | 30min  | `go test -tags libinput ./cmd/... -cover`; `main.go` writes to stderr on a failed close or flush                                                                        |
| Add an installation section to the README                                                         | TODO       | 15min  | `go-structure-linter` info finding; the README starts at the flake import and never says "nix profile install"                                                          |
| Test on a second monitor and on a rotated output                                                  | TODO       | 2h     | only DP-1 at 3072x1728 was exercised; `estimate` assumes identical axes                                                                                                 |

## Done

See `CHANGELOG.md`.
