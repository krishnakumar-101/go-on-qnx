# What QNX 8.0 does differently, and what the port does about it

Go's Unix support encounters some distinct behavior on QNX, where resource managers implement many POSIX interfaces. The cases below come from testing the port. Several include standalone C probes that isolate the QNX behavior.

To reproduce the probe output, run `scripts/probe-behaviour` against a QNX 8.0 guest. The recorded output is in [evidence/qnx-behaviour.txt](../evidence/qnx-behaviour.txt).

| QNX 8.0 behaviour | Probe | What the port does |
| --- | --- | --- |
| A directory descriptor stands for the directory's name | [at.c](../sdk/probes/at.c), [rebind.c](../sdk/probes/rebind.c) | `os.Root` records the directory's identity and refuses to work through a rebound name |
| `..` is removed from a pathname before symbolic links are resolved | [rename.c](../sdk/probes/rename.c) | `os.Root` resolves `..` through links itself; `os.Rename` rejects a `.` or `..` source |
| `rename("dir/", new)` follows a symbolic link at either end | [rename.c](../sdk/probes/rename.c) | `os.Rename` and `Root.Rename` resolve and check the source first |
| The QNX6 filesystem stores whole seconds | [utimens.c](../sdk/probes/utimens.c) | Documented; tests that compare timestamps truncate |
| No path may be longer than `PATH_MAX`, relative or not | [at.c](../sdk/probes/at.c) | `os.Getwd` is verified up to the limit |
| A process CPU-time timer signals the first thread only | [cputimer.c](../sdk/probes/cputimer.c) | The profiler uses one CPU-time timer per thread |
| `ionotify` does not arm a condition that already holds | — | The pulse poller reports readiness itself and paces a stalled writer with a kernel timer |
| A directory opened without `O_DIRECTORY` cannot be read or entered | — | `os.Open` and `openat` reopen a directory with `O_DIRECTORY` |
| An interrupted `close` leaves the descriptor open | Go's on-target importer tests and the [QNX `close` reference](https://www.qnx.com/developers/docs/8.0/com.qnx.doc.neutrino.lib_ref/topic/c/close.html) | `syscall.Close` retries `EINTR` |
| A process starts in `crt1.o`, which calls `_init_libc` | — | Go's linker emits its own entry point that makes the same call |
| An executable can still be busy after its shared writable mapping is unmapped | Native Go linker comparison | The QNX-hosted Go linker buffers its output in memory and closes the executable before returning |
| libc reclaims ELF TLS after pthread destructors, before the thread disappears | Go's `TestNeedmDeadlock` helper | The cgo destructor leaves asynchronous signals blocked on the exiting thread after returning its Go runtime thread state |
| `sched_yield` gives way only to equal or higher priority | — | Documented with the `qnx` package; see below |

## Waking a blocked poll

The default poller wakes a thread blocked in `poll()` by writing one byte to a nonblocking pipe. A descriptor update may need that thread to release a lock. A scheduler wake-up also sets a flag to suppress duplicate writes. If the write returns `EINTR` before transferring the byte, neither path can assume the poller will wake.

Both paths now retry an interrupted write. A successful one-byte write wakes the poller. `EAGAIN` means the pipe is already full and readable. Any other result reports the failure immediately. The separate `qnxpulse` implementation uses a QNX channel.

Run [scripts/verify-poll-wakeup](../scripts/verify-poll-wakeup) with a QNX guest. A temporary Go build overlay interrupts alternate writes to this pipe only. The probe holds a TCP accept open and checks 100 pipe deadlines. A guest watchdog bounds the run. Both architectures [reproduced the timeout and passed after the change](../evidence/poll-wakeup.txt). This test isolates a missed wake-up. It cannot establish which earlier timeouts involved that event.

## A directory descriptor stands for a name

QNX 8.0 has the whole POSIX `*at` family, and `O_NOFOLLOW` works on the last path component. But `io-blk` resolves a name relative to a directory descriptor by joining it to the name the directory was opened by. The descriptor is not a handle on the directory:

```
fstat(d) ino=34587                      # d = open("root", O_DIRECTORY)
rename("root", "moved"); symlink("outside", "root")
fstat(d) ino=34536                      # the same descriptor is now "outside"
openat(d, "f") -> 'secret'              # and reads outside's file
```

Even `fstat` on the descriptor follows the name. On Linux the descriptor would still be the moved directory.

This matters for [`os.Root`](https://pkg.go.dev/os#Root), which promises that no operation leaves the directory it was opened on. The earlier port returned `ENOTSUP` from `os.OpenRoot` for this reason, which failed 76 tests in package `os`. The port now:

- uses Go's descriptor-walking implementation, which opens one path component at a time with `O_NOFOLLOW` and never lets the kernel follow a link or a `..`;
- records the device and inode of the root directory when it is opened, compares them before every operation, and fails with `ESTALE` if the root's name now refers to anything else ([`src/os/root_qnx.go`](../patches/0001-qnx-amd64.patch));
- has a test, `TestRootNameRebound`, that performs the attack above with a symbolic link and with a directory, and checks that eight operations fail and that nothing outside the root is read or created.

One limit remains and is stated in the code: the check and the operation are two kernel calls, so the guard detects a name that has been rebound but cannot exclude one rebound between them. QNX has no call that resolves a name relative to an open directory. Go's documentation already describes platforms where a Root follows a name; QNX now behaves better than those, because it notices.

## Pathnames are edited before they are resolved

QNX removes `name/..` from a pathname textually. With `a` a symbolic link to `b/c`, the path `a/../target` means `target` on QNX and `b/target` on Linux. A final `.` is dropped the same way, so `rename("dir/.", "other")` renames `dir` where POSIX requires `EINVAL`. And when the source of a rename ends in a slash, `io-blk` follows a symbolic link at the destination, so `rename("dir/", "link")` moves the directory to wherever the link points and leaves the link in place.

`os.Rename` and `Root.Rename` now check the source before calling the kernel: a final `.` or `..` is `EINVAL`, a trailing slash requires a directory, and a symbolic link named with a trailing slash is resolved to its directory first, as `Root.Rename` already did.

## CPU-time signals go to one thread

Go's CPU profiler asks for a `SIGPROF` every 10 ms of CPU time and expects the signal to arrive on a thread that is using the CPU. On QNX a timer on `CLOCK_PROCESS_CPUTIME_ID` delivers every signal to the process's first thread:

```
mode process CPU timer:     busy0=0   busy1=0   idle2=0 idle3=0 other=256
mode per-thread CPU timers: busy0=175 busy1=175 idle2=0 idle3=0 other=0
```

Profiles were therefore attributed to whatever the main thread happened to be doing. The runtime now creates one timer per thread on `CLOCK_THREAD_CPUTIME_ID` with `SIGEV_SIGNAL_THREAD`, as it does on Linux, so each thread is sampled for the time it uses. `runtime/pprof` passes with both pollers.

## Readiness: `ionotify` and pulses

The optional poller (`-tags=qnxpulse`) uses the kernel's own mechanism. `ionotify` asks a resource manager to send a pulse to a channel when a descriptor becomes readable or writable, and the poller thread blocks in `MsgReceivePulse`. There is no descriptor set to rebuild and no scan.

`ionotify(_NOTIFY_ACTION_POLLARM)` does not arm a condition that already holds; it returns it. The poller reports that readiness itself. One case needs more care: a pipe reports itself writable when it has room for some bytes, while a write of up to `PIPE_BUF` bytes is atomic and fails with `EAGAIN`. A writer would spin between the two. The earlier code slept for a millisecond inside the poller, which slowed every busy connection and deadlocked tests that run under fake time. The poller now counts such reports, and after a short run of them arms the descriptor for its next change of state (`_NOTIFY_ACTION_TRANARM`) and asks a one-shot kernel timer for a retry pulse. Nothing sleeps, and `net/http/internal/http2` passes.

## Starting a process without the SDK's `crt1.o`

A QNX executable normally begins in `crt1.o`, which passes `argc`, `argv`, `envp`, the auxiliary vector and the loader's exit handler to `_init_libc`. That call creates the main thread's local storage, including the executable's `PT_TLS` block, which is where Go keeps its current-goroutine pointer.

The port's entry point `_rt0_amd64_qnx` now makes that call itself, and Go's linker writes the QNX program interpreter and a `PT_GNU_STACK` header. So Go can link a QNX executable with no C toolchain:

```sh
GOOS=qnx GOARCH=amd64 CGO_ENABLED=0 go build ./cmd/server    # no QNX SDP on this machine
```

It also means the `go` command works on QNX itself, where there is no C compiler. The native linker buffers its output in memory because executing an ELF file immediately after unmapping a shared writable output could return `ETXTBSY`. The Linux-hosted linker still uses its existing output path. Programs that use cgo, including the `qnx` package, link with `qcc`.

## Exiting with cgo

On an exiting C thread that called Go, a signal arrived after the pthread destructors ran and while libc was reclaiming ELF TLS. The Go signal trampoline then read a stale goroutine pointer from the thread's TLS slot. The port leaves signals blocked on that exiting thread after returning its Go runtime state. For normal process exit it calls libc's `_exit`, which avoids C teardown callbacks into the Go runtime after Go has begun shutting down.

## Priorities and the Go runtime

QNX schedules threads strictly by priority, and `sched_yield` gives the processor only to a thread of equal or higher priority. The Go runtime sometimes waits for another of its threads by spinning and yielding. If one Go thread is raised to a real-time priority and the process is confined to a single CPU, that thread can wait forever for a garbage-collector thread that it never lets run. This was seen while building the [servo example](../examples/servo), and it also blocks `SIGKILL` on that CPU.

The guidance, also in the [`qnx` package](../qnx/doc.go): keep hard deadlines in a separate C process, as the example does, and give a Go thread a real-time priority only when the process has more processors than such threads. The example measures both arrangements.

## Smaller differences

- **Timestamps.** The QNX6 filesystem stores whole seconds, through `utimensat`, `futimens` and every flag.
- **Path length.** A relative name is joined to the working directory before it is resolved, so no directory can be deeper than `PATH_MAX` (1024). Go's test that `os.Getwd` works beyond `PATH_MAX` cannot build its directory; on QNX it checks every depth up to the limit.
- **Directories.** A directory opened without `O_DIRECTORY` yields a descriptor that `fdopendir`, `fchdir` and the `*at` calls reject. `os.Open` and the port's `openat` reopen a directory with the flag and keep the new descriptor only if it is the same directory.
- **File locks.** QNX has `flock`, so the `go` command's build cache uses it rather than the `fcntl` emulation it needs on AIX and Solaris.
- **Memory.** QNX does not overcommit. Running four test binaries at once exhausted a 1.5 GB guest; the recorded runs use two.
