# Report a missing build tool as an environment

Slug: missing-toolchain-is-environment-failure
Model: not applicable — EnvFailure is a pure transformation of one check result; it owns no state
Acceptance:
- .kogen/intents/missing-toolchain-is-environment-failure/acceptance.feature
- features/steps/missing-toolchain-is-environment-failure__steps.js
- features/steps/missing-toolchain-is-environment-failure__driver/main.go

A check that fails because the host has no build tool such as `cargo` is counted as a real failure of the code under test. `verify.EnvFailure` in `/verify/envfailure.go` must also report, as an environment failure, a command that the shell or the process launcher could not find. Two line shapes count: a shell line saying a named command is `command not found` (for example `bash: cargo: command not found`, `sh: 1: cargo: command not found`), and a launcher line saying an executable file was not found in the search path (for example `exec: "cargo": executable file not found in $PATH`). The command name is not restricted to `cargo`. The returned line is trimmed, as for the other classes. The existing rules apply to the new classes: a zero status never counts, and a line printed inside a failing Go test never counts. Every other recognised line and non-matching output keeps its result. The cases are added to `/verify/envfailure_test.go`. Nothing is removed or replaced.

## Decisions
- EnvFailure reports a trimmed line of a nonzero-status check that is a shell line ending in `: command not found` after a name, or a launcher line containing `exec: "` and ending in `": executable file not found in $PATH`, for any command name. (constraint: zero status never counts for the new classes) (constraint: a line inside a failing Go test never counts for the new classes) (constraint: returned line is trimmed) (constraint: any command name matches, not only cargo) (constraint: existing classes keep their results) (evidence: verify/envfailure.go; verify/envfailure_test.go) (assumption: the real wording of shell and launcher lines beyond the two shapes in the request was not observed; only those two shapes are recognised) (source: request)
- Acceptance runs the real exported verify.EnvFailure through a Go driver built once on first use, with the four requested scenarios, and the TestEnvFailure table gains rows for the new classes. (constraint: scope is verify/envfailure.go and verify/envfailure_test.go plus acceptance files) (evidence: verify/envfailure_test.go; features/steps/verify-auth-failure-is-environment__steps.js; features/steps/verify-auth-failure-is-environment__driver/main.go) (assumption: none) (source: request)
- verify.EnvFailure also reports, as an environment failure, a trimmed line of a nonzero-status check result that is either a shell line ending in `: command not found` after a name (e.g. `sh: 1: cargo: command not found`, `bash: line 1: cargo: command not found`) or a launcher line containing `exec: "` and ending in `": executable file not found in $PATH`; it matches any command name, not only cargo. (decision: D1, round 1) (constraint: zero status never counts for the new classes) (constraint: a line inside a failing Go test never counts for the new classes) (constraint: returned line is trimmed) (constraint: any command name matches, not only cargo) (constraint: existing classes keep their results) (evidence: verify/envfailure.go; verify/envfailure_test.go) (assumption: The exact wording of real shell and launcher lines beyond the two shapes in the request was not observed; only those two shapes are recognised.) (source: request)
- Acceptance runs the real exported verify.EnvFailure through a Go driver built once on first use, with the four requested scenarios, and TestEnvFailure gains rows for the new classes. (decision: D2, round 1) (constraint: scope is verify/envfailure.go and verify/envfailure_test.go plus acceptance files) (evidence: verify/envfailure_test.go; features/steps/verify-auth-failure-is-environment__steps.js; features/steps/verify-auth-failure-is-environment__driver/main.go) (assumption: none) (source: request)

## Source comparison
- addressed: request acceptance 1 (status 127 shell lines, including a `mise` line to reject a cargo-only match and a padded line to show trimming) is the first scenario.
- addressed: request acceptance 2 (launcher line after compiler output) is the second scenario.
- addressed: request acceptance 3 (line logged inside a failing Go test) and 4 (zero status) are the third and fourth scenarios.
- addressed: the request's literals `/verify/envfailure.go` and `/verify/envfailure_test.go` name the implementation and its test file, repository-relative `verify/envfailure.go` and `verify/envfailure_test.go`.
- omitted by request: every other verify file, callers and documentation are unchanged.

## Tests
- A shell `command not found` line and a launcher `executable file not found in $PATH` line in a failed check are environment failures, trimmed, for any command name: extend the TestEnvFailure table in `/verify/envfailure_test.go` (unit)
- Zero status and a line logged inside a failing Go test are not environment failures for the new classes: extend the TestEnvFailure table (unit)
- The same behaviours through the exported EnvFailure: acceptance.feature scenarios (scenario)

## Feasibility
- none
