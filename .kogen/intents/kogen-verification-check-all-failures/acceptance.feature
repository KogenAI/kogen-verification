Feature: make check reports every failing check in one run
  This feature runs the check runner script on its own command lists in temporary directories, and the real Makefile with stub go and gofmt tools.

  Scenario: All pass
    Given kogen-verification-check-all-failures: stub go and gofmt tools that succeed
    When kogen-verification-check-all-failures: make check runs in the repository
    Then kogen-verification-check-all-failures: the run exits with status zero
    And kogen-verification-check-all-failures: the summary lists every command as PASS in order:
      """
      check summary:
      PASS test -z "$(gofmt -l .)"
      PASS go build ./...
      PASS go vet ./...
      PASS GOFLAGS=-trimpath go test ./...
      """

  Scenario: Two failures shown together
    Given kogen-verification-check-all-failures: an empty temporary directory
    When kogen-verification-check-all-failures: the runner script runs these commands:
      """
      echo fine-one
      echo boom-one; exit 1
      echo fine-two
      echo boom-two >&2; exit 2
      """
    Then kogen-verification-check-all-failures: the run exits with a non-zero status
    And kogen-verification-check-all-failures: the output above the summary shows "== FAIL echo boom-one; exit 1" followed by "boom-one"
    And kogen-verification-check-all-failures: the output above the summary shows "== FAIL echo boom-two >&2; exit 2" followed by "boom-two"
    And kogen-verification-check-all-failures: the summary lists both failures and the passes in order:
      """
      check summary:
      PASS echo fine-one
      FAIL echo boom-one; exit 1
      PASS echo fine-two
      FAIL echo boom-two >&2; exit 2
      """

  Scenario: Later commands still run
    Given kogen-verification-check-all-failures: an empty temporary directory
    When kogen-verification-check-all-failures: the runner script runs these commands:
      """
      false
      touch ran-later
      echo done
      exit 4
      """
    Then kogen-verification-check-all-failures: the run exits with a non-zero status
    And kogen-verification-check-all-failures: the file "ran-later" exists in the temporary directory
    And kogen-verification-check-all-failures: the summary lists a result for every command in order:
      """
      check summary:
      FAIL false
      PASS touch ran-later
      PASS echo done
      FAIL exit 4
      """
