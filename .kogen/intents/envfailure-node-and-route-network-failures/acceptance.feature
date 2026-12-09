Feature: EnvFailure recognises Node and no-route network failures
  This feature checks that the wording Node and npm print for a failed lookup or a timed-out socket, and the wording Go prints when there is no route to the host, is an environment failure, and that such text logged inside a failing Go test is not.

  Scenario: Npm lookup failure
    When envfailure-node-and-route-network-failures: EnvFailure receives status 1 and output "npm ERR! code EAI_AGAIN\nnpm ERR! errno EAI_AGAIN\nnpm ERR! request to https://registry.npmjs.org/cucumber failed, reason: getaddrinfo EAI_AGAIN registry.npmjs.org\n"
    Then envfailure-node-and-route-network-failures: its environment failure is true with line "npm ERR! request to https://registry.npmjs.org/cucumber failed, reason: getaddrinfo EAI_AGAIN registry.npmjs.org"

  Scenario: Socket timeout reported from a later line
    When envfailure-node-and-route-network-failures: EnvFailure receives status 1 and output "added 0 packages\n  Error: connect ETIMEDOUT 104.16.0.35:443  \n"
    Then envfailure-node-and-route-network-failures: its environment failure is true with line "Error: connect ETIMEDOUT 104.16.0.35:443"

  Scenario: Go dial with no route
    When envfailure-node-and-route-network-failures: EnvFailure receives status 1 and output "go: downloading example.com/m v1.0.0\ndial tcp 10.0.0.1:443: connect: no route to host\n"
    Then envfailure-node-and-route-network-failures: its environment failure is true with line "dial tcp 10.0.0.1:443: connect: no route to host"

  Scenario: Logged network text in a failing test
    When envfailure-node-and-route-network-failures: EnvFailure receives status 1 and output "--- FAIL: TestFetch (0.00s)\n    fetch_test.go:9: connect ETIMEDOUT and no route to host and getaddrinfo EAI_AGAIN\nFAIL\nexit status 1\nFAIL\texample.com/m\t0.002s\n"
    Then envfailure-node-and-route-network-failures: its environment failure is false with line ""
