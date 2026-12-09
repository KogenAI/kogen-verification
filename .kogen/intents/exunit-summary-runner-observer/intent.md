# Recognize the ExUnit summary in runner feedback

Slug: exunit-summary-runner-observer
Model: not applicable — runnerObserver is a stateless function of one failed step's message
Acceptance:
- .kogen/intents/exunit-summary-runner-observer/acceptance.feature
- features/steps/exunit-summary-runner-observer__steps.js
- features/steps/exunit-summary-runner-observer__driver/main.go

runnerObserver in verify/runnerobserver.go must also read the ExUnit summary line ("N tests, N failures", optionally followed by ", N invalid", ", N skipped" or ", N excluded"; "1 test, 1 failure" in the singular) in a failed step's message, so that a shaped observer that fails on a green ExUnit run is named, and a run whose tests were invalidated (for example by a failing setup_all callback, counted in the invalid figure and never executed) is not told apart from a real pass by silence. Today such a message gets an empty result. The change is confined to verify/runnerobserver.go and four table cases added to TestRunnerObserver in verify/runnerobserver_test.go. The minitest recognition, the name-filter recognition and the call from verify/report.go are unchanged; nothing is removed and no setting is added.

The result for the last ExUnit summary in the message: a summary with no failure, no invalid test and at least one test is the passing-run sentence the minitest case already uses, `the step failed although the test runner reported a passing run: ` followed by the summary text; a summary with no failure and N invalid tests is `the test runner invalidated N tests so they did not run: ` followed by the summary text; any summary with a failure is empty.

## Decisions
- The passing ExUnit summary "12 tests, 0 failures" gives `the step failed although the test runner reported a passing run: 12 tests, 0 failures`, the sentence of the existing minitest case. (evidence: verify/runnerobserver.go; verify/runnerobserver_test.go) (source: request)
- The summary "5 tests, 0 failures, 3 invalid" gives `the test runner invalidated 3 tests so they did not run: 5 tests, 0 failures, 3 invalid`; it names the invalidated count, quotes the summary and does not say the run passed. The exact invalidation wording is the Shaper's choice, pinned by the unit case and checked in acceptance only for the count, the quoted summary and the absence of "passing run". (evidence: verify/runnerobserver.go) (assumption: the user accepts this wording for the invalidation sentence) (source: request)
- The last ExUnit summary in the message decides the result, the same rule as for minitest, and the singular "1 failure" is read as a summary: "7 tests, 1 failure" followed by "7 tests, 0 failures" quotes the later one. (evidence: verify/runnerobserver.go; verify/runnerobserver_test.go) (source: request)
- A summary with a nonzero failure count, for example "4 tests, 2 failures", gives an empty result: a failing run is not a runner-observer mistake. When the failure count is nonzero the invalid count does not change that. (evidence: verify/runnerobserver.go) (source: request)
- ExUnit is read only when the message holds no minitest summary, so a message with a minitest summary behaves exactly as before. (evidence: verify/runnerobserver.go; verify/runnerobserver_test.go) (assumption: a message holds at most one runner's summaries, so which runner wins when both appear is unspecified) (source: request)
- A summary with zero tests, or with skipped or excluded tests and no failure or invalid test, gets an empty result, as a minitest summary with a skip does: only a run that executed at least one test and skipped or excluded none is reported as passing. (evidence: verify/runnerobserver.go; verify/runnerobserver_test.go) (assumption: the request names only the four cases and does not say how skipped, excluded or zero-test summaries are treated) (source: request)
- Acceptance reaches runnerObserver through its real caller: a small driver program under features/steps/exunit-summary-runner-observer__driver builds a one-scenario Cucumber Messages report whose only step FAILED with the given message, runs verify.Account on it and prints the failing scenario's RunnerObserver, which the step file compiles once on first use, as the README requires of step code. (evidence: verify/report.go; features/steps/gaps/main.go; verify/helper_report_test.go; README.md) (source: request)

## Source comparison
- Addressed: "12 tests, 0 failures" gives the passing-run sentence (acceptance scenario 1).
- Addressed: "5 tests, 0 failures, 3 invalid" names 3 invalidated tests and does not report a pass (acceptance scenario 2).
- Addressed: "7 tests, 1 failure" followed by "7 tests, 0 failures" quotes the later summary (acceptance scenario 3).
- Addressed: "4 tests, 2 failures" gives an empty result (acceptance scenario 4).
- Unchanged: the minitest summary, the name-filter result and the call in verify/report.go.

## Tests
- The four ExUnit summaries (passing, invalid, last-wins with the singular spelling, failing): add four cases to the table of TestRunnerObserver in verify/runnerobserver_test.go (unit)
- Skipped, excluded and zero-test ExUnit summaries give an empty result: add table cases to TestRunnerObserver in verify/runnerobserver_test.go (unit)
- The four requested behaviors through the real accounting of a failed step: acceptance.feature runs verify.Account through the driver (scenario)
- The existing minitest and name-filter cases keep passing unchanged: the existing TestRunnerObserver cases (existing)

## Feasibility
- none
