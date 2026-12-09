# Go on QNX 8.0

Go 1.27.5 cross-compiles to native QNX OS 8.0 executables on x86-64 with `GOOS=qnx GOARCH=amd64`. This is the first publicly documented Go port we found for **QNX OS 8.0 on amd64**, not the first Go port to QNX. Go programs run directly on the guest, use its libc and networking stack, and can read QNX `/proc`.

| Port | QNX versions and architectures | Build target |
| --- | --- | --- |
| Go on QNX 8.0 | QNX OS 8.0 on x86-64 | `qnx/amd64`, cgo and QNX SDP external linking |
| [XIAZY/go-qnx](https://github.com/XIAZY/go-qnx/tree/dea1d777802b743fec7b79deac37b560a5a737a9) | QNX Neutrino 6.5 on x86 and BlackBerry 10 on ARM | `qnx/386`, `qnx/arm` |

## Build and run

Use Linux amd64 or Ubuntu under WSL2 with Git, binutils, Python 3, QEMU, OpenSSH, `curl`, `gzip`, a Go bootstrap toolchain and a licensed QNX SDP 8.0 installation. The project was built with Go 1.27.2 as the bootstrap and the SDK's x86-64 GCC 12.2 toolchain.

```sh
scripts/build-host
scripts/verify-host

source ~/qnx800/qnxsdp-env.sh
scripts/probe-sdk
scripts/build-qnx
scripts/qnx-vm up
scripts/verify-qnx
scripts/verify-stdlib
```

The host build verifies and patches the exact upstream commit in [upstream.env](upstream.env). Set `GO_QNX_GOROOT` to select a checkout at that commit. The QNX toolchain links the executables through `qcc`. The verification script checks the ELF type and QNX interpreter, transfers the executables via SSH, and checks the HTTP response through a loopback forward. [QEMU setup and troubleshooting](docs/qemu.md)

For the full **short-mode** standard-library package set, run `bash scripts/verify-std`. The runner copies fixtures to the guest, runs the test binaries natively, and writes a package manifest, raw Go test JSON and a Markdown table in `out/std-*`. Use a fresh test VM with at least 512 MiB free on `/data`; older images may have only about 60 MiB. See [QEMU setup](docs/qemu.md#run-the-standard-library-suite).

To build your own Go program after preparing the toolchain and sourcing the SDK environment:

```sh
port=/absolute/path/to/go-on-qnx
export PATH="$port/scripts:$port/work/go/bin:$PATH"
GOOS=qnx GOARCH=amd64 CGO_ENABLED=1 CC=qnx-cc go build -o my-qnx-program ./cmd/my-program
"$port/scripts/qnx-vm" run ./my-qnx-program
```

Run those commands from the directory containing your Go program. The SDK itself is available through [QNX Everywhere](https://qnx.software/en/developers/get-started/qnx-everywhere).

## What runs on QNX

| Feature | Verified behavior |
| --- | --- |
| Native executable | `Hello from Go on QNX` on an x86-64 QNX 8.0.0 guest |
| Scheduler and memory | 10,000 goroutines, channels, `time.Sleep`, `time.After`, explicit GC |
| POSIX integration | Temporary file write and read, environment passed to a spawned child, `SIGUSR1` delivery |
| Networking | TCP and `net/http`, with guest identity returned by `/healthz` |
| Metrics exporter | Prometheus-format `/metrics`, including the count of visible numeric process directories in QNX `/proc` |
| File operations | Open a directory through a symlink, read its children, change into it by descriptor, and recursively remove it |

See the native transcripts for [`poll()`](evidence/native-default-current.txt) and [`ionotify()`](evidence/native-pulse-current.txt). The earlier [selected standard-library tests](evidence/native-stdlib.txt) covered seven packages and recorded 24 passing test and subtest results; they were not a full-suite run.

### Short-mode standard library

The [default `poll()` run](evidence/std-default/notes.md) accounted for all **381 selected packages**, 261 of which had test files: **241 passed, 6 failed**, 14 had no tests pass, and 120 had no test files. The [full report](evidence/std-default/summary.md) records zero build failures, classified runner failures, or missing results. Go exited 1. At the top level, **7,508 passed, 88 failed, and 477 were skipped**; subtests are not counted separately. `net/http/cgi` (32/32), `os/exec` (39/39), `net/http/pprof` (3/3), `go/build`, and `net/http/httptest` all pass.

The full [`qnxpulse` run](evidence/std-pulse/notes.md) also passed **241 of 261** test packages (6 failed, 7,158 top-level passes, 85 fails, 438 skips), but `net/http/internal/http2` timed out at 240.67s and `runtime` exited early (208 passes vs 355 under `poll()`). Because `poll()` passes `net/http/internal/http2` and completes all 355 `runtime` tests, `poll()` remains the default poller.

### Ecosystem compatibility

- **Unmodified `github.com/rakyll/hey@v0.1.4`:** the client and HTTP exporter ran on QNX and returned **80/80 HTTP 200** with each poller. This was a functional check on guest loopback, not a throughput comparison.
- **NATS v2.15.3, patched downstream:** the [unmodified build fails](evidence/nats-unmodified.txt) at `server/sysmem`. With a [separate QNX patch](patches/extra/nats-server-v2.15.3-qnx.patch), Core pub/sub, JetStream file-backed publish/read, and `/varz` [passed natively](evidence/nats-patched.txt). JetStream sized its limit from usable guest RAM. See [how to reproduce](docs/qemu.md#verify-the-separately-patched-nats-build).

## Port implementation

- [Go patch](patches/0001-qnx-amd64.patch) introduces the target in the compiler, build system and ELF linker, with QNX startup and ELF thread-local storage handling on amd64.
- The patch's `src/runtime/*_qnx*` files connect the scheduler, signals, memory mapping and clocks to QNX libc. The default poller uses `poll()` and a nonblocking wakeup pipe. Build with `-tags=qnxpulse` to opt into the experimental `ionotify()` backend, which uses a private pulse channel, per-descriptor event registration, and generation tokens to ignore stale events after descriptor reuse.
- `src/syscall/*_qnx*` and `src/internal/syscall/unix/*_qnx*` wire QNX libc and io-sock into Go's file, networking, and process APIs. Simple child processes use QNX `spawn()` with an explicit descriptor map; launches with `Cmd.Dir`, `Chroot`, `Credential`, or controlling-TTY attributes use `fork()` and `execve()`.
- [SDK ABI input](sdk/runtime-abi.go) and the patched Go tree's `src/syscall/mkqnx.sh` generate the numeric constants and structures from SDP headers. [The native C probe](sdk/probe.c) checks the SDK's thread, timer, signal, mapping and poll paths independently of Go.
- [HTTP demo](smoke/http/main.go) provides `/`, `/healthz` and `/metrics`.

### Current limits

The tested configuration is QNX 8.0 on amd64 with cgo and external linking; Go's release builders do not ship or test this target. `os.OpenRoot` reports `ENOTSUP`: QNX 8.0 has [`*at` APIs](https://www.qnx.com/developers/docs/8.0/com.qnx.doc.neutrino.lib_ref/topic/o/openat.html), but their path resolution does not provide Go's confinement guarantee. Controlling-TTY `Setctty`/`Noctty`/`Foreground` options are untested without a controlling terminal in the guest runner, `setitimer(ITIMER_PROF)` delivers 0 `SIGPROF` samples in `runtime/pprof`, `syscall.ReadDirent` requires `O_DIRECTORY` on QNX 8.0, and `os.Getwd` on paths deeper than QNX's `PATH_MAX` hits `ENAMETOOLONG`. The test guest does not have an on-target Go compiler. ARM64 is not implemented.

## Judging evidence

| Criterion | Evidence |
| --- | --- |
| Port correctness and scope | [Patch](patches/0001-qnx-amd64.patch), [SDK ABI probe](evidence/sdk-qnx8.txt), [native smoke](evidence/native-default-current.txt), [full short-mode package report](evidence/std-default/summary.md) |
| QNX technology | QNX ELF loader and libc, `/proc` metrics, and the opt-in `ionotify()` / pulse poller |
| Ecosystem compatibility | [`hey` verifier](scripts/verify-ecosystem) and [separate patched NATS run](evidence/nats-patched.txt) |
| Reproducibility | [Host compile / SDK link workflow](.github/workflows/verify.yml), [clean local bootstrap and SDK check](evidence/host-sdk.txt), and [QEMU instructions](docs/qemu.md), including [how to render the demo](docs/qemu.md#render-the-demo-locally). The hosted compile job does not run native QNX tests. |
| Upstream contribution | [Go proposal draft](docs/upstream-proposal.md); not filed |
| Codelab | [Your first Go program on QNX 8.0](docs/codelabs/go-on-qnx-8.md) and [preview validation](evidence/codelab.txt); not submitted |

## Upstream and attribution

This standalone repository references [the upstream Go tree](https://go.googlesource.com/go/) at commit [`f5502b774a97`](https://go.googlesource.com/go/+/f5502b774a978526436e7e00b1ddcdd37467d183) (Go 1.27.5). The patch builds directly on [XIAZY's Go port for QNX Neutrino 6.5 and BlackBerry 10](https://github.com/XIAZY/go-qnx/tree/dea1d777802b743fec7b79deac37b560a5a737a9), alongside the upstream OpenBSD libc trampolines and AIX poller.

**Pulse poller provenance:** XIAZY's default poller in `XIAZY/go-qnx` (`src/runtime/netpoll_qnx.go`) already uses `ionotify()` + pulse channels + `fdseq` generation tokens. Our `-tags=qnxpulse` backend (`src/runtime/netpoll_pulse_qnx.go` and `src/runtime/cgo/gcc_netpoll_qnx.c`) adapts XIAZY's pulse design to QNX 8.0 (`ChannelCreate(_NTO_CHF_PRIVATE)`), while the default poller uses `poll()`.

Across the 50 QNX-specific/added files in `patches/0001-qnx-amd64.patch` (9,534 lines total after removing dead QNX 6.5/BB10/`io-pkt` code), **2,654 lines (27.8%)** match `XIAZY/go-qnx` verbatim. Excluding the 4,089 lines of `mkqnx.sh`-generated `z*` bindings, **2,654 of 5,445 handwritten lines (48.7%)** match `XIAZY/go-qnx` verbatim, including 9 files that are 100% copies.

### Per-file provenance (vs. `XIAZY/go-qnx`)

| File | Lines | XIAZY match | Origin |
| --- | ---: | ---: | --- |
| `src/crypto/internal/fips140/drbg/entropy_qnx.go` | 9 | 100.0% (9/9) | Verbatim XIAZY |
| `src/internal/goos/zgoos_qnx.go` | 27 | 100.0% (27/27) | Verbatim XIAZY |
| `src/net/cgo_qnx.go` | 17 | 100.0% (17/17) | Verbatim XIAZY |
| `src/net/dnsconfig_file.go` | 12 | 100.0% (12/12) | Verbatim XIAZY |
| `src/net/dnsconfig_notqnx.go` | 10 | 100.0% (10/10) | Verbatim XIAZY |
| `src/net/dnsconfig_qnx.go` | 58 | 100.0% (58/58) | Verbatim XIAZY |
| `src/net/dnsconfig_unix.go` | 167 | 100.0% (167/167) | Verbatim XIAZY |
| `src/os/executable_qnx.go` | 18 | 100.0% (18/18) | Verbatim XIAZY |
| `src/runtime/security_qnx.go` | 18 | 100.0% (18/18) | Verbatim XIAZY |
| `src/internal/syscall/unix/cmdname_qnx.go` | 36 | 97.2% (35/36) | Adapted from XIAZY |
| `src/os/stat_qnx.go` | 51 | 94.1% (48/51) | Adapted from XIAZY |
| `src/crypto/x509/root_qnx.go` | 16 | 93.8% (15/16) | Adapted from XIAZY |
| `src/syscall/syscall_qnx.go` | 756 | 91.4% (691/756) | Adapted from XIAZY |
| `src/syscall/types_qnx.go` | 233 | 91.4% (213/233) | Adapted from XIAZY |
| `src/crypto/internal/sysrand/rand_qnx.go` | 10 | 90.0% (9/10) | Adapted from XIAZY |
| `src/internal/syscall/unix/confstr_qnx.go` | 40 | 90.0% (36/40) | Adapted from XIAZY |
| `src/archive/tar/stat_actime_qnx.go` | 18 | 88.9% (16/18) | Adapted from XIAZY |
| `src/os/root_noopenat.go` | 275 | 85.8% (236/275) | Adapted from XIAZY |
| `src/net/interface_qnx.go` | 218 | 84.9% (185/218) | Adapted from XIAZY |
| `src/runtime/os_qnx.go` | 322 | 83.5% (269/322) | Adapted from XIAZY |
| `src/os/sys_qnx.go` | 29 | 82.8% (24/29) | Adapted from XIAZY |
| `src/internal/syscall/unix/asm_qnx.s` | 20 | 80.0% (16/20) | Adapted from XIAZY |
| `src/internal/syscall/unix/at_qnx.go` | 48 | 75.0% (36/48) | Adapted from XIAZY |
| `src/syscall/linkname_qnx.go` | 16 | 62.5% (10/16) | Adapted from XIAZY |
| `src/os/dir_qnx.go` | 200 | 61.5% (123/200) | Adapted from XIAZY |
| `src/syscall/export_qnx_test.go` | 10 | 60.0% (6/10) | Adapted from XIAZY |
| `src/internal/syscall/unix/ifaddrs_qnx.go` | 60 | 55.0% (33/60) | Adapted from XIAZY |
| `src/runtime/sys_qnx.go` | 408 | 47.5% (194/408) | Adapted from XIAZY |
| `src/syscall/exec_qnx.go` | 264 | 28.0% (74/264) | Adapted from XIAZY (`spawn()` + `fork()`/`execve()`) |
| `src/runtime/signal_qnx.go` | 36 | 19.4% (7/36) | Adapted from XIAZY |
| `src/runtime/netpoll_qnx.go` | 219 | 19.2% (42/219) | Adapted (`poll()` poller) |
| `src/runtime/netpoll_pulse_qnx.go` | 200 | — | QNX 8.0 implementation of XIAZY's `ionotify()` + pulse design |
| `src/runtime/cgo/gcc_netpoll_qnx.c` | 128 | — | QNX 8.0 C bridge for XIAZY's `ionotify()` + pulse design |
| `src/runtime/cgo/qnxpulse_qnx.go` | 15 | — | New QNX 8.0 (`qnxpulse` cgo bridge) |
| `src/os/file_open_qnx.go`, `file_open_qnx_test.go` | 101 | — | New QNX 8.0 (`O_DIRECTORY` reopen) |
| `src/runtime/*_qnx_amd64.*` (6 files) | 1,221 | — | New QNX 8.0 amd64 startup, TLS, syscalls |
| `src/runtime/mem_qnx.go`, `rt0_qnx_amd64.s` | 81 | — | New QNX 8.0 |
| `src/syscall/mkqnx.sh`, `syscall_qnx_amd64.go`, `syscall_qnx_test.go` | 87 | — | New QNX 8.0 |
| `src/syscall/z*_qnx_amd64.*` (4 files) | 4,089 | — | Generated by `mkqnx.sh` from QNX SDP 8.0 headers |

Go's [BSD license](LICENSE) and [patent grant](PATENTS) are included.
