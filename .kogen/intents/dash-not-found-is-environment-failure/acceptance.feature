Feature: EnvFailure recognises the dash shell's not-found line
  This feature checks that the dash wording of a missing command is an environment failure, and that other not-found text is not.

  Scenario: A check exits with status 127 and prints `sh: 1: cargo: not found`
    When dash-not-found-is-environment-failure: EnvFailure receives status 127 and output "sh: 1: cargo: not found\n"
    Then dash-not-found-is-environment-failure: its environment failure is true with line "sh: 1: cargo: not found"

  Scenario: A check exits with status 2 after compiler output and then prints `sh: 1: ./gradlew: not found` on its own line
    When dash-not-found-is-environment-failure: EnvFailure receives status 2 and output "main.go:3:1: syntax error\nsh: 1: ./gradlew: not found\nbuild failed\n"
    Then dash-not-found-is-environment-failure: its environment failure is true with line "sh: 1: ./gradlew: not found"

  Scenario: A failing Go test prints `--- FAIL: TestHelper (0.00s)`, then an indented line `helper_test.go:12: sh: 1: cargo: not found`, then `FAIL`, with status 1
    When dash-not-found-is-environment-failure: EnvFailure receives status 1 and output "--- FAIL: TestHelper (0.00s)\n    helper_test.go:12: sh: 1: cargo: not found\nFAIL\n"
    Then dash-not-found-is-environment-failure: its environment failure is false with line ""

  Scenario: A check exits with status 1 and prints `open testdata/golden/accounts.json: file not found`
    When dash-not-found-is-environment-failure: EnvFailure receives status 1 and output "open testdata/golden/accounts.json: file not found\n"
    Then dash-not-found-is-environment-failure: its environment failure is false with line ""
