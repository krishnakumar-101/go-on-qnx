# Go on QNX 8.0

[**Judge’s guide**](docs/showcase.md) · [Live demo](docs/demo-script.md) · [Build it](docs/getting-started.md) · [Test reports](evidence/README.md)

Download **go-qnx-evidence** from a [successful main build](https://github.com/krishnakumar-101/go-on-qnx/actions/workflows/verify.yml?query=branch%3Amain) and open the HTML file offline to search the test results and read the guest transcripts.

**Build Go services for QNX 8.0 on x86-64 and ARM64. Cross-compile pure Go without the QNX SDP, run the toolchain on the target, and connect to real-time C code over native QNX message passing.**

The same Go 1.27.5 toolchain targets `qnx/amd64` and `qnx/arm64`. The repository includes the patch against upstream Go, a Go package for QNX messaging and scheduling, and scripts to reproduce the guest runs.

```sh
GOOS=qnx GOARCH=amd64 CGO_ENABLED=0 work/go/bin/go build -o server ./cmd/server
scp server qnx-target: && ssh qnx-target ./server                    # a native QNX executable
```

**[Four complete short runs](#results)** · Both network pollers completed Go’s standard-library short suite on x86-64 and ARM64 under QEMU. Every package reported a result. The [ARM64 ordering check](evidence/arm64/ordering.txt) also passed 20 of 20 repetitions with the [QEMU fix](docs/qemu.md#arm64-guest).

## Why Go belongs next to a real-time loop

An industrial controller may need a fast feedback loop, a network API, diagnostics and telemetry on the same system. This port gives teams Go's HTTP and TLS stacks for the services around the loop. QNX gives the C control thread a higher scheduling priority and uses native messages and pulses to exchange commands and events across processes. The control loop never depends on the Go garbage collector to complete a step.

The [servo example](examples/servo) runs a simulated axis at 1 kHz in C and exposes its commands, state and Prometheus metrics through a Go gateway. The verifier sends a target beyond the axis limit, checks that the controller clamps and settles it, and observes both events at the gateway. It also compares the controller's timing at equal and elevated priorities while HTTP traffic makes the gateway allocate and collect garbage. Each case includes an idle phase to show the effect of host scheduling on the QEMU guest. [Servo run](evidence/servo.txt).

With the controller and gateway on one virtual CPU, raising the controller's priority reduced the share of steps more than 500 µs late. Each phase ran for 30 seconds. HTTP totals include all three loaded phases. Measure deadlines on your own hardware.

| QNX 8.0 guest | Late at priority 10 | Late at priority 50 | Successful HTTP requests |
| --- | ---: | ---: | ---: |
| [x86-64](evidence/servo-long-amd64.txt) | 15.01% | 1.74% | 104,651 / 104,651 |
| [ARM64](evidence/arm64/servo-long.txt) | 22.20% | 3.30% | 3,990 / 3,990 |

## What you get

| | |
| --- | --- |
| **A Go toolchain for QNX 8.0** | Compiler, linker, runtime and standard library for `qnx/amd64` and `qnx/arm64`. [The patch](patches/0001-qnx-amd64.patch) applies to upstream Go at the commit pinned in [upstream.env](upstream.env). |
| **No SDP needed for pure Go** | Go's linker writes QNX executables itself. A GitHub-hosted runner [builds them on every push](.github/workflows/verify.yml) and publishes them as an artifact. |
| **Go running on QNX** | `go build`, `go run`, `go vet` and `go test` work on the target, with no C compiler there. [Transcript](evidence/native-toolchain.txt). |
| **cgo with `qcc`** | With the SDP installed, cgo programs link through `qcc` as usual. |
| **[Package `qnx`](qnx)** | Channels, `MsgSend`/`MsgReceive`/`MsgReply`, pulses, `name_attach`/`name_open`, kernel timers, thread priorities, `mlockall`, `ClockCycles`. A Go server inherits its client's priority: [test output](evidence/qnx-package.txt). |
| **A QNX-native network poller** | `-tags=qnxpulse` replaces `poll()` with `ionotify()` and a pulse channel. |
| **Accurate CPU profiles** | Per-thread CPU-time timers, because QNX delivers a process timer's signal to one thread only. |

## Results

Each link opens a separate `go test -short -count=1 std` report on QNX 8.0.0 with patch `44d36fab`. Counts are per run. Both pollers exercise overlapping tests.

| Guest | Default poller | QNX pulses | Packages reporting | Passed | Failed | Skipped |
| --- | --- | --- | ---: | ---: | ---: | ---: |
| x86-64 | [Report](evidence/std-amd64-wakeup/summary.md) | [Report](evidence/std-amd64-pulse-final/summary.md) | 381 / 381 | 7,849 | 0 | 344 |
| ARM64 | [Report](evidence/std-arm64-default-full/summary.md) | [Report](evidence/std-arm64-pulse-full/summary.md) | 380 / 380 | 7,840 | 0 | 340 |

On ARM64, the two fresh guests produced identical outcomes for all 8,180 named top-level events. Of the 380 packages, 250 passed tests, 11 had no passing tests and 119 had no test files. On x86-64 the corresponding counts were 251, 10 and 120. [Repeat the ARM64 runs](docs/qemu.md#reproduce-the-two-clean-arm64-runs) or [inspect the evidence](evidence/README.md#arm64).

### Earlier focused x86-64 runs

| Focused QNX 8.0 run | Packages passed | Tests passed | Failed | Skipped |
| --- | ---: | ---: | ---: | ---: |
| [Default, previously failing packages](evidence/std-retest-default/summary.md) | 5 | 786 | 0 | 73 |
| [Pulse, I/O and profiling](evidence/std-retest-pulse/summary.md) | 5 | 951 | 0 | 73 |
| [Default, compatibility](evidence/std-compat-default/summary.md) | 5 | 543 | 0 | 70 |

These runs overlap. Both pollers passed 249 `os` tests after an earlier baseline reproduced 78 failures. The pulse run also passed 396 HTTP/2 tests. The [baseline event log](evidence/std-default/os-reproduction/results.jsonl.gz) contains the complete failure list and the individual subtest diagnostics.

The three runs used patch `929d3c21`. The ARM64 port came later. [ARM64 guest results](evidence/README.md#arm64) are tracked separately. [How the runs were made and what each file is](evidence/README.md).

Beyond the standard library:

- **Unmodified [`hey`](https://github.com/rakyll/hey) v0.1.4** received 80 HTTP 200 responses in each of [four runs](docs/showcase.md#does-it-run-real-applications) across two architectures and two pollers.
- **NATS server v2.15.3** with a [downstream patch](patches/extra/nats-server-v2.15.3-qnx.patch) passes Core publish/subscribe, file-backed JetStream and `/varz` on [x86-64](evidence/final/nats-amd64.txt) and [ARM64](evidence/final/nats-arm64.txt).

## QNX-specific engineering

The port is not a recompile. [docs/qnx-behaviour.md](docs/qnx-behaviour.md) lists each place QNX 8.0 differs from the kernels Go assumes, with a C probe that shows the behaviour and the change that handles it. In short:

- **Startup without `crt1.o`.** The entry point calls `_init_libc` itself, so thread-local storage works in an executable that no C toolchain touched.
- **`os.Root` on name-bound descriptors.** A QNX directory descriptor follows the directory's *name*; even `fstat` does. `os.Root` records what it opened and refuses, with `ESTALE`, to operate once the name points elsewhere. A test performs the escape and checks that it fails.
- **POSIX `rename`.** QNX edits `.` and `..` out of a path before resolving links and follows a link at a rename's destination. `os.Rename` now conforms.
- **Profiling.** One CPU-time timer per thread with `SIGEV_SIGNAL_THREAD`.
- **The pulse poller.** `ionotify` does not arm a condition that already holds, and a pipe can report writable while refusing an atomic write. The poller handles both without sleeping.
- **Priorities and the Go runtime.** What happens when a Go thread at a real-time priority shares one CPU with its own collector, and how to arrange a system so it cannot.

## Build and run

### Start with the Linux toolchain

On Linux x86-64 or Ubuntu under WSL2, open a successful [main build](https://github.com/krishnakumar-101/go-on-qnx/actions/workflows/verify.yml?query=branch%3Amain) and download **go-qnx-linux-amd64** from Artifacts. Sign in to GitHub to download it. Extract the ZIP into an empty directory and run these commands there.

```sh
sha256sum -c SHA256SUMS
tar -xzf go1.27.5-qnx-linux-amd64.tar.gz
export QNX_GO="$PWD/go/bin/go"
unset GOROOT
printf 'package main\nfunc main() { println("Hello from QNX") }\n' > hello.go
GOOS=qnx GOARCH=arm64 CGO_ENABLED=0 GOTOOLCHAIN=local "$QNX_GO" build -o hello hello.go
readelf -hl hello | grep -E 'Machine:|interpreter'
```

Use `GOARCH=amd64` for x86-64. The compiler runs on Linux. Run `hello` on the matching QNX 8.0 target. The archive contains Go’s sources, host tools, licenses and a build record. It contains no QNX SDK or disk image.

### Build from source with one command

From this checkout, use a Linux host with Git, Go 1.24.6 or newer, Python 3, binutils and util-linux. A single setup builds a compiler for both targets. The architecture flag selects which samples to verify. This first run downloads the pinned Go revision.

```sh
scripts/goqnx doctor
scripts/goqnx --arch arm64 setup
export GOQNX="$PWD/scripts/goqnx"
"$GOQNX" --arch arm64 build -trimpath -o hello ./smoke/hello
"$GOQNX" --arch amd64 build -trimpath -o hello-x86 ./smoke/hello
```

Run `"$GOQNX" --arch arm64 build -o app .` from your own Go module. Use `--cgo` before `build` for SDK-linked programs. With the [guest prerequisites](docs/qemu.md#arm64-guest) installed, `"$GOQNX" --arch arm64 demo` boots the VM, verifies atomics on two CPUs, and exercises the runtime, files, signals and networking. Stop it with `GOQNX_ARCH=arm64 scripts/qnx-vm down` from this checkout.

The wrapper keeps Go in a versioned directory under `~/.cache/go-on-qnx`, keyed by the patch hash. It leaves the system Go installation in place. For the individual scripts below, point them at that same checkout with `export GO_QNX_GOROOT=$("$GOQNX" env GOROOT)`. See [setup and troubleshooting](docs/getting-started.md).

### Run the individual scripts

You need Linux x86-64 (or Ubuntu under WSL2) with Git, Python 3, binutils and a Go bootstrap toolchain; Go 1.27.2 was used for the results here.

```sh
scripts/build-host                 # fetch Go 1.27.5 at the pinned commit, apply the patch, build
scripts/verify-host out/qnx        # x86-64 samples and Go tools
GOQNX_ARCH=arm64 scripts/verify-host out/qnx-arm64
```

That is all a pure-Go program needs. To build your own:

```sh
export PATH="$PWD/work/go/bin:$PATH"
GOOS=qnx GOARCH=amd64 CGO_ENABLED=0 go build -o my-program ./cmd/my-program
```

For ARM64, use `GOARCH=arm64` and follow the [AArch64 guest instructions](docs/qemu.md#arm64-guest). The original patch filename covers both targets.

To run on QNX 8.0 under x86-64 QEMU, and to build cgo programs, install [QNX SDP 8.0](https://qnx.software/en/developers/get-started/qnx-everywhere) (free for non-commercial use), with its x86-64 GCC 12.2 toolchain, QEMU for x86-64 and OpenSSH:

```sh
source ~/qnx800/qnxsdp-env.sh
scripts/qnx-vm up                  # build a QNX 8.0 disk image with mkqnximage and boot it
scripts/qnx-vm run out/qnx/hello   # Hello from Go on QNX
scripts/build-qnx && scripts/verify-qnx          # cgo samples, linked by qcc
scripts/verify-servo               # the C controller and Go gateway, with measurements
bash scripts/verify-std            # Go's standard-library tests, natively
```

[docs/qemu.md](docs/qemu.md) covers the guest, the test runner, the pulse poller and troubleshooting. [The codelab](docs/codelabs/go-on-qnx-8.md) walks through a first program.

## Scope

- **QNX OS 8.0 on x86-64 and ARM64.** The full short suites and servo timing trials ran on QEMU guests. Physical boards remain untested.
- **`os.Root`** detects a rebound directory name but cannot exclude one rebound between its check and the operation; QNX has no descriptor-relative lookup. See [the note](docs/qnx-behaviour.md#a-directory-descriptor-stands-for-a-name).
- The port is maintained downstream. [golang/go#83946](https://github.com/golang/go/issues/83946) is open. The Go team [will not proceed](https://github.com/golang/go/issues/83946#issuecomment-7640533298) until the port has two maintainers and a dedicated, reliable builder; [those requirements](docs/upstream-proposal.md) are unfilled.

## Prior work and license

This QNX 8.0 port builds on [XIAZY/go-qnx](https://github.com/XIAZY/go-qnx/tree/b390164129b49f29ddc3daccf17c426d413a2073) and Go's OpenBSD and AIX ports. The [provenance report](docs/provenance.md) identifies inherited designs, QNX 8.0 changes, and measured source overlap by file.

Go's [BSD license](LICENSE) and [patent grant](PATENTS) apply.
