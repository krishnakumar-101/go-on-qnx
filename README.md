# Go on QNX 8.0

**Go services next to real-time C control loops, on QNX.** A port of Go 1.27.5 to QNX OS 8.0 for x86-64 and ARM64: cross-compile with `GOOS=qnx`, run the Go toolchain on the target, and talk to C code through native QNX message passing.

[![Validate Go QNX patch](https://github.com/krishnakumar-101/go-on-qnx/actions/workflows/verify.yml/badge.svg?branch=main)](https://github.com/krishnakumar-101/go-on-qnx/actions/workflows/verify.yml)
![QNX OS 8.0](https://img.shields.io/badge/QNX%20OS-8.0-0b6e4f)
![Go 1.27.5](https://img.shields.io/badge/Go-1.27.5-00add8)
![x86-64 | ARM64](https://img.shields.io/badge/arch-x86--64%20%7C%20ARM64-555)
[![License: BSD-3-Clause](https://img.shields.io/badge/license-BSD--3--Clause-blue)](LICENSE)

[![Watch the demo video: Go on QNX 8.0](docs/images/demo-video.jpg)](https://youtu.be/PfbchVOI8t0)

**▶ [Watch the 2:40 demo video](https://youtu.be/PfbchVOI8t0)**: a 1 kHz C controller and a Go gateway talking through QNX messages and pulses, live on QNX 8.0.

![Go on QNX 8.0 results](docs/images/results.png)

[Demo video](https://youtu.be/PfbchVOI8t0) · [Quick start](#quick-start) · [Codelab](docs/codelabs/go-on-qnx-8.md) · [Results](evidence/README.md) · [Engineering notes](docs/qnx-behaviour.md)

## Highlights

- **Two architectures, zero failures.** Go's full standard-library short suite passes on QNX 8.0 for x86-64 (7,849 tests across 381 packages) and ARM64 (7,840 tests across 380 packages), with both network pollers.
- **No QNX SDK needed for pure Go.** Go's own linker writes QNX executables, so any Linux machine, including a GitHub-hosted runner, builds them.
- **The Go toolchain runs on QNX.** `go build`, `go run`, `go vet` and `go test` work on the target itself.
- **Native QNX IPC from Go.** Package [`qnx`](qnx) exposes channels, `MsgSend`/`MsgReceive`/`MsgReply`, pulses, `name_attach`, kernel timers and thread priorities. A Go server inherits each client's priority.
- **A QNX-native network poller.** `-tags=qnxpulse` drives Go's netpoller with `ionotify()` and pulses.
- **Real applications.** Unmodified `hey`, and NATS server with file-backed JetStream, run on both architectures.

## Why it matters

Industrial controllers, robots and vehicles need a fast control loop *and* network APIs, telemetry, updates and diagnostics on the same box. Go is a natural fit for the services, and QNX is the natural home for the loop. This port puts them together: the control loop stays in C at a high QNX priority, and Go handles everything around it, connected by the kernel's own message passing.

The [servo example](examples/servo) shows the pattern. A C controller runs a 1 kHz axis loop. A Go gateway serves HTTP and Prometheus metrics, sends commands as synchronous QNX messages, and receives clamp and settle events as pulses. Under HTTP load and garbage collection on one shared virtual CPU, raising the controller's QNX priority from 10 to 50 cut the share of steps more than 500 µs late:

| QNX 8.0 guest | Late at priority 10 | Late at priority 50 | HTTP requests served |
| --- | ---: | ---: | ---: |
| x86-64 | 15.01% | **1.74%** | 104,651 / 104,651 |
| ARM64 | 22.20% | **3.30%** | 3,990 / 3,990 |

## How it works

```mermaid
flowchart LR
    client([HTTP client]) -->|REST + /metrics| gw[Go gateway<br/>net/http, Prometheus]
    gw -->|MsgSend: commands| ctl[C servo controller<br/>1 kHz, priority 50]
    ctl -->|pulses: clamp, settle| gw
    subgraph QNX OS 8.0 microkernel
        gw
        ctl
    end
```

| Layer | What the port does |
| --- | --- |
| **Startup** | Go's linker writes the QNX program interpreter and `PT_TLS`; the entry point calls `_init_libc` itself, so no `crt1.o` is needed. |
| **Runtime** | libc trampolines for threads, clocks, semaphores, memory and signals on amd64 and arm64; per-thread CPU-time timers for accurate profiles. |
| **Network poller** | Default `poll()`, or `ionotify()` with a pulse channel and `MsgReceivePulse` under `-tags=qnxpulse`. |
| **Standard library** | Syscall bindings generated from SDP 8.0 headers, `spawn()`-based process creation, and a full `os.Root` that understands QNX's name-bound directory descriptors. |
| **Package `qnx`** | Go access to message passing, pulses, name registration, kernel timers, scheduling, `mlockall` and `ClockCycles`. |

The [engineering notes](docs/qnx-behaviour.md) cover each QNX-specific design, with C probes in [sdk/probes](sdk/probes).

## Quick start

**Build a QNX executable on Linux (no SDK):**

```sh
scripts/goqnx --arch arm64 setup          # fetch Go 1.27.5, apply the patch, build
scripts/goqnx --arch arm64 build -o hello ./smoke/hello
readelf -hl hello | grep -E 'Machine:|interpreter'   # AArch64, /usr/lib/ldqnx-64.so.2
```

Use `--arch amd64` for x86-64, or download the prebuilt **go-qnx-linux-amd64** toolchain from a [successful main build](https://github.com/krishnakumar-101/go-on-qnx/actions/workflows/verify.yml?query=branch%3Amain). Copy the binary to a QNX 8.0 target and run it.

**Run it on QNX 8.0 under QEMU** (needs [QNX SDP 8.0](https://qnx.software/en/developers/get-started/qnx-everywhere), free for non-commercial use):

```sh
source ~/qnx800/qnxsdp-env.sh
export GO_QNX_GOROOT=$(scripts/goqnx env GOROOT)
scripts/goqnx --arch amd64 build -o hello-x86 ./smoke/hello
scripts/qnx-vm up                         # build a QNX 8.0 image with mkqnximage and boot it
scripts/qnx-vm run hello-x86              # Hello from Go on QNX
scripts/verify-servo                      # C controller + Go gateway, with timing
bash scripts/verify-std                   # Go's standard-library tests, on the guest
```

**Tested on:** QNX OS 8.0.0 on x86-64 and ARM64 (Cortex-A57) QEMU guests, built from Ubuntu under WSL2, with QNX SDP 8.0 GCC 12.2 (`qcc`) for cgo.

[Getting started](docs/getting-started.md) covers your own Go modules. [docs/qemu.md](docs/qemu.md) covers the ARM64 guest, cgo, the pulse poller and every verification script. New to QNX? Start with the [codelab](docs/codelabs/go-on-qnx-8.md).

## Results

| Run on QNX 8.0 | x86-64 | ARM64 |
| --- | --- | --- |
| Go standard library, default poller | [7,849 passed, 0 failed](evidence/std-amd64-default/summary.md) | [7,840 passed, 0 failed](evidence/std-arm64-default/summary.md) |
| Go standard library, QNX pulse poller | [7,849 passed, 0 failed](evidence/std-amd64-pulse/summary.md) | [7,840 passed, 0 failed](evidence/std-arm64-pulse/summary.md) |
| Go toolchain on the target | [transcript](evidence/native-toolchain.txt) | [transcript](evidence/arm64/native-toolchain.txt) |
| Servo controller + gateway | [trial](evidence/servo-long-amd64.txt) | [trial](evidence/arm64/servo-long.txt) |
| NATS server with JetStream | [transcript](evidence/final/nats-amd64.txt) | [transcript](evidence/final/nats-arm64.txt) |

Every report includes the guest's `uname -a` and checksums. The CI artifact **go-qnx-evidence** packs all of it into one searchable offline page. See [evidence/README.md](evidence/README.md).

## Repository layout

| Path | Contents |
| --- | --- |
| [`patches/`](patches) | The port: [`0001-qnx-amd64.patch`](patches/0001-qnx-amd64.patch) (amd64 and arm64) against the Go commit in [`upstream.env`](upstream.env), plus NATS and pprof patches |
| [`qnx/`](qnx) | Go package for QNX message passing, pulses, timers and scheduling |
| [`examples/`](examples) | Servo controller and Go gateway; priority inheritance demo |
| [`smoke/`](smoke) | Sample programs used by the verification scripts |
| [`scripts/`](scripts) | `goqnx` wrapper, `qnx-vm` guest manager, `build-*` and `verify-*` |
| [`sdk/`](sdk) | QNX 8.0 ABI definitions and behaviour probes |
| [`tests/`](tests) | Unit tests for the tooling |
| [`docs/`](docs) | Getting started, QEMU guide, engineering notes, credits, codelab |
| [`evidence/`](evidence) | Recorded results from the QNX 8.0 guests |

## Upstream and community

- **Upstream:** [Go](https://go.googlesource.com/go) ([GitHub mirror](https://github.com/golang/go)). Proposal: [golang/go#83946](https://github.com/golang/go/issues/83946).
- **Codelab:** [qnx/codelabs#122](https://github.com/qnx/codelabs/pull/122), *Your first Go program on QNX 8.0*.

## QNX Global Hackathon 2026

**Category:** Open-Source Contribution & Ports. **Demo video:** [youtu.be/PfbchVOI8t0](https://youtu.be/PfbchVOI8t0).

| Criterion | Where to look |
| --- | --- |
| Technological implementation | [The patch](patches/0001-qnx-amd64.patch), four zero-failure standard-library runs, and the [Go toolchain running on QNX](evidence/native-toolchain.txt) |
| Design | One command per task (`goqnx`, `qnx-vm`, `verify-*`), CI on every push, a documented [Go package](qnx/doc.go) and a [codelab](docs/codelabs/go-on-qnx-8.md) |
| Potential impact | Go services beside real-time C loops in industrial, robotics and automotive systems: the [servo example](examples/servo), NATS and `hey` on QNX |
| Innovation | [Linking without `crt1.o`, `os.Root` on name-bound descriptors, and the pulse-driven poller](docs/qnx-behaviour.md) |

**QNX technologies used:** message passing (`MsgSend`/`MsgReceive`/`MsgReply`), pulses, `name_attach`/`name_open`, `ionotify`, `ChannelCreate`, kernel timers, priority inheritance, `SCHED_FIFO`, `mlockall`, `ClockCycles`, `spawn()`, `mkqnximage`.

## Roadmap

- Run the suite on physical x86-64 and ARM64 QNX boards.
- Grow the maintainer team and stand up a dedicated QNX builder for the upstream proposal.
- Extend package `qnx` with resource-manager helpers.

## Built with

Go 1.27.5 · QNX OS 8.0 · QNX SDP 8.0 (`qcc`, `mkqnximage`) · QEMU · GitHub Actions

## Credits and license

Builds on [XIAZY/go-qnx](https://github.com/XIAZY/go-qnx/tree/b390164129b49f29ddc3daccf17c426d413a2073) and Go's OpenBSD and AIX ports; see [docs/provenance.md](docs/provenance.md). Released under Go's [BSD 3-Clause license](LICENSE) and [patent grant](PATENTS).
