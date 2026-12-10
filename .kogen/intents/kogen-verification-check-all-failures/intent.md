# Report every failing check in one make check run

Slug: kogen-verification-check-all-failures
Model: not applicable — the change is a stateless runner script whose output and exit status depend only on the commands it is given
Acceptance:
- .kogen/intents/kogen-verification-check-all-failures/acceptance.feature
- features/steps/kogen-verification-check-all-failures__steps.js

`make check` currently runs its four commands in one recipe, so it stops at the first failing command and hides later failures. After this change `make check` runs every one of those commands, in the same order, and keeps going after a command fails. The commands are the ones the Makefile lists today: `test -z "$(gofmt -l .)"`, `go build ./...`, `go vet ./...` and `GOFLAGS=-trimpath go test ./...`.

The runner is a script under `scripts/` in this repository, called from the Makefile. No new dependency is added.

After the last command the runner prints one summary block: the line `check summary:` and then one line per command, in order, `PASS <command>` or `FAIL <command>`. For each failed command the runner prints, above the summary, a line `== FAIL <command>` followed by that command's full output. The runner exits non-zero when any command failed and zero when all passed; `make check` exits with that status.

The old recipe (four separate recipe lines) is replaced by the runner call; nothing of it is kept.

## Decisions
- `make check` runs every command it runs today, in the same order, and keeps going after a command fails. (decision: D1, round 1) (evidence: Makefile) (source: request)
- After the last command the runner prints one summary block that starts with the line `check summary:` and then one line per command, `PASS <command>` or `FAIL <command>`; the full output of each failed command appears above the summary, under a line `== FAIL <command>`. (decision: D2, round 1) (evidence: Makefile) (source: request)
- `make check` exits non-zero when any command failed and zero when all passed. (decision: D3, round 1) (evidence: Makefile) (source: request)
- So that acceptance can run the runner on its own command list in a temporary directory without the repository's own tests, the runner is the POSIX sh script `scripts/check.sh`; the Makefile runs it as `sh scripts/check.sh` followed by the commands as separate arguments, one argument per command, each run with `sh -c` from the current directory. It adds no dependency. (decision: D4, round 1) (evidence: Makefile; .kogen/project.yaml) (assumption: the file name scripts/check.sh and the commands-as-arguments interface are the Shaper's choice; the request only says a script under scripts/ called from the Makefile) (source: request)
- Passing commands print nothing of their own output, and the failure blocks appear in command order; the request specifies output only for failed commands. (decision: D5, round 1) (assumption: owner accepts hiding passing output) (source: request)

## Source comparison
- Request Build 1 (run every command, same order, keep going): addressed by the acceptance scenarios "Later commands still run" and "All pass" (the real Makefile run end to end with stubbed go and gofmt).
- Request Build 2 (summary block, `== FAIL <command>` with output above the summary): addressed by "Two failures shown together".
- Request Build 3 (exit status): addressed by all three scenarios.
- Request Build 4 (script under scripts/, called from the Makefile, no new dependency): addressed by the runner script and the Makefile call; the "All pass" scenario runs the real Makefile.
- Request Check notes: the checks in `.kogen/project.yaml` are unchanged and `.kogen/project.yaml` is not edited. Acceptance does not run the repository's own tests.

## Tests
- Every command runs, in order, even after a command fails; the summary lists a PASS or FAIL line for each: scenario "Later commands still run" (scenario)
- Two failing commands are both listed as FAIL with their output under `== FAIL <command>` above the summary, and the run exits non-zero: scenario "Two failures shown together" (scenario)
- `make check` on the real Makefile exits zero and lists the four commands as PASS in order: scenario "All pass" (scenario)

## Feasibility
- none
