# Report dependency download network failures as

Slug: network-failure-is-environment-failure
Model: not applicable — EnvFailure is a stateless function of one command result
Acceptance:
- .kogen/intents/network-failure-is-environment-failure/acceptance.feature
- features/steps/network-failure-is-environment-failure__steps.js
- features/steps/network-failure-is-environment-failure__driver/main.go

EnvFailure in verify/envfailure.go must also report, as an environment failure, a line showing that the host could not reach a package or module proxy while fetching dependencies: a failed name lookup, a refused or reset connection, or a dial or TLS handshake timeout. Today such a check is treated as a product failure, so the attempt is blamed on the change and wasted. The new lines follow the rules the other host-failure lines already follow: only for a nonzero status, only outside the output of a failing test, and the first matching line is returned trimmed of surrounding whitespace. The change is confined to verify/envfailure.go and verify/envfailure_test.go. Other environment failure signals and verification output formats are unchanged. Nothing is removed and no setting is added.

## Decisions
- A line containing any of the phrases `no such host`, `connection refused`, `connection reset by peer`, `i/o timeout` or `TLS handshake timeout` is a dependency download network failure, matched by phrase and not by host name, so `dial tcp: lookup proxy.golang.org: no such host` and `dial tcp: lookup registry.npmjs.org: no such host` are both reported. (evidence: verify/envfailure.go; verify/envfailure_test.go) (assumption: the user accepts these five Go and Node network error phrases as the complete set for failed name lookup, refused or reset connection, and dial or TLS handshake timeout) (source: request)
- Network lines only count for a nonzero status: a check with status 0 that prints a network error is never an environment failure. (decision: D2, round 1) (evidence: verify/envfailure.go) (source: request)
- Network lines only count outside the output of a failing test, by the existing in-test rule: indented lines after a `--- FAIL:` header, up to the next `--- ` header, a bare `FAIL`, a `FAIL<tab>` package line or `exit status 1`, are text the test logged and are skipped. A network line after the `FAIL` line is reported. (decision: D3, round 1) (evidence: verify/envfailure.go; verify/envfailure_test.go) (source: request)
- The first matching line in the output is returned, trimmed of surrounding whitespace, in line order together with the existing signals. (decision: D4, round 1) (evidence: verify/envfailure.go) (source: request)
- Acceptance calls verify.EnvFailure through a driver program owned by this Intent, which the step file compiles once on first use and reuses, as the README requires of step code. (decision: D5, round 1) (evidence: features/steps/envfailure/main.go; features/steps/envfailure-ignores-timeout-logs__steps.js; README.md) (source: request)
- Match dependency download network failures by five phrases (no such host, connection refused, connection reset by peer, i/o timeout, TLS handshake timeout) inside the existing EnvFailure line loop, after the in-test skip and the nonzero-status guard. (decision: D1, round 1) (constraint: status 0 is never an environment failure) (constraint: lines inside a failing test's output are skipped) (constraint: first match returned trimmed) (evidence: verify/envfailure.go; verify/envfailure_test.go) (assumption: The five phrases are my choice of the standard Go/Node error texts; broader or narrower variants are untested.) (source: request)

## Source comparison
- Addressed: a failed name lookup (`dial tcp: lookup proxy.golang.org: no such host` and `dial tcp: lookup registry.npmjs.org: no such host`) is reported (acceptance scenario 1, which also checks first-match and trimming).
- Addressed: the dial timeout line `Get "https://proxy.golang.org/x/@v/list": dial tcp 142.250.0.1:443: i/o timeout`, the reset line `read tcp 10.0.0.2:5000->10.0.0.9:443: connection reset by peer`, a `net/http: TLS handshake timeout` line and a refused connection are reported (acceptance scenario 2).
- Addressed: status 0 with `dial tcp: lookup proxy.golang.org: no such host` is not an environment failure (acceptance scenario 3).
- Addressed: a failing test's output `--- FAIL: TestFetch (0.00s)`, then the indented line `    fetch_test.go:14: want error containing "no such host", got nil`, then `FAIL`, is not reported, while the same output followed by an unindented `dial tcp: lookup proxy.golang.org: no such host` is (acceptance scenario 4).
- Out of scope and unchanged: other environment failure signals and verification output formats.

## Tests
- A failed name lookup, a connection reset, a refused connection, a dial i/o timeout and a TLS handshake timeout are environment failures, returning the first matching line trimmed: add cases to TestEnvFailure in verify/envfailure_test.go (unit)
- A network line with status 0 is not an environment failure: add a case to TestEnvFailure in verify/envfailure_test.go (unit)
- A network line quoted inside a failing test is not an environment failure, and one after the FAIL line is: add cases to TestEnvFailure in verify/envfailure_test.go (unit)
- All four behaviors through the real entry point: acceptance.feature runs verify.EnvFailure via the Intent's driver (scenario)

## Feasibility
- none
