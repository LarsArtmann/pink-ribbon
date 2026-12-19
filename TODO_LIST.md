**Created:** 2026-01-01

> Short-term, actionable, bounded work items, each with the evidence that it is open.
> For long-term vision and unrefined ideas, use ROADMAP.md.

## Open

| Task                                                                                                       | Status     | Effort | Evidence                                                                                                                                                                                |
| ---------------------------------------------------------------------------------------------------------- | ---------- | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Verify CI is green on GitHub and prove the README install path end-to-end                                  | TODO       | 1h     | FEATURES.md rates CI and install FULLY_FUNCTIONAL on shape alone; the `nix profile install` line was never executed (plan `docs/planning/2026-12-19_10-48_pareto-execution-plan.md` T1) |
| Cut release 0.1.3: version bump in flake + module, Unreleased -> 0.1.3, tag; decide the skipped v0.1.1 tag | TODO       | 1h     | `CHANGELOG.md` Unreleased section; only v0.1.0 and v0.1.2 are tagged (plan T2, needs owner answer on v0.1.1)                                                                            |
| Wire `docs-gates run .` into the flake check or CI                                                         | TODO       | 45min  | docs-gates was run manually three times on 2026-12-19 (all PASS) but nothing enforces it (plan T3)                                                                                      |
| CI hardening: `go vet`, govulncheck, weekly schedule                                                       | TODO       | 50min  | `.github/workflows/check.yml` runs only the flake check and the race tests; nothing runs vet or a scanner (plan T4)                                                                     |
| Run `buildflow` over the repo once (dprint + linters over the new docs)                                    | TODO       | 30min  | the audit's markdown was only ever formatted by the daemon's passes; a deliberate buildflow run never happened (plan T8, status-report item 13)                                         |
| Support rotated outputs: map the estimate through the output transform                                     | TODO       | 3h     | `internal/estimate` assumes identical axes; untested on a rotated screen                                                                                                                |
| Read the pointer acceleration profile from the compositor instead of assuming `flat`                       | [decision] | 2h     | niri's config carries the profile; the tracker integrates unaccelerated deltas only                                                                                                     |
| Soften the fur outline of the `plush` style                                                                | TODO       | 1h     | `artwork/plush/svg.nix`: the edge reads slightly rough at 2x on a light background                                                                                                      |
| Satisfy the curated golangci set (86 warnings: dynamic `fmt.Errorf` messages and friends)                  | TODO       | 2h     | `buildflow -s golangci-lint` after `.golangci.yml` came from `golangci-lint-auto-configure`; the gate passes on error severity, the warnings remain                                     |
| Cover the two error paths the Close/Flush fixes added (cmd coverage 28.4 -> 27.3 %)                        | TODO       | 30min  | `go test -tags libinput ./cmd/... -cover`; `main.go` writes to stderr on a failed close or flush                                                                                        |
| Test on a second monitor and on a rotated output                                                           | TODO       | 2h     | only DP-1 at 3072x1728 was exercised; `internal/estimate` assumes identical axes                                                                                                        |

## Done

See `CHANGELOG.md`.
