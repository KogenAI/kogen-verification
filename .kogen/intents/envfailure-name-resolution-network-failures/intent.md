# Report name-resolution network failures as

Slug: envfailure-name-resolution-network-failures
Model: not applicable — EnvFailure is a stateless function of one command result
Acceptance:
- .kogen/intents/envfailure-name-resolution-network-failures/acceptance.feature
- features/steps/envfailure-name-resolution-network-failures__steps.js

The environment-failure classifier EnvFailure in `/verify/envfailure.go` already reports a failed name lookup, a refused or reset connection and dial or TLS handshake timeouts through its list of network failure phrases. It misses the wording curl, pip, apt and npm print when the host has no network, so a dependency download that dies this way is blamed on the change instead of on the environment. The list of network failure phrases gains three phrases: `Could not resolve host`, `Temporary failure in name resolution` and `Network is unreachable`. The change is confined to `/verify/envfailure.go` and table cases added to TestEnvFailure in `/verify/envfailure_test.go`. The existing rules stay as they are: zero status is never a failure and lines logged inside a failing Go test are test output, so a phrase inside a failing test block is still ignored. Nothing is removed and no setting is added.

## Decisions
- A nonzero check result with a line containing `Could not resolve host`, `Temporary failure in name resolution` or `Network is unreachable` anywhere in it is an environment failure; EnvFailure returns that line trimmed of surrounding whitespace and reports a match. (decision: D1, round 1) (evidence: verify/envfailure.go; verify/envfailure_test.go) (source: request)
- The three phrases are added to the existing networkFailurePhrases list in `/verify/envfailure.go`, so they follow the same matching (substring of the trimmed line) and the same failing-test skip as the existing phrases: a phrase inside a failing Go test block is still ignored, and a later unindented line outside the block with the phrase is reported instead. (decision: D2, round 1) (evidence: verify/envfailure.go) (source: request)
- Acceptance calls verify.EnvFailure through the existing driver program in features/steps/envfailure, which the new step file compiles once on first use and reuses, as the README requires of step code. (decision: D3, round 1) (evidence: features/steps/envfailure/main.go; features/steps/dash-not-found-is-environment-failure__steps.js; README.md) (assumption: the user accepts reusing the existing driver program as the acceptance entry point) (source: request)

## Source comparison
- Addressed: `curl: (6) Could not resolve host: proxy.golang.org` is reported (acceptance scenario 1).
- Addressed: the indented `  Temporary failure in name resolution` among other output is reported trimmed (scenario 2).
- Addressed: `dial tcp 10.0.0.1:443: connect: Network is unreachable` is reported whole, the phrase need not start the line (scenario 3).
- Addressed: with a `--- FAIL: TestX` block logging `Could not resolve host`, then `FAIL`, the unindented `npm ERR! Temporary failure in name resolution` line is reported and not the logged one (scenario 4).
- Unchanged: zero status is never a failure; the existing network, resource, timeout and missing-command signals.

## Tests
- The three new phrases are environment failures (and are ignored inside a failing test block): add table cases to TestEnvFailure in `/verify/envfailure_test.go` (unit)
- The four requested behaviors through the real entry point: acceptance.feature runs verify.EnvFailure via the existing driver (scenario)
- Existing network, resource, timeout and missing-command cases: the existing TestEnvFailure cases keep passing unchanged (existing)

## Feasibility
- none
