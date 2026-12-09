Feature: Dependency download network failures are environment failures
  This feature checks that EnvFailure reports a network error from fetching dependencies as an environment failure, only for a nonzero status and only outside the output of a failing test.

  Scenario: A failed name lookup is reported as an environment failure. Given status 1 and a no such host line
    When network-failure-is-environment-failure: EnvFailure receives status 1 and output "dial tcp: lookup proxy.golang.org: no such host\n"
    Then network-failure-is-environment-failure: its environment failure is true with line "dial tcp: lookup proxy.golang.org: no such host"
    When network-failure-is-environment-failure: EnvFailure receives status 1 and output "dial tcp: lookup registry.npmjs.org: no such host\n"
    Then network-failure-is-environment-failure: its environment failure is true with line "dial tcp: lookup registry.npmjs.org: no such host"
    When network-failure-is-environment-failure: EnvFailure receives status 1 and output "go: downloading example.com/m v1.0.0\n  dial tcp: lookup proxy.golang.org: no such host  \ndial tcp: lookup registry.npmjs.org: no such host\n"
    Then network-failure-is-environment-failure: its environment failure is true with line "dial tcp: lookup proxy.golang.org: no such host"

  Scenario: A dial timeout is reported as an environment failure. Given status 1 and an unindented i/o timeout line
    When network-failure-is-environment-failure: EnvFailure receives status 1 and output 'Get "https://proxy.golang.org/x/@v/list": dial tcp 142.250.0.1:443: i/o timeout\n'
    Then network-failure-is-environment-failure: its environment failure is true with line 'Get "https://proxy.golang.org/x/@v/list": dial tcp 142.250.0.1:443: i/o timeout'
    When network-failure-is-environment-failure: EnvFailure receives status 1 and output "read tcp 10.0.0.2:5000->10.0.0.9:443: connection reset by peer\n"
    Then network-failure-is-environment-failure: its environment failure is true with line "read tcp 10.0.0.2:5000->10.0.0.9:443: connection reset by peer"
    When network-failure-is-environment-failure: EnvFailure receives status 1 and output 'Get "https://proxy.golang.org/x/@v/list": net/http: TLS handshake timeout\n'
    Then network-failure-is-environment-failure: its environment failure is true with line 'Get "https://proxy.golang.org/x/@v/list": net/http: TLS handshake timeout'
    When network-failure-is-environment-failure: EnvFailure receives status 1 and output "dial tcp 127.0.0.1:3128: connect: connection refused\n"
    Then network-failure-is-environment-failure: its environment failure is true with line "dial tcp 127.0.0.1:3128: connect: connection refused"

  Scenario: A passing check that prints a network error is not an environment failure. Given status 0 and a no such host line
    When network-failure-is-environment-failure: EnvFailure receives status 0 and output "dial tcp: lookup proxy.golang.org: no such host\n"
    Then network-failure-is-environment-failure: its environment failure is false with line ""

  Scenario: A network error quoted by a failing test is not an environment failure. Given status 1 and a failing test that quotes the error
    When network-failure-is-environment-failure: EnvFailure receives status 1 and output '--- FAIL: TestFetch (0.00s)\n    fetch_test.go:14: want error containing "no such host", got nil\nFAIL\n'
    Then network-failure-is-environment-failure: its environment failure is false with line ""
    When network-failure-is-environment-failure: EnvFailure receives status 1 and output '--- FAIL: TestFetch (0.00s)\n    fetch_test.go:14: want error containing "no such host", got nil\nFAIL\ndial tcp: lookup proxy.golang.org: no such host\n'
    Then network-failure-is-environment-failure: its environment failure is true with line "dial tcp: lookup proxy.golang.org: no such host"
