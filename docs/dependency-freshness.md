# Operator dependency freshness

**DEP-001. Keep every shipped dependency on a supported version and at the
newest version qualified for its deployment profile.** Track direct and
transitive dependencies. Do not promote an untested upgrade to make an
outdated count reach zero.

## Maintenance and release rules

- Check for advisories daily and version drift weekly. Triage a newly reported,
  applicable critical advisory within one business day. If an applicable fix
  cannot yet be qualified, record the mitigation and hold affected promotion
  until the maintainer accepts a scoped, time-bound exception.
- Inventory the operator and Dagger Go module graphs, console lockfile,
  initializer wheel hashes, build and runtime images, CI actions and tools,
  Helm releases and CRDs, and GPU runtime, cache connector, and driver contracts.
  Distinguish what gets compiled or shipped from a solver-only graph entry.
- Prefer a small, reversible batch. Use version and artifact digests from the
  authoritative registry; preserve checksums and platform identifiers. Keep
  Kubernetes libraries, controller-runtime, and envtest in a tested cohort.
  Qualify Dagger engine and generated SDK together. Do not pin every indirect
  module solely to clear a report; update its parent unless an explicit,
  justified override is required.
- For a dependency inside an upstream image, verify the exact image SBOM or
  immutable image contents. Adopt a qualified upstream image or a separately
  reviewed rebuild. Never assume an operator lockfile changes an existing
  runtime image.
- For every shipped platform, bind the inventory and scan to the exact
  immutable image manifest that will ship. Record its index digest separately.
  A tag match, Git revision match, scan of a separate rebuild, or evidence for
  one architecture does not cover another. Missing or mismatched platform
  evidence holds promotion.
- Require the existing Dagger CI gates, affected application tests,
  fresh SBOM and advisory results, and appropriate live compatibility tests
  before promotion. Missing registry, skipped tests and unknown runtime
  impact are not a pass. Record the previous and candidate artifact identities
  and rollback target. No automation can approve, merge, deploy, or waive a gate.
- Record deferred updates with the component, installed and candidate versions,
  reason, mitigation, maintainer, review date and required acceptance check.
  Normal compatibility deferrals get a review date within 30 days. Expired
  exceptions block promotion until resolved or renewed explicitly.

## Inventory entry points

| Surface | Evidence to refresh |
| --- | --- |
| Operator and Dagger modules | `go list -m -u -json all` in each module; Go package/import reachability and built-binary module information; `go mod verify` |
| Console | Manifest, lockfile, exact Node 22 build, audit, SSR and populated-state checks; compare direct and nested lock entries |
| HF initializer | PyPI hash lock, Python 3.12 wheel resolution and imports for amd64 and arm64, native initializer scan |
| Platform | Helm chart parity, Kubernetes and Gateway API compatibility, image manifest digests and platform SBOMs |
| Inference runtime | Existing hardware qualification runbooks, HTTPS streaming, GPU driver, KV connector/cross-node contracts, and rollback |
| CI and release | Dagger engine and SDK, build tools, GitHub Actions and scanner image pins |

The repository's Dependabot configuration proposes weekly Go, npm and Actions
updates after the configuration lands on the default branch. It does not cover
all image, wheel or platform checks, and does not itself prove a scan ran.
Maintain those in the existing operator verification and release reviews.

The [December 13 refresh record](evidence/dependency-refresh-2026-12-13.md)
starts the dated compatibility and release-evidence backlog.
