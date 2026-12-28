# Contributing to tar

Thanks for helping! tar is BinX's package for tar archives, read and written in memory or as a stream.

## Reporting a problem or an idea

Questions and open-ended ideas go to the [discussions board](https://github.com/orgs/binx-lang/discussions), shared by every BinX repository. For a bug or a concrete change, use the issue forms: they ask for what's needed to act on it (the archive, or the program that makes it, what you expected, `binx --version`). Search the issues first; it may already be there. A security problem (a crash, a hang or endless memory on a hostile archive, a name that is said to stay inside a folder and doesn't) goes to GitHub's private [Report a vulnerability](https://github.com/binx-packages/tar/security/advisories/new) form, never a public issue.

## Pull requests

Every change comes with a test, and `./test.sh` passes: it runs the tests and requires every line of the package to run. Format with `binx fmt`, and say what changed in the README.

Two rules come before all others. **An archive from a stranger can do nothing but fail**: every size it says is checked before it's used, and nothing takes more memory than the settings allow. And **the package needs no permission**: `binx check --permissions tar.bx` says that nothing reaches files or the network. What looks at a disk belongs in [tarball](https://github.com/binx-packages/tarball).

- A change to `reading/` also runs with more random damage: `binx test tests/hostile_test.bx --seeds 200 --timeout 60000`.
- A change to `writing/` runs `tools/check/check.sh 3000`: Go, Python, GNU tar, bsdtar and busybox read what the package wrote. It needs Docker.
- A change that touches speed comes with the numbers of `bench/run.sh` before and after.

`tests/data/` is written by `tools/archives/make.sh`. Don't edit it by hand.

For anything bigger than a fix, open an issue first. One pull request per change.

Everything else (how to behave, what makes a good change) is in the [BinX contributing guide](https://github.com/binx-lang/compiler/blob/main/CONTRIBUTING.md).

## License of contributions

This repository is licensed under the [Apache License, Version 2.0](LICENSE). By sending a pull request, you agree that your contribution is licensed the same way (section 5 of the license), including its patent grant. Only send code you wrote yourself, or code whose license allows it.
