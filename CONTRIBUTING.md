# Contributing to RavenSRC Wings

We welcome documentation fixes, bug reports, tests and code changes. Please read the [code of conduct](CODE_OF_CONDUCT.md). Report suspected vulnerabilities privately using [SECURITY.md](SECURITY.md).

## Report a bug or propose a change

Search [Wings issues](https://github.com/RavenSRC/Wings/issues) first. For a bug, include the Wings and Panel versions, Linux distribution, Docker version, installation method and the smallest set of steps that reproduces it. Explain what you expected and what happened. Remove tokens, player data, addresses and signed URLs from logs. Never post a node configuration.

For a change to the Panel protocol, storage format or configuration, describe the compatibility impact before starting work. Link any related Panel issue so reviewers can follow both sides of the change.

## Work on a change

1. Create a topic branch from `develop`. See [BUILDING.md](BUILDING.md) for the Linux toolchain, build and test commands.
2. Keep unrelated formatting and dependency changes separate. Format changed Go files with `gofmt`. Add a regression test for a bug and show that it fails before the fix.
3. Exercise affected node operations on a disposable host. If a change touches storage, check existing data paths and permissions. If it touches the API, check the corresponding action in Panel.
4. Open a pull request against `develop`. Explain the user-visible change, test results, any checks you could not run, and how operators can upgrade or roll back.

Review and understand every change you submit, including generated code. Write the report and pull request in your own words.
