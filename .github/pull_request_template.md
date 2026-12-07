<!--
Thanks for the pull request. Read CONTRIBUTING.md and AGENTS.md first.
For a security problem, don't open a pull request: follow SECURITY.md.
-->

## What this changes and why

## Related issue

<!-- "Fixes #123", or "none". -->

## How you tested it

<!-- At least `make lint test test-race`. Say what else you ran, for example `make integration`. -->

## Safety checklist

<!-- Answer each line. AGENTS.md explains why each one matters. -->

- New path to the cluster: <!-- It must go through internal/kube/readonly, and the transport tests must cover it. -->
- New output field or new kind: <!-- Redaction must cover it, and the canary fixture must plant a canary in it. -->
- New dependency: <!-- Say why, and run `make vulncheck`. -->
- What this gives up for safety:

## User facing change

<!-- One line for CHANGELOG.md, or "none". -->

## AI usage

<!-- "Yes" or "no". If yes, say how you used AI. You're responsible for every line you submit. -->
