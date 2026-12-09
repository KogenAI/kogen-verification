Feature: EnvFailure recognises name-resolution and unreachable-network failures
  This feature checks that the wording curl, pip, apt and npm print when the host has no network is an environment failure, and that such text logged inside a failing Go test is not.

  Scenario: Curl name lookup failure
    When envfailure-name-resolution-network-failures: EnvFailure receives status 6 and output "curl: (6) Could not resolve host: proxy.golang.org\n"
    Then envfailure-name-resolution-network-failures: its environment failure is true with line "curl: (6) Could not resolve host: proxy.golang.org"

  Scenario: Package manager name server failure
    When envfailure-name-resolution-network-failures: EnvFailure receives status 100 and output "Reading package lists...\n  Temporary failure in name resolution  \nE: Failed to fetch\n"
    Then envfailure-name-resolution-network-failures: its environment failure is true with line "Temporary failure in name resolution"

  Scenario: Host with no route out
    When envfailure-name-resolution-network-failures: EnvFailure receives status 1 and output "dial tcp 10.0.0.1:443: connect: Network is unreachable\n"
    Then envfailure-name-resolution-network-failures: its environment failure is true with line "dial tcp 10.0.0.1:443: connect: Network is unreachable"

  Scenario: Network line after a failed test block
    When envfailure-name-resolution-network-failures: EnvFailure receives status 1 and output "--- FAIL: TestX (0.00s)\n    x_test.go:9: Could not resolve host\nFAIL\nnpm ERR! Temporary failure in name resolution\n"
    Then envfailure-name-resolution-network-failures: its environment failure is true with line "npm ERR! Temporary failure in name resolution"
