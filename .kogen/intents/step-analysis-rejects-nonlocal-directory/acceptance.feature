Feature: Pin refusal of non-local step directories
  This adds direct StepAnalysisIn regression tests only in verify/stepcheck_test.go.
  Use a temporary fixture with JavaScript step files and a nonempty scenario.
  The absolute input names a step directory in the fixture repository. The
  parent-traversal input is ../outside from the fixture repository to a sibling
  step directory within the temporary fixture. Both must yield nil own, nil
  files and nil texts, not merely slices of length zero.
  Read each outcome from one focused go test ./verify run. Disposable test-only
  overlays exercise the wrong outcomes without changing production code.

  Scenario: Absolute directory refused
    Then step-analysis-rejects-nonlocal-directory: the Go tests catch acceptance of the "absolute" directory and any non-nil result

  Scenario: Parent-traversal directory refused
    Then step-analysis-rejects-nonlocal-directory: the Go tests catch acceptance of the "parent-traversal" directory and any non-nil result

  Scenario: Local directory control unchanged
    Then step-analysis-rejects-nonlocal-directory: the existing ordering cases pass and the configured nested directory detects blanket refusal
