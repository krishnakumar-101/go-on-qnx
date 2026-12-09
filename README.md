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

The [default `poll()` run](evidence/std-default/notes.md) accounted for all **381 selected packages**, 261 of which had test files: **237 passed, 10 failed**, 14 had no tests pass, and 120 had no test files. The [full report](evidence/std-default/summary.md) records zero build failures, classified runner failures, or missing results. Go exited 1. At the top level, **7,452 passed, 110 failed, and 470 were skipped**; subtests are not counted separately.

The [`qnxpulse` selection](evidence/std-pulse/notes.md) passed 7 of 8 packages: `internal/poll`, `os/signal`, `net`, `net/http`, `net/http/httptest`, `net/rpc`, and `net/textproto`. All 80 top-level failures were in `os` and exercised unsupported root confinement, child working directories, or paths longer than QNX allows. The selection recorded 1,127 passes and 81 skips at the top level. It is not a full-suite result and is separate from the default-poller run.

### Ecosystem compatibility

- **Unmodified `github.com/rakyll/hey@v0.1.4`:** the client and HTTP exporter ran on QNX and returned **80/80 HTTP 200** with each poller. This was a functional check on guest loopback, not a throughput comparison.
- **NATS v2.15.3, patched downstream:** the [unmodified build fails](evidence/nats-unmodified.txt) at `server/sysmem`. With a [separate QNX patch](patches/extra/nats-server-v2.15.3-qnx.patch), Core pub/sub, JetStream file-backed publish/read, and `/varz` [passed natively](evidence/nats-patched.txt). JetStream sized its limit from usable guest RAM. See [how to reproduce](docs/qemu.md#verify-the-separately-patched-nats-build).

## Port implementation

- [Go patch](patches/0001-qnx-amd64.patch) introduces the target in the compiler, build system and ELF linker, with QNX startup and ELF thread-local storage handling on amd64.
- The patch's `src/runtime/*_qnx*` files connect the scheduler, signals, memory mapping and clocks to QNX libc. The default poller uses `poll()` and a nonblocking wakeup pipe. Build with `-tags=qnxpulse` to opt into the experimental `ionotify()` backend, which uses a private pulse channel, per-descriptor event registration, and generation tokens to ignore stale events after descriptor reuse.
- `src/syscall/*_qnx*` and `src/internal/syscall/unix/*_qnx*` wire QNX libc and io-sock into Go's file, networking, and process APIs. Child processes use QNX `spawn` with an explicit descriptor map.
- [SDK ABI input](sdk/runtime-abi.go) and the patched Go tree's `src/syscall/mkqnx.sh` generate the numeric constants and structures from SDP headers. [The native C probe](sdk/probe.c) checks the SDK's thread, timer, signal, mapping and poll paths independently of Go.
- [HTTP demo](smoke/http/main.go) provides `/`, `/healthz` and `/metrics`.

### Current limits

The tested configuration is QNX 8.0 on amd64 with cgo and external linking; Go's release builders do not ship or test this target. `os.OpenRoot` reports `ENOTSUP`: QNX 8.0 has [`*at` APIs](https://www.qnx.com/developers/docs/8.0/com.qnx.doc.neutrino.lib_ref/topic/o/openat.html), but their path resolution does not provide Go's confinement guarantee. Some process attributes, including `Cmd.Dir` and credential changes, remain unsupported. The test guest does not have an on-target Go compiler. ARM64 is not implemented.

The measured patch can panic when writing a text heap profile. The [separate `pprof` fix](patches/extra/go-qnx-pprof.patch) omits peak RSS, which QNX `getrusage` does not report. The two failing cases passed in a [focused native rerun](evidence/pprof-followup.txt); the standard-library totals do not include that follow-up.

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

This standalone repository references [the upstream Go tree](https://go.googlesource.com/go/) at commit [`f5502b774a97`](https://go.googlesource.com/go/+/f5502b774a978526436e7e00b1ddcdd37467d183) (Go 1.27.5). The patch adapts portions of [XIAZY's Go port for QNX Neutrino 6.5 and BlackBerry 10](https://github.com/XIAZY/go-qnx/tree/dea1d777802b743fec7b79deac37b560a5a737a9), alongside the upstream OpenBSD libc trampolines and AIX poller. It adds the QNX 8.0 amd64 target, regenerated SDK ABI, amd64 TLS and libc integration, external linker path, and this project's build and validation tooling. Go's [BSD license](LICENSE) and [patent grant](PATENTS) are included.
