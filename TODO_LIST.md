# TODO List

> Short-term, actionable, bounded work items, each with the evidence that it is open.
> For long-term vision and unrefined ideas, use ROADMAP.md.

## Open

| Task                                                                                      | Status     | Effort | Evidence                                                                                                                                            |
| ----------------------------------------------------------------------------------------- | ---------- | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| Support rotated outputs: map the estimate through the output transform                    | TODO       | 3h     | `internal/estimate` assumes identical axes; untested on a rotated screen                                                                            |
| Read the pointer acceleration profile from the compositor instead of assuming `flat`      | [decision] | 2h     | niri's config carries the profile; the tracker integrates unaccelerated deltas only                                                                 |
| Soften the fur outline of the `plush` style                                               | TODO       | 1h     | `artwork/plush/svg.nix`: the edge reads slightly rough at 2x on a light background                                                                  |
| Satisfy the curated golangci set (86 warnings: dynamic `fmt.Errorf` messages and friends) | TODO       | 2h     | `buildflow -s golangci-lint` after `.golangci.yml` came from `golangci-lint-auto-configure`; the gate passes on error severity, the warnings remain |
| Cover the two error paths the Close/Flush fixes added (cmd coverage 28.4 -> 27.3 %)       | TODO       | 30min  | `go test -tags libinput ./cmd/... -cover`; `main.go` writes to stderr on a failed close or flush                                                    |
| Test on a second monitor and on a rotated output                                          | TODO       | 2h     | only DP-1 at 3072x1728 was exercised; `internal/estimate` assumes identical axes                                                                    |

## Done

See `CHANGELOG.md`.
