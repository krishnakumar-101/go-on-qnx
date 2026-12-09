# `qnxpulse` package selection

This is the eight-package run on the integrated `22739bb2…` patch, not a full standard-library run. The [manifest](packages.tsv) and [report](summary.md) account for all eight packages: seven passed and `os` failed. Staging succeeded and `go test` returned 1. The run used the pre-v2 runner with an SSH master started before testing; the table was regenerated with the runner-aware reporter from verified raw events. See [run provenance](run.txt), [options](options.txt), and the [original launcher checksums](launcher.sha256).

All 80 failing top-level outcomes came from `os`: 76 exercised `os.OpenRoot` or related APIs that returned `ENOTSUP`, two needed an explicit child working directory, and two exceeded QNX's path length limit. None of the seven other packages recorded a failing top-level outcome. The tests were not skipped or rewritten to hide these limits.
