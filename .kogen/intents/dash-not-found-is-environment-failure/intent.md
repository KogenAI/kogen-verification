# Report the dash not-found line as an environment

Slug: dash-not-found-is-environment-failure
Model: not applicable — EnvFailure is a stateless function of one command result
Acceptance:
- .kogen/intents/dash-not-found-is-environment-failure/acceptance.feature
- features/steps/dash-not-found-is-environment-failure__steps.js

EnvFailure in verify/envfailure.go must also recognise the line the dash shell (`sh` on Debian and Ubuntu) prints for a missing command, as in `sh: 1: cargo: not found`, so a check that calls a tool missing from the host is reported as an environment failure and not blamed on the change under test. A recognised line is one that starts with `sh: `, a number and `: `, names a command, and ends with `: not found`. The change is confined to verify/envfailure.go and table cases added to TestEnvFailure in verify/envfailure_test.go. The existing rules stay as they are: zero status is never a failure, lines printed inside a failing Go test are test output and not host faults, and the bash `: command not found` and launcher `executable file not found in $PATH` recognition is unchanged. Nothing is removed and no setting is added.

## Decisions
- A nonzero check result with a line that, after trimming, starts with `sh: `, a decimal number and `: `, then a nonempty command name, and ends with `: not found` is an environment failure; EnvFailure returns that trimmed line. (evidence: verify/envfailure.go; verify/envfailure_test.go) (source: request)
- A line ending in `: not found` without the `sh: <number>: ` prefix (for example a data file `open testdata/golden/accounts.json: file not found`) is not an environment failure. (evidence: verify/envfailure.go) (source: request)
- The dash line is subject to the existing failing-test skip: a line inside a failing Go test's output is test output, not a host fault, and is not reported. The dash line is found on any line of the output, not only the first or last. (evidence: verify/envfailure.go; verify/envfailure_test.go) (source: request)
- Zero status is never a failure, including for the dash line, and the existing bash and launcher wordings stay recognised as before. (evidence: verify/envfailure.go; verify/envfailure_test.go) (source: request)
- Acceptance calls verify.EnvFailure through the existing driver program in features/steps/envfailure, which the new step file compiles once on first use and reuses, as the README requires of step code. (evidence: features/steps/envfailure/main.go; features/steps/envfailure-ignores-timeout-logs__steps.js; README.md) (assumption: the user accepts reusing the existing driver program as the acceptance entry point) (source: request)
- Only the plain `sh: ` prefix is recognised; a path-qualified shell name such as `/bin/sh: 1: x: not found` is outside the request and is not recognised. (assumption: the user accepts that the request names only the `sh: <number>: ` prefix) (source: request)

## Source comparison
- Addressed: `sh: 1: cargo: not found` with status 127 is reported (acceptance scenario 1).
- Addressed: the dash line after compiler output, on its own line, is reported (acceptance scenario 2).
- Addressed: the dash wording logged inside a failing Go test is not reported (acceptance scenario 3).
- Addressed: `open testdata/golden/accounts.json: file not found` is not reported (acceptance scenario 4).
- Unchanged: zero status is never a failure; the bash `command not found` and launcher wordings; other environment failure signals.

## Tests
- The dash `sh: <number>: <command>: not found` line is an environment failure, and the same line with zero status, inside a failing test, or a `: not found` line without the prefix is not: add table cases to TestEnvFailure in verify/envfailure_test.go (unit)
- The four requested behaviors through the real entry point: acceptance.feature runs verify.EnvFailure via the existing driver (scenario)
- Existing bash, launcher, resource, timeout and network cases: the existing TestEnvFailure cases keep passing unchanged (existing)

## Feasibility
- none
