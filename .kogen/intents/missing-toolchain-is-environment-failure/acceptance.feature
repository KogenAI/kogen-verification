Feature: A missing build tool is an environment failure
  This feature checks that verify.EnvFailure reports a command the shell or the process launcher could not find.

  Scenario: A check result with status 127 whose output is the single line `sh: 1: cargo: command not found` (also `bash: line 1: cargo: command not found`)
    When missing-toolchain-is-environment-failure: EnvFailure receives status 127 and output 'sh: 1: cargo: command not found'
    Then missing-toolchain-is-environment-failure: its environment failure is true with line 'sh: 1: cargo: command not found'
    When missing-toolchain-is-environment-failure: EnvFailure receives status 127 and output 'bash: line 1: cargo: command not found'
    Then missing-toolchain-is-environment-failure: its environment failure is true with line 'bash: line 1: cargo: command not found'
    When missing-toolchain-is-environment-failure: EnvFailure receives status 127 and output '  sh: 1: mise: command not found  \n'
    Then missing-toolchain-is-environment-failure: its environment failure is true with line 'sh: 1: mise: command not found'

  Scenario: A check result with status 1 whose output is `exec: "cargo": executable file not found in $PATH` after some ordinary compiler output lines
    When missing-toolchain-is-environment-failure: EnvFailure receives status 1 and output 'main.go:3:1: syntax error\ncompiling ./pkg\nexec: "cargo": executable file not found in $PATH\n'
    Then missing-toolchain-is-environment-failure: its environment failure is true with line 'exec: "cargo": executable file not found in $PATH'

  Scenario: A check result with status 1 whose output has a failing Go test line beginning `--- FAIL:` followed by the indented test log line `    helper_test.go:12: sh: cargo: command not found`, then `FAIL`
    When missing-toolchain-is-environment-failure: EnvFailure receives status 1 and output '--- FAIL: TestHelper (0.00s)\n    helper_test.go:12: sh: cargo: command not found\nFAIL\n'
    Then missing-toolchain-is-environment-failure: its environment failure is false with line ''

  Scenario: A check result with status 0 whose output contains `bash: cargo: command not found`
    When missing-toolchain-is-environment-failure: EnvFailure receives status 0 and output 'bash: cargo: command not found\n'
    Then missing-toolchain-is-environment-failure: its environment failure is false with line ''
