# Port provenance

The port is a patch against the [pinned Go revision](../upstream.env). Its original QNX support is based on [XIAZY/go-qnx](https://github.com/XIAZY/go-qnx/tree/b390164129b49f29ddc3daccf17c426d413a2073), which targeted QNX Neutrino 6.5 on x86 and BlackBerry 10 on ARM. The libc assembly trampolines follow Go's OpenBSD port, and the default `poll` backend follows Go's AIX poller. The opt-in `ionotify` backend adapts the earlier QNX port's pulse-channel and descriptor-generation design.

The QNX 8.0 work adds the amd64 startup and ABI, updated syscall bindings, QNX 8.0 loader and linker support, guest-native Go tooling, QNX 8.0 poller fixes, and the QNX IPC and scheduling examples. See [the QNX behavior notes](qnx-behaviour.md) for the test-driven changes and their probes.

## Line comparison

`scripts/provenance /path/to/XIAZY/go-qnx` checks the reference revision and compares only files newly added by this patch with files at the same path in the reference. It strips leading and trailing whitespace, excludes blank lines, and counts a repeated line only as many times as it occurs in both files. A match measures text overlap. Original attribution and license notices remain in the sources.

Reference: XIAZY/go-qnx at `b390164129b4`. Non-blank lines in files the patch adds.

- Handwritten: **4991** lines in 49 files, of which **2177 (43.6%)** match the reference.
- Generated from QNX SDP 8.0 headers: 3778 lines in 5 files.

| File | Lines | Matching XIAZY | Share |
| --- | ---: | ---: | ---: |
| `src/crypto/internal/fips140/drbg/entropy_qnx.go` | 7 | 7 | 100% |
| `src/internal/goos/zgoos_qnx.go` | 23 | 23 | 100% |
| `src/net/cgo_qnx.go` | 13 | 13 | 100% |
| `src/net/dnsconfig_file.go` | 9 | 9 | 100% |
| `src/net/dnsconfig_notqnx.go` | 7 | 7 | 100% |
| `src/net/dnsconfig_qnx.go` | 53 | 53 | 100% |
| `src/os/executable_qnx.go` | 15 | 15 | 100% |
| `src/runtime/security_qnx.go` | 13 | 13 | 100% |
| `src/internal/syscall/unix/cmdname_qnx.go` | 31 | 30 | 97% |
| `src/os/stat_qnx.go` | 47 | 44 | 94% |
| `src/crypto/x509/root_qnx.go` | 13 | 12 | 92% |
| `src/syscall/types_qnx.go` | 167 | 149 | 89% |
| `src/internal/syscall/unix/confstr_qnx.go` | 34 | 30 | 88% |
| `src/crypto/internal/sysrand/rand_qnx.go` | 8 | 7 | 88% |
| `src/archive/tar/stat_actime_qnx.go` | 14 | 12 | 86% |
| `src/net/interface_qnx.go` | 206 | 174 | 84% |
| `src/os/sys_qnx.go` | 25 | 21 | 84% |
| `src/syscall/syscall_qnx.go` | 757 | 624 | 82% |
| `src/runtime/os_qnx.go` | 344 | 243 | 71% |
| `src/os/dir_qnx.go` | 182 | 121 | 66% |
| `src/runtime/sys_qnx.go` | 373 | 244 | 65% |
| `src/syscall/exec_qnx.go` | 240 | 138 | 57% |
| `src/internal/syscall/unix/ifaddrs_qnx.go` | 47 | 26 | 55% |
| `src/syscall/linkname_qnx.go` | 13 | 7 | 54% |
| `src/syscall/export_qnx_test.go` | 8 | 4 | 50% |
| `src/os/root_qnx_test.go` | 81 | 34 | 42% |
| `src/internal/syscall/unix/asm_qnx.s` | 36 | 14 | 39% |
| `src/os/root_qnx.go` | 31 | 10 | 32% |
| `src/runtime/netpoll_qnx.go` | 190 | 59 | 31% |
| `src/runtime/signal_qnx.go` | 35 | 5 | 14% |
| `src/internal/syscall/unix/at_qnx.go` | 242 | 29 | 12% |
| `src/os/file_open_qnx.go` | 41 | 0 | 0% |
| `src/os/file_open_qnx_test.go` | 54 | 0 | 0% |
| `src/os/file_seek_unix.go` | 8 | 0 | 0% |
| `src/os/rename_noqnx.go` | 6 | 0 | 0% |
| `src/os/rename_qnx.go` | 51 | 0 | 0% |
| `src/os/root_noqnx.go` | 8 | 0 | 0% |
| `src/runtime/cgo/gcc_netpoll_qnx.c` | 144 | 0 | 0% |
| `src/runtime/cgo/qnxpulse_qnx.go` | 11 | 0 | 0% |
| `src/runtime/mem_qnx.go` | 59 | 0 | 0% |
| `src/runtime/netpoll_pulse_qnx.go` | 296 | 0 | 0% |
| `src/runtime/rt0_qnx_amd64.s` | 32 | 0 | 0% |
| `src/runtime/signal_qnx_amd64.go` | 43 | 0 | 0% |
| `src/runtime/sys_qnx_amd64.s` | 455 | 0 | 0% |
| `src/runtime/syscall_qnx_amd64.go` | 145 | 0 | 0% |
| `src/runtime/syscall_qnx_amd64.s` | 301 | 0 | 0% |
| `src/syscall/mkqnx.sh` | 38 | 0 | 0% |
| `src/syscall/syscall_qnx_amd64.go` | 19 | 0 | 0% |
| `src/syscall/syscall_qnx_test.go` | 16 | 0 | 0% |

| Generated file | Lines |
| --- | ---: |
| `src/runtime/defs_qnx_amd64.go` | 149 |
| `src/syscall/zerrors_qnx_amd64.go` | 1560 |
| `src/syscall/zsyscall_qnx_amd64.go` | 1507 |
| `src/syscall/zsyscall_qnx_amd64.s` | 219 |
| `src/syscall/ztypes_qnx_amd64.go` | 343 |
