# Go on QNX 8.0: submission drafts

**Drafts only. Nothing here has been submitted to Devpost, Go upstream, or qnx/codelabs.**

## Short description

Go 1.27.5 cross-compiler and runtime for native QNX OS 8.0 executables on x86-64.

## Devpost project story

**Inspiration.** We wanted to bring Go's concurrency and HTTP libraries to QNX OS 8.0 without running a second operating system. The port builds on XIAZY's earlier Go work for QNX Neutrino 6.5 and BlackBerry 10. This is the first publicly documented Go port we found for QNX OS 8.0 on amd64, not the first Go port to QNX.

**What it does.** Build Go on Linux, link through a licensed QNX SDP 8.0, and run native `qnx/amd64` programs on a QNX guest. The demo serves `/healthz` and reads QNX `/proc` for a Prometheus-format metric. An unmodified `hey` client runs inside the guest and checks the service over loopback. The regular `poll()` backend remains the default; `-tags=qnxpulse` selects a QNX-native `ionotify()` backend.

**How we built it.** We added the target to Go's compiler and linker, implemented the amd64 startup and TLS ABI, and connected the runtime and syscalls to QNX libc. QNX's directory descriptors need `O_DIRECTORY` for `fdopendir` and `fchdir`, so we fixed the `os` open path and added a regression test. The optional poller uses a private pulse channel and per-registration generation tokens so queued events do not wake a different, reused descriptor.

**What we verified.** Native checks cover 10,000 goroutines, files, child processes, signals, TCP deadlines and descriptor reuse. Unmodified `hey` returned 80/80 HTTP 200 responses with each poller; this is not a performance benchmark. NATS v2.15.3 required its own downstream patch and is not part of the unmodified ecosystem claim.

**Standard-library results.** The [default `poll()` short-mode run](../evidence/std-default/notes.md) accounted for all 381 selected packages: 244 passed, 3 failed, 14 had no tests pass, and 120 had no test files. The suite did not pass (`go test` exited 1). The [full table](../evidence/std-default/summary.md) records 7,555 top-level passes, 79 failures, and 478 skips, with no build failures, classified runner failures, or missing package results. `net/http/cgi` (32/32), `os/exec` (39/39), `net/http/pprof` (3/3), `runtime/pprof`, `syscall` (22/22), `go/build`, `go/printer`, and `net/http/httptest` all pass. The full [`qnxpulse` run](../evidence/std-pulse/notes.md) passed 241 of 261 packages (7,158 top-level passes), and `net/http/internal/http2` timed out, so `poll()` remains the default.

**What's next.** Close the compatibility gaps in the standard-library report, discuss the port's scope and maintainer requirements with Go upstream, and set up a sustainable QNX builder. This does not claim full Go platform support, ARM64, or a QNX-native compiler.

## Codelab contribution

**Title:** Your first Go program on QNX 8.0

**PR body:** This lab shows how to build Go's QNX 8.0 amd64 cross-toolchain on Linux, identify a QNX executable by its ELF interpreter, run it under QEMU, and verify a Go HTTP service that reads the guest's `/proc`. The instructions use the developer's own licensed SDP and do not include SDK files or guest images.

Copy [the draft source](codelabs/go-on-qnx-8.md) to `markdown/go-on-qnx-8/go-on-qnx-8.md` in qnx/codelabs. On approval, confirm the actual publication date and switch `status` from `draft` to `published`. Run `claat export -f html -o docs markdown/go-on-qnx-8/go-on-qnx-8.md`, `node generate-codelabs.js`, and `node --test 'test/*.test.js'`. Review the generated page before submitting.

The preview was rendered using `go install github.com/googlecodelabs/tools/claat@v0.0.0-20240220115335-873fe39d02dc`. A release tag on the parent module is not a valid `go install` version for `claat`.

## Video and submission checklist

- In the upstream-contribution field, use the actual Go proposal or PR URL once it exists and the contest confirms the type of link it accepts. Do not present a draft or issue as a submitted PR.
- Video title: **Go on QNX 8.0: native Go, TCP readiness, and an unmodified Go client**.
- Video description: **Recorded output from Go running natively on QNX OS 8.0 x86-64: the QNX ELF interpreter, opt-in pulse readiness checks, and an unmodified Go HTTP client. The default `go test -short std` run accounts for all 381 packages, including 10 that failed.**
- Demo sequence: identify the QNX guest and Go toolchain, verify the QNX ELF interpreter, run Go hello world, exercise TCP deadlines and concurrent I/O, and show the guest HTTP response and standard-library result table. Keep the failures visible and state the suite used `-short`.
- Copy verification numbers from the linked evidence. Review the local MP4, GIF, and poster in `out/demo/` (with `SHA256SUMS`) and attach the MP4 only after approval. Do not publish an SDK file, guest image, key, or raw machine-specific log.
- Leave external links and the repository description unchanged until explicitly approved.
