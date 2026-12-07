# Contributing to kray

Thanks for your interest in kray. Bug reports, wrong causes, and pull requests are all welcome.

For a security problem, or a secret value that kray showed, follow [SECURITY.md](SECURITY.md). Don't open a public issue.

Everyone who takes part follows the [Code of Conduct](CODE_OF_CONDUCT.md).

## Please do

- Search the [issues](https://github.com/groundcover-com/kray/issues) before you open a new one.
- Open a [bug report](https://github.com/groundcover-com/kray/issues/new?template=bug-report.yaml) when kray fails or prints something wrong.
- Open a [wrong cause report](https://github.com/groundcover-com/kray/issues/new?template=wrong-cause.yaml) when kray names the wrong cause, or no cause, for a problem in your cluster.
- Open an issue to propose a change before you write a large pull request.
- Read [AGENTS.md](AGENTS.md) before you change code. Its rules and workflow apply to people and agents alike.

## Please don't

- Open a pull request that adds a write, an exec, a port forward, a proxy call, a Secret read, a listening port, or a network call outside the cluster. kray won't accept it. See [the rules](AGENTS.md#the-rules-that-do-not-bend).
- Add a seventh tool without an issue that a maintainer agreed to first.
- Paste a real secret, token, or kubeconfig into an issue or a pull request. Replace it with a fake value of the same shape.

## Build and test

You need Go 1.26 or newer.

```bash
make lint test test-race build
```

The binary is `bin/kray`. The kind integration test also needs Docker and kind:

```bash
make kind-up
```

```bash
make integration
```

```bash
make kind-down
```

[Testing](docs/testing.md) says what each test proves. The [review guide](docs/review-guide.md) gives the reading order of the code.

## Submit a pull request

1. Branch off the latest `main`.
2. Write the failing test first. For safety behavior, that's usually a case in the canary harness (`test/harness`) or a transport case in `internal/kube/readonly`.
3. Make the change in small commits. Each commit has its tests.
4. Run `make lint test test-race`.
5. Open the pull request and answer the safety checklist in the template.
6. When users will notice the change, describe it in [CHANGELOG.md](CHANGELOG.md).

Name the branch, the commits, and the pull request after what the change does.

## License

kray is licensed under the [Apache License 2.0](LICENSE). By contributing, you agree that your contributions are licensed under it too.
