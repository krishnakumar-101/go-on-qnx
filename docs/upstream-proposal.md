# proposal: cmd/go, runtime: add a qnx/amd64 port for QNX OS 8.0

[golang/go#83946](https://github.com/golang/go/issues/83946) was closed on 2026-12-10 after a [review comment](https://github.com/golang/go/issues/83946#issuecomment-7598389929) questioned prospective maintainership, and reopened on 2026-12-12. The Go team [will not proceed](https://github.com/golang/go/issues/83946#issuecomment-7640533298) until the port has two maintainers and a dedicated, reliable builder.

A renewed proposal needs two named maintainers who can review QNX changes and investigate test regressions, plus an operator for a licensed QNX builder. The operator would run the [guest checks](../evidence/README.md) on new Go revisions, retain the failing events and reproduce failures on a dedicated guest. Those roles are unfilled. The original proposal follows.

## Proposal

Add `GOOS=qnx`, initially with `GOARCH=amd64`, for QNX OS 8.0.

QNX is a POSIX real-time operating system used in vehicles, medical devices and industrial control. A port would let teams run Go network services, telemetry and diagnostics beside existing high-priority C control loops on the same operating system. The proposal covers the toolchain, runtime and standard library. It adds no public API.

## The port

A working port exists as a [patch against Go 1.27.5](https://github.com/krishnakumar-101/go-on-qnx/blob/feature/qnx-native-depth/patches/0001-qnx-amd64.patch). It builds on [XIAZY/go-qnx](https://github.com/XIAZY/go-qnx), a port to QNX Neutrino 6.5 and BlackBerry 10, and follows the structure of the OpenBSD port: system calls go through libc by assembly trampolines, and threads are created with `pthread_create`. Earlier requests were [#12045](https://github.com/golang/go/issues/12045) and [#23633](https://github.com/golang/go/issues/23633).

- **Linking.** Internal and external linking both work. With `CGO_ENABLED=0` the Go linker writes a dynamically linked ELF executable for the QNX loader; the entry point calls libc's `_init_libc`, as the SDK's `crt1.o` does, so that ELF thread-local storage exists. No QNX SDK is needed to cross-compile a pure-Go program. With cgo the link goes through the SDK's `qcc`.
- **Self-hosting.** `cmd/go`, `cmd/compile` and `cmd/link` build for and run on QNX: `go build`, `go vet` and `go test` work on the target.
- **Poller.** The default network poller uses `poll(2)`, as on AIX. An optional poller, selected by a build tag in the downstream tree, uses QNX's `ionotify` with pulses on a private channel. Upstream would want one; the choice is open.
- **Profiling.** QNX delivers the signal of a process CPU-time timer to the first thread only, so the port uses a per-thread timer with `SIGEV_SIGNAL_THREAD`, as on Linux.
- **`os.Root`.** A QNX directory descriptor refers to the directory's name, and `openat` resolves through that name. `os.Root` therefore records the directory's device and inode when it is opened and fails with `ESTALE` if the name later refers to something else. It cannot exclude a rename between that check and the operation. The documentation for `os.Root` would say so, as it does for the platforms where a Root follows a name.
- **System interface.** `syscall` constants and types are generated from the QNX 8.0 headers by `mkqnx.sh`.

## Test results

The downstream runner cross-builds Go's short standard-library tests and executes them on a QNX 8.0.0 x86-64 guest under QEMU. It stages the source fixtures and a QNX build of the Go toolchain, so tests can build and execute their own programs on the guest. The [validation index](https://github.com/krishnakumar-101/go-on-qnx/tree/feature/qnx-native-depth/evidence) records the tested patch hash and distinguishes package passes, skips and failures. The [downstream integration PR](https://github.com/krishnakumar-101/go-on-qnx/pull/7) has hosted Linux build checks.

## Open questions

1. **Builder.** The downstream runner drives `go test -exec` over SSH to a QEMU guest. A Go builder would need an operator with an appropriately licensed QNX SDK to construct the guest with `mkqnximage`. Would a maintainer-operated builder be a viable route?
2. **Maintainers.** The [porting policy](https://go.dev/wiki/PortingPolicy) calls for two maintainers and a named builder operator. Those commitments are open. The prototype also needs to be rebased onto the development branch and submitted as reviewable changes before acceptance.
3. **Staging.** Would it make sense to split review into toolchain registration, runtime and `syscall`, then standard library changes?
4. **arm64.** QNX's main targets are 64-bit ARM. The amd64 port is structured so that each file has an OpenBSD arm64 counterpart to follow; arm64 would be a separate change.
5. **`os.Root`.** Is detection without atomicity acceptable for a new port, with the limitation documented?

## Compatibility

The proposal adds one target pair. The Go 1 compatibility rules continue to apply to existing targets.
