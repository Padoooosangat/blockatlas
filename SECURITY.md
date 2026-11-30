# Security Policy

## Supported Versions

This fork is maintained on a best-effort basis. Only the latest commit on
`master` receives security fixes.

| Version         | Supported          |
| --------------- | ------------------ |
| `master` (HEAD) | :white_check_mark: |
| Anything older  | :x:                |

The upstream project (`trustwallet/blockatlas`) is no longer maintained and
does not receive security updates.

## Reporting a Vulnerability

Please **do not** open a public issue for security problems.

Report privately through GitHub:
**Security** tab → **Report a vulnerability**
(GitHub private vulnerability reporting).

Please include:

- affected component (service, platform/coin, endpoint)
- steps to reproduce or a proof of concept
- impact and any suggested fix

What to expect:

| Step                     | Target time        |
| ------------------------ | ------------------ |
| Acknowledgement          | within 7 days      |
| Initial assessment       | within 14 days     |
| Fix or mitigation plan   | within 30 days for confirmed high/critical issues |

If a report is declined, you will get an explanation. Accepted reports are
credited in the fix unless you ask otherwise.

## Automated Checks

- `govulncheck` runs on every pull request and push to `master`.
- Dependabot opens weekly update PRs for Go modules, GitHub Actions and
  Docker base images.
