# Security policy

## Reporting a vulnerability

Please report suspected vulnerabilities through GitHub's private vulnerability
reporting on this repository. Do not open a public issue for an unfixed
vulnerability.

Include the affected component, the version or commit, and a reproduction if
you have one.

## Scope

This project implements cryptographic protocols. Findings that matter most:

- A path where the sidecar negotiates a weaker group than the policy
  requires.
- A path where an identity signature verifies against the wrong key or the
  wrong document.
- A path where the scanner reports a post-quantum endpoint that is not one.
