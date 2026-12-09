# Integrated default `poll()` baseline

The run used Go 1.27.5 at the [pinned source revision](../../upstream.env), the [integrated patch `22739bb2…`](repository-patch.sha256), and a [QNX 8.0.0 x86-64 guest](target.txt). The WSL2 host ran `go test -short -tags=timetzdata -json -count=1 -p=4 -timeout=240s -exec <QNX runner> std` with `GOMAXPROCS=4`, `GOOS=qnx`, `GOARCH=amd64`, `GOAMD64=v1`, `CGO_ENABLED=1`, and `CC=qnx-cc`. See the recorded [options](options.txt) and [Go environment](go-env.txt). No `qnxpulse` tag was set.

This run used the pre-v2 launcher with a manually prestarted SSH master and a 30-second SSH connection timeout. The QEMU disk was under WSL `/dev/shm`, with a roughly 2 GiB guest `/data` partition. [Fixture staging](staging.txt) took 736 seconds and succeeded. The launcher opened the raw JSON log on the WSL Linux filesystem after staging. The [original launcher checksums](launcher.sha256) were verified before regenerating the [retained table](summary.md) with the runner-aware reporter identified in [run provenance](run.txt). The [v2 runner check](../runner.txt) is independent of this baseline.

All **381** packages in the [manifest](packages.tsv) are accounted for: **237 passed, 10 failed**, 14 had no tests pass, and 120 had no test files. There were no build failures, classified runner failures, or missing results. The native output recorded **7,452 passes, 110 failures, and 470 skips** at the top level (including examples and fuzz seed drivers, but not subtests). [`go test` exited 1](exit-status.txt); complete accounting is not a suite pass. A timeout or an abrupt test-process exit can fail a package without emitting a top-level `fail` event.

## Failing packages

| Package | Observation |
| --- | --- |
| `go/build` | Native four-minute test timeout in `TestMultiplePackageImport`. |
| `go/types` | `ExampleScope` could not import `fmt` via an on-target `go` invocation; there is no native Go toolchain in the guest. |
| `net/http/cgi` | CGI child launches returned `ENOTSUP`. The handler sets `Cmd.Dir`, which is not supported by the port's explicit-descriptor spawn path. |
| `net/http/httptest` | Native four-minute test timeout in `ExampleServer`. The eight-package pulse result is a separate run, not a controlled poller comparison. |
| `os` | Root confinement returned `ENOTSUP`, children needing an explicit working directory could not start, and deep-path cases hit `ENAMETOOLONG`. |
| `os/exec` | Credential and explicit/implicit working-directory cases could not spawn the child (`ENOTSUP`). |
| `runtime` | `TestPhysPageSize` observed `mmap` accepting half-page alignment (2 KiB) that the test expected it to reject. `TestTracebackSystem` tried to open a build-host absolute source path that did not exist in the guest. |
| `runtime/pprof`, `net/http/pprof` | The text heap profile panicked in `addMaxRSS`. Both reproduced cases [passed with a separate profiling patch](../pprof-followup.txt) that omits unsupported peak RSS. That patch was not part of this run. |
| `syscall` | The two directory-entry tests got `EISDIR` from `syscall.readdir`; `TestOpenFileLimit` got `EMFILE`. |

Keep these totals separate from the [earlier default run](../std-default-previous/notes.md) and the [pulse selection](../std-pulse/notes.md).
