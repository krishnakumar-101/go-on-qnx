# Integrated default `poll()` baseline

The run used Go 1.27.5 at the [pinned source revision](../../upstream.env), the [integrated patch `0234927d…`](repository-patch.sha256), and a [QNX 8.0.0 x86-64 guest](target.txt). The WSL2 host ran `go test -short -tags=timetzdata -json -count=1 -p=4 -timeout=240s -exec <QNX runner> std` with `GOOS=qnx`, `GOARCH=amd64`, `GOAMD64=v1`, `CGO_ENABLED=1`, and `CC=qnx-cc`. See the recorded [options](options.txt) and [Go environment](go-env.txt). No `qnxpulse` tag was set.

All **381** packages in the [manifest](packages.tsv) are accounted for: **241 passed, 6 failed**, 14 had no tests pass, and 120 had no test files. There were no build failures, classified runner failures, or missing results. The native output recorded **7,508 passes, 88 failures, and 477 skips** at the top level (including examples and fuzz seed drivers, but not subtests). [`go test` exited 1](exit-status.txt); complete accounting is not a suite pass.

Compared with the earlier 237/261 baseline, `net/http/cgi` (32/32), `os/exec` (39/39), `net/http/pprof` (3/3), `go/build`, and `net/http/httptest` now pass after adding `fork()`/`execve()` support for `Cmd.Dir` and `Credential`, integrating the `pprof` `addMaxRSS` fix, and removing dead QNX 6.5/BB10/`io-pkt` code.

## Failing packages

| Package | Observation |
| --- | --- |
| `go/printer` | `TestFiles` hit its 10s wall-clock `running too slowly` threshold under `-p=4` CPU load. |
| `go/types` | `ExampleScope` could not import `fmt` via an on-target `go` invocation; there is no native Go toolchain in the guest. |
| `os` | 78 failures, mostly `TestRoot*` (`os.OpenRoot` returns `ENOTSUP`) and deep-path cases hitting `ENAMETOOLONG`. |
| `runtime` | `TestPhysPageSize` observed `mmap` accepting half-page alignment (2 KiB) that the test expected it to reject. `TestTracebackSystem` tried to open a build-host absolute source path that did not exist in the guest. |
| `runtime/pprof` | `TestMemoryProfiler` passed; the four `TestCPUProfile*` tests collected 0 `SIGPROF` samples from `setitimer(ITIMER_PROF)`. |
| `syscall` | `TestDirent` and `TestDirentRepeat` got `EISDIR` from `ReadDirent` (directory opened without `O_DIRECTORY`); `TestOpenFileLimit` got `EMFILE`. |

Keep these totals separate from the [earlier default run](../std-default-previous/notes.md) and the [pulse full-suite run](../std-pulse/notes.md).
