# Submission

Category: **Open-Source Contribution & Ports**.

| Field | Value |
| --- | --- |
| Repository | https://github.com/krishnakumar-101/go-on-qnx |
| Upstream project | https://go.googlesource.com/go (mirror: https://github.com/golang/go) |
| Go proposal (open; needs two maintainers and a builder) | https://github.com/golang/go/issues/83946 |
| ARM64 implementation PR | https://github.com/krishnakumar-101/go-on-qnx/pull/9 |
| Portable toolchain, guest validation and evidence | https://github.com/krishnakumar-101/go-on-qnx/pull/10 |
| Judge’s guide | https://github.com/krishnakumar-101/go-on-qnx/blob/main/docs/showcase.md |
| Project implementation PR | https://github.com/krishnakumar-101/go-on-qnx/pull/7 |
| Codelab | https://github.com/krishnakumar-101/go-on-qnx/blob/main/docs/codelabs/go-on-qnx-8.md |
| Codelab contribution | https://github.com/qnx/codelabs/pull/122 |
| Video | Public YouTube URL to add after recording |
| QNX version, target, toolchain | QNX OS 8.0.0, x86-64 and ARM64 under QEMU; Go 1.27.5 with this port; QNX SDP 8.0 GCC 12.2 (`qcc`) for cgo |

## Short description

Go for QNX 8.0: cross-compile with `GOOS=qnx` and no SDP, run the Go toolchain on QNX itself, and reach real-time C code from Go over native QNX message passing.

## Project description

**The problem.** Industrial controllers need network APIs, updates and diagnostics alongside time-sensitive control loops. The port lets QNX teams write those services in Go and connect them to their existing C code through the QNX kernel.

**What this is.** A port of Go 1.27.5 to QNX OS 8.0 on x86-64 and ARM64, delivered as a patch against upstream Go with its build scripts, tests and results, plus a Go package for QNX's native primitives.

- **`GOOS=qnx` without the SDP.** Go's own linker writes QNX executables. The entry point does what the SDK's `crt1.o` does, calling `_init_libc` so that thread-local storage exists. A GitHub-hosted runner builds real QNX binaries on every push.
- **Go on QNX.** `go build`, `go run`, `go vet` and `go test` run on the target, which has no C compiler.
- **Package `qnx`.** `MsgSend`, `MsgReceive`, `MsgReply`, pulses, `name_attach` and `name_open`, kernel timers, thread priorities, `mlockall`, `ClockCycles`. A Go server inherits its client's priority, and a test measures it.
- **A QNX-native poller.** `-tags=qnxpulse` uses `ionotify()` and a pulse channel in place of `poll()`.
- **Go’s test suite on QNX.** Four complete short runs covered both architectures and both network pollers. Each x86-64 run recorded 7,849 passes, zero failures and 344 skips across 381 packages. Each ARM64 run recorded 7,840 passes, zero failures and 340 skips across 380 packages. The two fresh ARM64 guests agreed on all 8,180 named top-level outcomes. The [judge’s guide](showcase.md) links the original failures, corrections and full reports.
- **Measured impact.** On one virtual CPU under HTTP load, raising controller priority from 10 to 50 reduced the share of steps over 500 µs late from 15.01% to 1.74% on x86-64 and from 22.20% to 3.30% on ARM64. These are virtual guest measurements. Both targets also ran the unmodified hey client and a patched NATS server with file-backed JetStream.

**Why QNX.** The servo example runs a 1 kHz C controller and a Go gateway that serves HTTP and Prometheus metrics. The gateway sends commands using synchronous QNX messages and receives clamp and settle events as pulses. The verifier exercises both directions while generating HTTP load and garbage collection. It also compares the controller's timing at equal and elevated scheduling priorities on a shared virtual CPU. The demo shows how QNX can prioritize deadline-sensitive C code while Go handles network-facing work.

**What was hard.** A QNX directory descriptor follows the directory’s name, so `os.Root` checks the identity of the directory it opened. Pathnames are edited before links are resolved, so `rename` needed POSIX checks. A process CPU-time timer signals one thread only, so the profiler uses per-thread timers. The pulse poller handles readiness when `ionotify` reports a condition it could not arm. [QNX behavior notes and probes](qnx-behaviour.md).

**Prior work.** The port builds on XIAZY/go-qnx, an earlier port for QNX Neutrino and BlackBerry 10, and on Go's OpenBSD and AIX ports. [docs/provenance.md](provenance.md) accounts for it file by file.

**What is next.** Extend [ARM64 guest coverage](../evidence/README.md#arm64) to physical boards and work through the Go project’s port and builder requirements.

## How the project uses QNX

For reviewers verifying the connection to QNX 8.0:

| What | Where |
| --- | --- |
| QNX startup, ELF thread-local storage, libc trampolines, signals, memory | `src/runtime/*_qnx*` in [the patch](../patches/0001-qnx-amd64.patch): `rt0_qnx_*.s`, `sys_qnx_*.s`, `os_qnx.go`, `signal_qnx_*.go` |
| `ionotify`, `MsgReceivePulse`, `ChannelCreate`, `MsgRegisterEvent`, `TimerTimeout` | `src/runtime/netpoll_pulse_qnx.go`, `src/runtime/cgo/gcc_netpoll_qnx.c` |
| Per-thread CPU-time timers with `SIGEV_SIGNAL_THREAD` | `setThreadCPUProfiler` in `src/runtime/os_qnx.go` |
| `spawn()` with an explicit descriptor map; `fork`/`execve` | `src/syscall/exec_qnx.go` |
| QNX program loader and `PT_TLS` written by Go's linker | `src/cmd/link/internal/ld/elf.go`, `src/cmd/link/internal/amd64/obj.go`, `src/cmd/link/internal/arm64/obj.go` |
| Constants and structures generated from SDP 8.0 headers | `src/syscall/mkqnx.sh`, `src/syscall/z*_qnx_*.go`, [sdk/runtime-abi.go](../sdk/runtime-abi.go) |
| `MsgSend`, `MsgReceive`, `MsgReply`, `MsgSendPulse`, `name_attach`, `name_open`, `timer_create`, `pthread_setschedparam`, `mlockall`, `ClockCycles` from Go | [qnx/](../qnx) |
| A QNX resource-manager-style C server with a priority-inheriting mutex, and its Go client | [examples/servo/servoctl.c](../examples/servo/servoctl.c), [examples/servo/gateway](../examples/servo/gateway) |
| QNX image built with `mkqnximage`, booted in QEMU | [scripts/qnx-vm](../scripts/qnx-vm) |
| Output from QNX 8.0.0 | the standard-library reports include the guest's `uname -a` and the application transcripts identify the target. [Evidence index](../evidence/README.md). |

## Judging criteria

| Criterion | Where to look |
| --- | --- |
| Technological implementation | [The patch](../patches/0001-qnx-amd64.patch), [native and hosted validation](../evidence/README.md), and [Go running on QNX](../evidence/native-toolchain.txt). |
| Design | One command per task (`build-host`, `verify-host`, `qnx-vm`, `verify-*`); [README](../README.md); [codelab](codelabs/go-on-qnx-8.md); a documented [Go package](../qnx/doc.go) |
| Potential impact | [Why Go belongs next to a real-time loop](../README.md#why-go-belongs-next-to-a-real-time-loop); [servo controller and gateway](../examples/servo); NATS and `hey` running on QNX |
| Innovation | [QNX behaviour and how the port handles it](qnx-behaviour.md); linking without `crt1.o`; `os.Root` on name-bound descriptors; the pulse poller |

## Checklist

- [ ] Record the [live demo](demo-script.md), publish the video on YouTube, and add its public URL.
- [x] File the Go proposal.
- [x] Open the codelab pull request.
- [ ] Devpost form: category, repository URL, description, video URL, upstream URL, pull request URL, codelab URL.
