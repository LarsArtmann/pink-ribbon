# Security Policy

## Supported Versions

| Version | Supported  |
| ------- | ---------- |
| v0.1.2  | ✅ Current |

Only the latest release receives security fixes. Please update to the latest
version before reporting issues found in older releases.

## Reporting a Vulnerability

Please do **not** open public issues for security problems. Report privately instead:

- **GitHub Security Advisory**: https://github.com/LarsArtmann/pink-ribbon/security/advisories/new

### What to include

- Vulnerability type and severity
- Steps to reproduce
- Potential impact
- Proof of concept (if available)

### Response commitments

| Phase            | Timeline                    |
| ---------------- | --------------------------- |
| Initial response | Within 48 hours             |
| Triage           | Within 72 hours             |
| Disclosure       | Coordinated, within 90 days |

## Security Practices

- All changes are code-reviewed before merge
- Every push and pull request runs `nix flake check` in CI: the Go tests
  (race detector included), the artwork contract and the module checks
- Dependabot keeps the pinned GitHub Actions updated weekly; the tracker has
  zero third-party Go dependencies (standard library only), so there is no
  supply-chain surface beyond the toolchain and the Nix inputs

---

_Maintained with [securitymd](https://github.com/LarsArtmann/securitymd). Last updated: 2026-12-16._
