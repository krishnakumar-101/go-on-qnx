# Draft: proposal: add a QNX OS 8.0 port for amd64

**Status:** Draft. No issue has been filed. Use the [Go proposal template](https://github.com/golang/go/issues/new?template=10-proposal.yml) after review and approval.

## Proposal details

Would the Go project consider a `qnx/amd64` target for QNX OS 8.0? The downstream port builds Go 1.27.5 on a Linux amd64 host and uses QNX SDP 8.0 and external linking to produce QNX ELF executables. It does not change a public Go API or propose support for older QNX releases, BlackBerry, or a native on-device Go toolchain in the initial phase.

### Motivation and prior work

QNX applications can use Go's concurrency, standard networking, and command-line tooling without shipping a second operating system. The downstream work builds on [XIAZY/go-qnx](https://github.com/XIAZY/go-qnx), which targets QNX Neutrino 6.5 on x86 and BlackBerry 10 on ARM. Prior upstream questions include [#12045](https://github.com/golang/go/issues/12045) and [#23633](https://github.com/golang/go/issues/23633).

### Implementation and evidence

- Add `qnx` to platform selection and support the amd64 QNX ELF ABI, startup, TLS and external linker.
- Connect runtime and syscall operations to QNX libc. Keep OS-specific constants and layouts tied to SDP headers. Use QNX `spawn` with an explicit descriptor map for child processes.
- The pinned Go tree bootstraps on Linux and cross-builds `std` with `-tags=timetzdata`. The [local transcript](../evidence/host-sdk.txt) records the source and patch. Guest checks separately exercise scheduler behavior, files, child processes, TCP and HTTP.
- The [default `poll()` short-mode run](../evidence/std-default/notes.md) accounted for all 381 selected packages: 237 passed, 10 failed, 14 had no tests pass, and 120 had no test files. The [report](../evidence/std-default/summary.md) records 7,452 top-level passes, 110 failures, and 470 skips. There were no build failures, classified runner failures, or missing package results; Go exited 1.
- The separate [eight-package pulse run](../evidence/std-pulse/notes.md) passed seven packages; `os` still encounters unsupported features and QNX path length limits. Neither those results nor the [targeted heap-profiling fix](../evidence/pprof-followup.txt) change the baseline.
- The downstream tree has an optional `ionotify` / pulse-channel implementation alongside its `poll` baseline. Upstream may prefer reviewing only one poller; the C bridge, secure event registration and pending event handling should be reviewed independently.

### Maintenance and acceptance

The port needs named maintainers, a repeatable licensed SDK setup, and a QNX builder with a sustainable CI arrangement. We are not proposing that Go's public infrastructure redistribute the SDK. What test coverage and builder ownership would be required before review? Would it make sense to stage the work as toolchain support, runtime/syscalls, then library integration?

Current gaps include `os.OpenRoot` confinement, some process attributes, and no production builder. `os.OpenRoot` returns `ENOTSUP` rather than silently providing weaker security. None of this proposes expanding Go's platform support policy without an identified maintainer and builder.
