Feature: One make check entry point
  This feature covers the Makefile check target that runs the repository checks in one command.

  Scenario: `make check` runs the listed checks in order
    Given verification-make-check-entry: the repository root
    When verification-make-check-entry: make -n check is run in the repository root
    Then verification-make-check-entry: make succeeds and prints exactly these lines in order:
      | test -z "$(gofmt -l .)"         |
      | go build ./...                  |
      | go vet ./...                    |
      | GOFLAGS=-trimpath go test ./... |
    When verification-make-check-entry: make -n check is run in a scratch directory holding a copy of the Makefile and a file named "check"
    Then verification-make-check-entry: make succeeds and prints exactly these lines in order:
      | test -z "$(gofmt -l .)"         |
      | go build ./...                  |
      | go vet ./...                    |
      | GOFLAGS=-trimpath go test ./... |

  Scenario: It stops at the first failure
    Given verification-make-check-entry: a scratch directory where gofmt reports "bad.go" as unformatted
    When verification-make-check-entry: make check is run in that scratch directory holding a copy of the Makefile with the stand-in tools first on PATH
    Then verification-make-check-entry: make exits non-zero
    And verification-make-check-entry: the only command that ran is "gofmt -l ."

  Scenario: The README names it
    Given verification-make-check-entry: the repository root
    Then verification-make-check-entry: README.md has a line that tells the reader to run "make check" before finishing a change

  Scenario: Nothing else changes
    Given verification-make-check-entry: the repository root
    Then verification-make-check-entry: .kogen/project.yaml has the SHA-256 "ab94ec39453926eacfc8fada8af56ee668858ba0877d92572ef510d78b42c8b8"
    And verification-make-check-entry: the Makefile at the repository root declares the check target
