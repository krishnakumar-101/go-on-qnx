# Validation evidence

Start with the [judge’s guide](../docs/showcase.md). The [final transcripts](final/) cover both demos, native QNX package checks, NATS, JetStream and four hey runs on patch `44d36fab`. Directory prefixes are shortened. The raw logs and SDK stay on the test host.

For the new suite reports, `outcomes.tsv.gz` records top-level test names, outcomes and elapsed seconds. [The exporter](../scripts/export-outcomes) verifies the raw SHA-256 and cross-checks every package count. An interrupted package can lack a terminal event for its active test. Check the package table alongside the individual events.

The [Go source pin](../upstream.env) and the SHA-256 of `patches/0001-qnx-amd64.patch` identify the code in each run. Results from different Go patches or pollers are independent. Only guest execution counts as native coverage; host bootstrap, cross-link checks and staged fixtures are prerequisites, not test results.

## Native tools and scheduling

Patch `44d36fab33fc4f68ac6a88eb5391feeea13b81533995b6b67c97e5228fdebbfb` adds a retry for interrupted default-poller wake-ups. Both guests [passed the interrupted-write probe](poll-wakeup.txt). See the [test design](../docs/qnx-behaviour.md#waking-a-blocked-poll) for the injected condition and watchdog.

The rebuilt compiler passed `scripts/goqnx --arch amd64 demo` and `scripts/goqnx --arch arm64 demo`. The [x86-64](demo-amd64.txt) and [ARM64](demo-arm64.txt) transcripts cover 10,000 goroutines, explicit garbage collection, file I/O, signals, HTTP and TCP descriptor reuse. The ARM64 command also ran the four short suites and 20 ordering repetitions described below.

The initial ARM64 `go/internal/srcimporter` test timed out during type checking at 30 minutes. A [separate rerun](arm64/srcimporter-retest.jsonl) with the same staged sources and a 100-minute limit finished in 312 seconds. Five tests passed. The short-mode and native-cgo skips remain in the log. The rerun used the original dual-target patch.

On ARM64, `uname -m` returned the board name `QEMU_virt`. Go's distribution tool treated it as an unknown CPU, which broke `crypto.TestPureGoTag`. The QNX path now uses the native tool's compiled architecture. The [guest retest](arm64/dist-crypto.txt) lists both QNX targets and passes the whole short crypto suite. It used the original dual-target checkout with only the corrected `cmd/dist/main.go` overlaid for the native tool. The resulting source change is in patch `7102d82408f2c76bf01850209b741a5cc997380414e32f28c560471c3ee1ffee`. Run `scripts/verify-toolchain` to check target discovery and `scripts/verify-std crypto` to repeat the package test.

The [x86-64](watchdog-amd64.txt) and [ARM64](arm64/watchdog.txt) package runs used the original dual-target patch and the revised QNX ticker. Each checked the thread's policy and priority after 100 consecutive FIFO waits. The watchdog now raises priority only around the native wait and timestamp, then restores the caller's schedule before Go resumes.

The [x86-64](servo-long-amd64.txt) and [ARM64](arm64/servo-long.txt) controller runs passed the sample-count, priority, timing, pulse delivery and axis checks. Run `GOQNX_SERVO_SECONDS=30 scripts/verify-servo` on a two-CPU guest with `GOQNX_ARCH=amd64` or `GOQNX_ARCH=arm64`. Earlier runs under concurrent host load fell below the sample minimum. Keep the host quiet when comparing timings. The verifier still requires at least 900 steps per second and a threefold reduction in the late-step rate. The archived client counted transport and status failures. The new client also checks for incomplete response bodies.

## ARM64

### Complete short suites on patch `44d36fab`

| Network poller | Packages reporting | Pass | Fail | Skip | Raw event digest | Named outcomes |
| --- | ---: | ---: | ---: | ---: | --- | --- |
| [Default](std-arm64-default-full/summary.md) | 380 / 380 | 7,840 | 0 | 340 | [SHA-256](std-arm64-default-full/raw-log.sha256) | [TSV.gz](std-arm64-default-full/outcomes.tsv.gz) |
| [QNX pulses](std-arm64-pulse-full/summary.md) | 380 / 380 | 7,840 | 0 | 340 | [SHA-256](std-arm64-pulse-full/raw-log.sha256) | [TSV.gz](std-arm64-pulse-full/outcomes.tsv.gz) |

Each guest had two virtual CPUs, 3 GiB of RAM and a fresh 2 GiB data disk. The [default guest](std-arm64-default-full/target-memory.txt) and [pulse guest](std-arm64-pulse-full/target-memory.txt) booted separately. Both ran one package at a time with a 100-minute package timeout and uncached test results. Both the test command and the log writer exited successfully. Each run had 250 packages with passes, 11 with no passing tests and 119 with no test files. No package failed to build or lacked a terminal result.

[Reproduce the runs](../docs/qemu.md#reproduce-the-two-clean-arm64-runs). From the repository root, verify the reports and compare the package, test name and outcome columns independently of duration and execution order. The two event logs have different hashes and the same 8,180 named outcomes.

```bash
for mode in default pulse; do
  (cd "evidence/std-arm64-$mode-full" && sha256sum -c SHA256SUMS)
done
cmp evidence/std-arm64-{default,pulse}-full/packages.tsv
diff -u <(gzip -dc evidence/std-arm64-default-full/outcomes.tsv.gz | cut -f1-3 | LC_ALL=C sort) \
        <(gzip -dc evidence/std-arm64-pulse-full/outcomes.tsv.gz | cut -f1-3 | LC_ALL=C sort)
```

### Diagnostic runs and fixes

The [seven-package serial retest](std-arm64-fixed/summary.md) on patch `44d36fab` passed all seven affected packages, with 1,168 passes, zero failures and 134 skips. The 3 GiB guest used two virtual CPUs. Run `GOQNX_ARCH=arm64 GOMAXPROCS=3 GOQNX_TEST_PARALLEL=1 GOQNX_TEST_TIMEOUT=100m scripts/verify-std crypto go/internal/srcimporter internal/platform go/types net os runtime` after [preparing the guest](../docs/qemu.md#run-the-standard-library-suite). The original suite and retest remain separate.

The [first complete short suite](std-arm64-parallel/summary.md) on patch `b8dab670` covered 380 packages. It ran two packages at a time on a 2 GiB guest with a 30-minute timeout. Of 261 packages with test files, 243 passed tests, 11 had no passing tests and seven needed follow-up. The 7,597 passes, two explicit failures and 325 skips count top-level events. Several timeouts ended a package without emitting a test failure event, so use the package table as well.

Two packages used the board name as the CPU. Four others reached their package timeout during source import, type checking, network I/O or filesystem tests. Two runtime cleanup subprocesses exceeded their own deadlines. A separate diagnostic run of `go/types` stopped advancing at `TestCheck/importdecl0` and was interrupted to collect stacks. The isolated subtest passed on two virtual CPUs and the package passed with `-cpu=1`, with 159 passes and four skips.

The [six-package retest](std-arm64-serial/summary.md) on patch `7102d824` ran one package at a time on a 2 GiB guest with two virtual CPUs and the default target CPU setting. All six passed, including `go/types` and `os`, for 675 top-level passes and 72 skips. This run did not include `runtime`.

The [platform generation test](arm64/platform-retest.txt) checks the target table by compiling `cmd/dist` from source on the guest. It reproduced the same board-name error as crypto. With the corrected source staged in a separate guest tree, `TestGenerated` passed in 604.52 seconds. Run `GOQNX_ARCH=arm64 scripts/verify-std internal/platform` on the updated checkout.

The dual-target patch starts at [2d6089d](https://github.com/krishnakumar-101/go-on-qnx/commit/2d6089d736bedc6cfe07d40ddbe34995ca285295). Its SHA-256 is `b8dab670fbcbfa7236fbbd2cc2e6d6fe34554d4765a30d03c03733020c9985c4`. The ARM64 guests ran QNX 8.0.0 under QEMU on an x86-64 host. The logs omit local directory prefixes. [Reproduce the runs](../docs/qemu.md#arm64-guest).

| Check | What ran |
| --- | --- |
| [Host build](arm64/host.txt) | `scripts/verify-host` built the standard library, Go tools and samples for ARM64 without the SDP. The host checked the ELF machine, runtime loader, TLS segment and libc dependency. |
| [Guest programs](arm64/guest.txt) | SDK ABI probe, pure Go and SDK-linked smoke programs, HTTP and TCP with `qnxpulse`, nine QNX package tests and the priority example. The server handled clients at priorities 10, 21 and 40. |
| [Guest toolchain](arm64/native-toolchain.txt) | On a separate ARM64 guest running stock QEMU 8.2.2, `scripts/verify-toolchain` staged Go sources and tools. The guest ran gofmt, vet, build, run and test with no C compiler installed. The sample test and the short suites for `strings`, `sort` and `container/heap` passed. |
| [Go tests](arm64/stdlib.txt) | `scripts/verify-arm64` ran the short suites for `cmp`, `container/heap`, `sync/atomic` and `os/signal`, then repeated the two ordering tests ten times each. |
| [Unmodified hey](arm64/hey.txt) | `scripts/verify-ecosystem` built hey v0.1.4 and ran it against the Go HTTP server on guest loopback. All 80 responses were HTTP 200. |
| [NATS and JetStream](arm64/nats.txt) | The downstream QNX patch for NATS 2.15.3 passed publish/subscribe, file-backed storage, resource reporting and memory sizing on ARM64. |
| [External Go module](arm64/external-module.txt) | A separate module in a path with spaces built with `-trimpath` and ran both a program and a test binary in all four combinations of amd64, arm64, pure Go and cgo. The cgo variant called C to double 21. |
| [x86-64 regression](arm64/amd64-regression.txt) | The same patch built and ran the SDK-linked samples and pulse networking checks on the x86-64 guest. |

Two upstream tests skipped. `TestUnaligned64` requires a 32-bit target. `TestDetectNohup` requires `/usr/bin/nohup`, absent from the image. In a [separate check](arm64/sighup.txt) the guest shell ignored SIGHUP with `trap '' HUP` and executed the same signal test binary with `-test.run='^TestDetectNohup$' -check_sighup_ignored -test.v`. The child detected the inherited signal disposition. The original skip remains in the log.

### Why the emulator matters

On Ubuntu QEMU 8.2.2, 19 of 20 sequential-consistency repetitions failed. With the [upstream AArch64 ordering fix](https://github.com/qemu/qemu/commit/9567b4d2c38cf9a44bdcda39163c01d7dc23bd55) backported to QEMU 8.2.2, all 20 passed. The [comparison](arm64/ordering.txt) uses the same `atomic.test` SHA-256, QNX disk and two virtual CPUs. The guest program and ordering assertions were unchanged. The guest programs, four cross-built short suites and hey above ran on the corrected emulator.

## QNX 8.0 x86-64 validation

After the wake-pipe fix, the [full default suite](std-amd64-wakeup/summary.md) and [full pulse suite](std-amd64-pulse-final/summary.md) on patch `44d36fab` each finished all 381 packages and recorded 7,849 passes, zero failures and 344 skips. Compare the [default options](std-amd64-wakeup/options.txt) and [pulse options](std-amd64-pulse-final/options.txt). An earlier attempt lost its SSH connection during fixture setup before running tests. The fresh default run started from a rebooted guest.

The [full pulse run](std-amd64-pulse/summary.md) used the same guest and patch as the default serial run below. Adding `GOQNX_TEST_TAGS=qnxpulse` produced the same 7,849 passes, zero failures and 344 skips. Compare the [pulse flags](std-amd64-pulse/options.txt) and [raw log digest](std-amd64-pulse/raw-log.sha256) with the [default flags](std-amd64/options.txt) and [digest](std-amd64/raw-log.sha256). The two runs cover the same packages and are counted separately.

The [complete serial run](std-amd64/summary.md) on patch `7102d824` used a 3 GiB, two-CPU guest with `GOMAXPROCS=3 GOQNX_TEST_PARALLEL=1 GOQNX_TEST_TIMEOUT=20m scripts/verify-std`. All 381 packages finished. The 7,849 top-level passes, zero failures and 344 skips come from one invocation. The ten packages with no passing tests include six with no top-level outcomes and four with skips only. [Package manifest](std-amd64/packages.tsv) · [Run options](std-amd64/options.txt) · [Checksums](std-amd64/SHA256SUMS).

The [full parallel run](std-amd64-parallel/summary.md) used patch `b8dab670`, a 1.5 GiB guest, four CPUs, two packages in parallel and a ten-minute timeout. Of 381 packages, 248 passed, 120 had no test files and ten had no passing tests. Two packages timed out and the runtime encountered memory allocation failures. The [serial retest](std-amd64-serial/summary.md) on two CPUs with 3 GiB passed all three affected packages, with 685 top-level passes and 67 skips. Reproduce it with `GOQNX_TEST_PARALLEL=1 GOQNX_TEST_TIMEOUT=20m scripts/verify-std go/types net/http/cgi runtime`. These reports retain separate counts. Each includes the original event stream's digest in `raw-log.sha256`. The raw streams remain on the test host. The command paths in `options.txt` use `<repo>` for the checkout.

Patch `929d3c21…` passed three focused runs on QNX 8.0 x86-64. Patch `c982d941` changes only comments in Go source and the Perl syscall generator. Its QNX 8.0 smoke run covered hello, file operations, process execution, signals and HTTP. [Guest output](qnx8-comment-smoke.txt). The archived runs retain their original hashes.

| Mode | Selection | Packages | Top-level passes / failures / skips |
| --- | --- | ---: | ---: |
| [Default](std-retest-default/summary.md) | `go/internal/gcimporter`, `go/types`, `runtime`, `sync/atomic`, `syscall` | 5 passed | 786 / 0 / 73 |
| [Pulse](std-retest-pulse/summary.md) | `internal/poll`, `net`, `net/http/internal/http2`, `os`, `runtime/pprof` | 5 passed | 951 / 0 / 73 |
| [Default compatibility](std-compat-default/summary.md) | `internal/syscall/unix`, `net`, `os`, `os/signal`, `syscall` | 5 passed | 543 / 0 / 70 |

The selections overlap. Each run used one package at a time. The default run used a 3 GiB guest, prebuilt `objdump`, and a cross-built runtime cgo helper. Each report includes its target memory, patch and runner hashes, options, manifest, and compressed JSON event log.

- The host toolchain linked the pure-Go binaries without the SDK. Local QNX SDP builds linked four default and two pulse binaries. [Host and SDK checks](host-and-sdk.txt).
- Unmodified `hey` returned 80 HTTP 200 responses against each poller. [Default transcript](hey-default.txt) · [Pulse transcript](hey-pulse.txt).
- NATS with the downstream compatibility patch passed Core pub/sub, a file-backed JetStream round trip, and `/varz`. [Transcript](nats-current.txt).
- The QNX package passed native message passing, pulses, priority inheritance, scheduling, timers, and memory-locking checks. [Transcript](qnx-package.txt).
- The priority example recorded the server running at each client's priority, including priorities 10, 21, and 40. [Transcript](priority.txt).
- The servo verifier passed on an isolated guest. A concurrent run with native compilation in a second VM failed the minimum sample count and priority comparison. Run this check alone on an idle host. The result describes this simulation only. It checked clamp and settle pulses and compared the control loop's late-step rate under HTTP load. [Application transcript](servo.txt).
- QNX ran `go build`, `go run`, `go vet`, and `go test` without a C compiler on the target. [Native toolchain transcript](native-toolchain.txt).
- A pulse-enabled `cmp` test binary runs without extra linker flags. An explicit request to link it internally returns an error. [Transcript](pulse-link.txt).
- Reproductions of the cgo thread-exit, process-exit, and SIGIO failures pass with the runtime fixes. [Transcript](runtime-corrections.txt).
- C probes show the QNX directory, rename, timestamp, and CPU timer behavior the port handles. [Probe output](qnx-behaviour.txt).

## Full runs with guest-native Go tools

Both full reference runs used patch `4fd415a2…` and accounted for all 381 selected packages. Each ran 249 `os` tests and 396 HTTP/2 tests without failures.

| Mode | Passing packages | Failing packages | Top-level passes / failures / skips |
| --- | ---: | ---: | ---: |
| [Default](std-native-default/summary.md) | 247 | 4 | 7,693 / 42 / 337 |
| [Pulse](std-native-pulse/summary.md) | 250 | 1 | 7,812 / 39 / 342 |

The default run hit memory exhaustion when packages and guest-native tool invocations overlapped. It also reproduced an interrupted file close. Both full runs built the runtime's cgo helper on a guest with cgo disabled, so some cgo-specific commands were absent from the helper. The runner now cross-builds that helper with the SDK and stages it on the target. The [first focused pulse rerun](std-pulse-regression/summary.md) includes that fixture and the runtime exit fixes. It passed HTTP/2, `os`, profiling and internal tracing. Its `runtime` and `go/types` runs still hit guest memory limits.

The compressed JSON event logs in these directories retain each test and subtest outcome. Host path prefixes were normalized for publication.

## Historical runs

- [Focused native compatibility checks](compat-native.txt) cover the directory descriptor and rewind fixes, terminal process groups, `fchmodat`, signal handling, multicast membership, and Unix datagrams. Foreground process-group tests skipped because the runner has no controlling TTY.
- [Runner validation](runner.txt) measures the Windows-mount logging overhead and verifies that an intentionally missing guest fixture is classified as a runner failure. The promoted v2 scripts also passed a separate end-to-end check with four native packages, full staging, a detached SSH master, and buffered output verified by checksum.
- Native [`poll()`](native-default-current.txt) and [`qnxpulse`](native-pulse-current.txt) smoke tests on the integrated patch passed, with unmodified `hey` returning 80 HTTP 200 responses in each mode. An earlier attempt on a different guest did not finish; that guest became unresponsive on SSH and serial, and the cause was not established. The retained checks ran on a responsive QNX guest.
- [Integrated default `poll()` baseline](std-default/notes.md): the [full short-mode report](std-default/summary.md) accounts for 381 selected packages: 244 pass, 3 fail, 14 with no tests passed, 120 with no test files, and zero build failures, classified runner failures, or missing results. The top-level totals are 7,555 pass, 79 fail, 478 skip. Go exited 1.
- Re-running `os` alone on that earlier patch reproduced the 78 failures. The [full failure list](std-default/os-reproduction/failures.md) and [compressed event log](std-default/os-reproduction/results.jsonl.gz) show the exact failing tests and subtests.
- [Full `qnxpulse` run](std-pulse/notes.md): the [full short-mode report](std-pulse/summary.md) also passed 241 of 261 packages (6 fail, 7,158 top-level passes, 85 fails, 438 skips), but `net/http/internal/http2` timed out at 240.67s and `runtime` exited early, so `poll()` remains the default. The [initial pulse run](std-pulse-initial/notes.md) and earlier [default](native-default.txt) and [pulse](native-pulse.txt) smoke transcripts retain their original, separate patch hashes.
- [Earlier full default run](std-default-previous/notes.md): all 381 packages are accounted for on `f7f063dd…`, including both runner failures. This is not the integrated patch's baseline.
- [Heap profiling before and after](pprof-followup.txt): `runtime/pprof` and `net/http/pprof` no longer panic in the two reproduced cases with the [separate patch](../patches/extra/go-qnx-pprof.patch). QNX documents that [`getrusage`](https://www.qnx.com/developers/docs/8.0/com.qnx.doc.neutrino.lib_ref/topic/g/getrusage.html) only fills CPU time fields. These focused cases do not alter the suite totals.
- [NATS without changes](nats-unmodified.txt) failed to build. [NATS with the downstream patch](nats-patched.txt) passed native Core pub/sub, file-backed JetStream and `/varz`; this is not unmodified ecosystem evidence.
- [Clean host bootstrap and SDK links](host-sdk.txt) passed on the integrated patch; `go build -tags=timetzdata std` also passed. The [earlier local CI run](host-ci.txt) is not a hosted run. The [codelab validation](codelab.txt) covers the preview and two native examples, not publication.

Standard-library run directories retain the package manifest, options, report and raw-log checksums. Where present, `launcher.sha256` records the original launcher output hashes; `SHA256SUMS` uses the retained summary's hash. Verify the raw event and stderr checksums against the corresponding files in the local `out/std-*` run directory. The full logs, binaries, guest images and SSH keys are not included here.

## Attempts with no native test outcomes

| Local run directory | Blocker |
| --- | --- |
| `out/std-20261209T130714Z.1YTYDcTe/` | SSH banner timeout before tests. |
| `out/std-20261209T130756Z.VQU0sRv4/` | Copied GOROOT lacked generated timezone data (`undefined: zipdata`). Cross-build failures from that run are not runtime results. |
| `out/std-20261209T132148Z.EoRKFH40/` | The GOROOT changed during fixture staging (`tar: src/runtime: file changed as we read it`). No tests started. |
