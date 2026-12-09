# Full `std` run with `-tags=qnxpulse`

The run used Go 1.27.5 at the [pinned source revision](../../upstream.env), the [integrated patch `0234927d…`](repository-patch.sha256), and a [QNX 8.0.0 x86-64 guest](target.txt). The WSL2 host ran `go test -short -tags=timetzdata,qnxpulse -json -count=1 -p=4 -timeout=240s -exec <QNX runner> std` with `GOOS=qnx`, `GOARCH=amd64`, `GOAMD64=v1`, `CGO_ENABLED=1`, and `CC=qnx-cc`. See the recorded [options](options.txt) and [Go environment](go-env.txt).

All **381** packages in the [manifest](packages.tsv) are accounted for: **241 passed, 6 failed**, 14 had no tests pass, and 120 had no test files. There were no build failures, classified runner failures, or missing results. The native output recorded **7,158 passes, 85 failures, and 438 skips** at the top level. [`go test` exited 1](exit-status.txt).

While `qnxpulse` matched the default `poll()` package count (241/261), `net/http/internal/http2` timed out at 240.67s and `runtime` exited early at 11.6s (208 passed vs 355 under `poll()`), whereas `poll()` passed `net/http/internal/http2` and completed all 355 `runtime` tests (7,508 total top-level passes). Therefore `poll()` remains the default poller and `-tags=qnxpulse` remains opt-in.

## Failing packages

| Package | Observation |
| --- | --- |
| `go/types` | `ExampleScope` could not import `fmt` via an on-target `go` invocation; there is no native Go toolchain in the guest. |
| `net/http/internal/http2` | Timed out at 240.668s waiting in `serverConn.serve`. |
| `os` | 78 failures, mostly `TestRoot*` (`os.OpenRoot` returns `ENOTSUP`) and deep-path cases hitting `ENAMETOOLONG`. |
| `runtime` | Exited at 11.605s after 208 passes. |
| `runtime/pprof` | `TestMemoryProfiler` passed; the four `TestCPUProfile*` tests collected 0 `SIGPROF` samples. |
| `syscall` | `TestDirent` and `TestDirentRepeat` got `EISDIR`; `TestOpenFileLimit` got `EMFILE`. |
