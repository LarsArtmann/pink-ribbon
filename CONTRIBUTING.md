# Contributing

Thanks for your interest in contributing!

## How to Contribute

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## Development Setup

Nix is the development environment:

    nix develop                                   # go, gopls, libinput, quickshell, alejandra
    nix flake check -L                            # the full gate: Go tests, artwork contract, module shape, formatting
    go vet ./... && go test -tags libinput ./...  # inside the dev shell
    nix fmt -- <files>                            # Alejandra on the Nix files you touched

The cgo binding of libinput sits behind a `libinput` build tag: without the
tag (plain `go test`, CI, BuildFlow) a pure-Go stub compiles, so the race
tests run on any machine. The flake always builds the real binding.

CI runs the flake checks and the race tests on every push and pull request.

## Reporting Issues

Please use GitHub Issues to report bugs or request features.
