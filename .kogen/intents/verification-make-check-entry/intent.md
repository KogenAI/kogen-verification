# Add a make check entry point

Slug: verification-make-check-entry
Model: not applicable — a Makefile target and a README sentence hold no state
Acceptance:
- .kogen/intents/verification-make-check-entry/acceptance.feature
- features/steps/verification-make-check-entry__steps.js

There is no single command that runs this repository's checks: `.kogen/project.yaml` lists them as separate entries. Add a `Makefile` at the repository root with a `check` target, declared `.PHONY`, that runs exactly these four commands, in this order, and stops at the first failure:

1. `test -z "$(gofmt -l .)"`
2. `go build ./...`
3. `go vet ./...`
4. `GOFLAGS=-trimpath go test ./...`

When one of them fails, make runs no later command and itself exits non-zero (make's own status, not the failing command's code). README.md must tell the reader to run `make check` before a change is finished. `.kogen/project.yaml` stays as it is: no checks are added, no command is changed and no test is touched. Nothing is removed.

## Decisions
- The Makefile is at the repository root and has one target, `check`, declared with `.PHONY: check`; no other target, variable or setting is added. (evidence: .kogen/project.yaml) (source: request)
- The recipe holds exactly the four listed commands, one per line, in the listed order. In a Makefile the first command is written `test -z "$$(gofmt -l .)"` so that make passes `$(gofmt -l .)` to the shell instead of expanding it itself; `make -n check` therefore prints it as `test -z "$(gofmt -l .)"`. Recipe lines are not prefixed with `@`, `-` or `+`. (evidence: .kogen/project.yaml) (source: request)
- Stops at the first failure: when one of the four commands fails, make runs no later command and itself exits non-zero; the exact non-zero value is not specified and not checked. (source: request)
- README.md gets one sentence, in the Testing section after the existing build, vet and test command block, that tells the reader to run `make check` before a change is finished. The existing README text stays. (evidence: README.md) (source: request)
- `.kogen/project.yaml` stays byte for byte as at the base commit (SHA-256 ab94ec39453926eacfc8fada8af56ee668858ba0877d92572ef510d78b42c8b8, observed on the checkout at HEAD); no check is added, no command is changed and no test file is touched. (evidence: .kogen/project.yaml) (source: request)
- Acceptance runs `make` itself: `make -n check` in the repository root, and `make check` in a scratch directory that holds a copy of the Makefile and, first on PATH, stand-in `gofmt` and `go` programs that log each call and make the first command fail. The scratch directory is a copy of the Makefile only, not of the whole repository, because the target's behavior depends on nothing else; the stand-ins keep the run fast and keep real Go commands out of the 120-second step limit. Child processes are started asynchronously and the steps do no work at load time, as the README requires. (evidence: README.md; features/steps/dash-not-found-is-environment-failure__steps.js) (assumption: the user accepts a scratch copy of the Makefile with stand-in tools as the meaning of "a scratch copy where the first command fails") (source: request)
- Only a failure of the first command is exercised by the acceptance; that make stops after any of the later commands is the same make behavior and is not separately exercised. (assumption: the user accepts that only the first-command failure is exercised) (source: request)
- `.PHONY` is observed by running `make -n check` in a directory that also holds a file named `check`: the four commands must still be printed. (source: request)
- Add a root Makefile with a .PHONY check target running exactly the four listed commands in order, with $$ escaping for the gofmt command substitution; README.md gets one sentence about make check; .kogen/project.yaml untouched. (decision: D1, round 1) (constraint: recipe lines carry no @, - or + prefix) (constraint: make itself exits non-zero when a command fails) (constraint: project.yaml SHA-256 stays ab94ec39453926eacfc8fada8af56ee668858ba0877d92572ef510d78b42c8b8) (evidence: .kogen/project.yaml; README.md; features/steps/dash-not-found-is-environment-failure__steps.js) (assumption: Acceptance steps and controls were written but could not be run in this session (shell commands were denied after the first probes); make 4.4.1 is installed on the host. Kogen's readiness will be the first execution of the step file.) (source: request)

## Source comparison
- Addressed: `make -n check` prints the 4 commands in order (scenario "`make check` runs the listed checks in order").
- Addressed: first failure stops make, no later command runs, make exits non-zero (scenario "It stops at the first failure").
- Addressed: README.md names `make check` as the command to run before finishing a change (scenario "The README names it").
- Addressed: `.kogen/project.yaml` is unchanged (scenario "Nothing else changes"); the same scenario also requires the Makefile to declare `check`, so that it is red on the unchanged tree.
- Unchanged: the configured checks, setup, fix and acceptance commands, the existing README text and all tests.

## Tests
- `make -n check` prints the four commands in order, also when a file named `check` exists: scenario "`make check` runs the listed checks in order" runs make in the repository root and in a scratch directory (scenario)
- The first failure stops make with a non-zero status and no later command runs: scenario "It stops at the first failure" runs make with stand-in tools (scenario)
- README.md tells the reader to run `make check` before finishing a change: scenario "The README names it" (scenario)
- `.kogen/project.yaml` unchanged and the Makefile present: scenario "Nothing else changes" (scenario)
- The existing configured checks and tests keep passing unchanged: `format`, `compile`, `vet` and `go-test` (existing)

## Feasibility
- none
