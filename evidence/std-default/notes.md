# Integrated default `poll()` baseline

The run used Go 1.27.5 at the [pinned source revision](../../upstream.env), the [integrated patch](repository-patch.sha256), and a [QNX 8.0.0 x86-64 guest](target.txt). The WSL2 host ran `go test -short -tags=timetzdata -json -count=1 -p=2 -timeout=240s -exec <QNX runner> std` with `GOOS=qnx`, `GOARCH=amd64`, `GOAMD64=v1`, `CGO_ENABLED=1`, and `CC=qnx-cc`. See the recorded [options](options.txt) and [Go environment](go-env.txt). No `qnxpulse` tag was set.

All **381** packages in the [manifest](packages.tsv) are accounted for: **244 passed, 3 failed**, 14 had no tests pass, and 120 had no test files. There were no build failures, classified runner failures, or missing results. The native output recorded **7,555 passes, 79 failures, and 478 skips** at the top level (including examples and fuzz seed drivers, but not subtests). [`go test` exited 1](exit-status.txt); complete accounting is not a suite pass.

Compared with the earlier 237/261 baseline, `net/http/cgi` (32/32), `os/exec` (39/39), `net/http/pprof` (3/3), `runtime/pprof` (16/16), `syscall` (22/22), `go/build`, `go/printer` (22/22), and `net/http/httptest` all pass after adding `fork()`/`execve()` support for `Cmd.Dir` and `Credential`, integrating the `pprof` `addMaxRSS` fix, implementing `timer_create(CLOCK_PROCESS_CPUTIME_ID)` for `SIGPROF`, implementing `ReadDirent` via `fdopendir`/`readdir_r`/`telldir`/`seekdir` + `O_DIRECTORY` in `syscall.Open`, enforcing `_MAP_FIXED` page alignment in `mmap`, and removing dead QNX 6.5/BB10/`io-pkt` code.

## Failing packages

| Package | Observation |
| --- | --- |
| `go/types` | `ExampleScope` could not import `fmt` via an on-target `go` invocation; there is no native Go toolchain in the guest. |
| `os` | 78 failures, mostly `TestRoot*` (`os.OpenRoot` returns `ENOTSUP` because QNX `openat` resolves by pathname and does not guarantee path confinement) and deep-path cases hitting QNX's `PATH_MAX` (`ENAMETOOLONG`). |
| `runtime` | `TestTracebackSystem` tried to open a build-host absolute source path that did not exist in the guest (`TestPhysPageSize` now passes). |

Keep these totals separate from the [earlier default run](../std-default-previous/notes.md) and the [pulse full-suite run](../std-pulse/notes.md).
