# Test refusal of non-local step directories

Slug: step-analysis-rejects-nonlocal-directory
Model: not applicable — the tests pin a stateless validation result
Acceptance:
- .kogen/intents/step-analysis-rejects-nonlocal-directory/acceptance.feature
- features/steps/step-analysis-rejects-nonlocal-directory__steps.js

Add direct regression coverage for the existing `StepAnalysisIn` refusal of non-local configured step directories. Only `verify/stepcheck_test.go` may change in Build. No production behavior, API, or configuration is changed or replaced. Request evidence: ev-50359419.

## Decisions
- Call `StepAnalysisIn(root, stepsDir, intent, scenarios)` directly, exercising the existing `filepath.IsLocal` refusal without changing it. The contract tests do not exercise that refusal. (evidence: verify/stepcheck.go; contract/contract_test.go) (source: request)
- Put the new cases next to `TestStepAnalysisOrdering` in `verify/stepcheck_test.go` and leave the existing cases and assertions unchanged. Populate the temporary fixture with step files and supply an Intent with an owned step file and a scenario with a step, so acceptance of a rejected directory has data to return. Assert nil separately for own, files and texts; an empty non-nil slice does not satisfy refusal. (evidence: verify/stepcheck_test.go; verify/stepcheck.go) (source: request)
- Read outcomes from `go test ./verify` output. Every Then step judges with `node:assert/strict` (`assert.ok`, `assert.strictEqual`, `assert.match`), never with a thrown Error. (source: request)
- The acceptance runner discovers which Go tests exist in the affected file at run time; it does not require any new test name or nesting inside the existing test. Use a single verbose uncached compilation and disposable `-overlay` and `-exec` proof runs to distinguish the requested coverage from plausible wrong builds without delivering production edits. This is a harness choice, not a Build interface. (evidence: verify/stepcheck_test.go; README.md; .kogen/project.yaml) (source: request)
- Private harness choices only: `KOGEN_NONLOCAL_STEP_PROOF` selects the temporary proof mode; `STEP_ANALYSIS_GO_RESULTS` frames child Go test output in the command output. The mode labels `absolute`, `parent-traversal`, `original`, and `reject-configured`, with `accept`, `own`, `files`, and `texts` suffixes on non-local mutations, are internal to the step file. Bound the Go command to 105000 ms, each test-binary invocation to 5000 ms, and the Cucumber Then steps to 115000 ms within the project's 120-second step limit. None of these literals is an expectation on Build. (evidence: README.md) (assumption: The README establishes the 120-second outer limit, but neither it nor the request establishes the private literals or exact inner timeout budgets.) (source: request)

## Source comparison
- Addressed: ev-50359419 and request items 1–2 map to `Absolute directory refused` and `Parent-traversal directory refused` in `acceptance.feature`. The direct Go tests use a populated temporary fixture and require nil own, nil files and nil texts. Acceptance checks that the tests detect both accepting either directory and returning only a non-nil component.
- Addressed: request item 3 maps to `Local directory control unchanged`. The original `TestStepAnalysisOrdering` cases, including configured nested directory, stay unchanged and pass; the proof for blanket refusal must fail the configured nested case. All outcomes are read from `go test ./verify` output.
- Addressed: the request's test-only scope is a Build boundary; the proof mutations of `StepAnalysisIn` are isolated acceptance overlays, not deliverable edits. The owned step file uses strict assertions for all Then judgments.
- Omitted: none. Conflicting: none. Superseded: none.

## Tests
- Absolute configured step directory returns three nil slices: add a direct `StepAnalysisIn` case in `verify/stepcheck_test.go` using a populated temporary fixture (regression)
- Parent traversal out of the repository returns three nil slices: add a direct `StepAnalysisIn` case in `verify/stepcheck_test.go` using a populated temporary fixture (regression)
- Local analysis is unchanged: retain all existing `TestStepAnalysisOrdering` cases and assertions (existing)

## Feasibility
- Probed Go 1.27.2 and Node v24.21.0. The unchanged ordering test passed in verbose output with all three subtests (exit 0, 5.3 s), and the suite of tests in the affected file also passed (exit 0, 5.8 s). A separate probe confirmed `go test -exec` relays the wrapper's output and the real test's verbose output (exit 0, 9.9 s).
- Generated formatted control overlays (exit 0, 0.1 s each). The good fixture adds the cases in a standalone adjacent Go test; the observer accepted its real Go output (exit 0, 7.4 s) and rejected the three targeted bad fixtures for missing absolute files assertion, missing parent-traversal texts assertion, and missing local configured case (exit 1, 19.3 s).
- evidence: {"id":"nonlocal-step-test-observer","kind":"observer","inputs":[".kogen/intents/step-analysis-rejects-nonlocal-directory/controls.json","verify/stepcheck.go","verify/stepcheck_test.go"],"observers":["features/steps/step-analysis-rejects-nonlocal-directory__steps.js"],"checks":[{"name":"good","command":"node features/steps/step-analysis-rejects-nonlocal-directory__steps.js good","exit":0,"output":"observer accepted\n"},{"name":"bad","command":"node features/steps/step-analysis-rejects-nonlocal-directory__steps.js bad","exit":1,"output":"observer rejected\n"}]}
