# Go on QNX 8.0 | Judge’s guide

**Watch the controller first.** A Go service accepts HTTP commands for a simulated axis. A separate C process runs the 1 kHz loop. Ask for 500°, and the controller limits the axis to 170°. The gateway receives separate QNX pulses when the controller clamps the command and when the axis settles. The [controller](../examples/servo/servoctl.c) and [gateway](../examples/servo/gateway/main.go) show both ends of the exchange.

[Read the live demo transcript](../evidence/final/live-demo.txt) or [reproduce it on both guests](demo-script.md).

## Does priority matter when Go is busy?

We put the gateway and controller on the same virtual CPU. Eight HTTP clients requested state while another drove heap allocations and garbage collection. We counted steps that woke more than 500 microseconds late. Each idle or loaded phase lasted 30 seconds. The rates below come from the two loaded single-CPU phases. Request totals also include a third loaded phase with both CPUs available.

| QNX 8.0.0 guest | Priority 10 | Priority 50 | HTTP requests, all three phases | Recorded trial |
| --- | ---: | ---: | ---: | --- |
| x86-64 | 4,439 / 29,565 (15.01%) | 512 / 29,477 (1.74%) | 104,651 succeeded, 0 failed | [Full timing distribution](../evidence/servo-long-amd64.txt) |
| ARM64 | 6,853 / 30,869 (22.20%) | 1,008 / 30,565 (3.30%) | 3,990 succeeded, 0 failed | [Full timing distribution](../evidence/arm64/servo-long.txt) |

Raising the controller priority reduced the late-step rate on both guests. The logs also include worst cases, idle baselines, pulse counts and GC statistics. These measurements came from QEMU on a laptop. They cannot establish a physical board’s worst-case latency. Each transcript identifies the tested patch.

## Can another developer use it?

- [Build an external Go module](getting-started.md) on Linux x86-64 or WSL2. Pure Go uses Go’s own linker. C interoperability requires the licensed SDP. The [external module transcript](../evidence/arm64/external-module.txt) exercises paths containing spaces.
- Inspect the [x86-64](../evidence/final/amd64.txt) and [ARM64](../evidence/final/arm64.txt) demo runs. Each includes 10,000 goroutines, timers, explicit GC, file I/O, signals, process execution, an HTTP metrics endpoint and TCP deadline tests.
- See the compiler run **inside QNX** on [ARM64](../evidence/arm64/native-toolchain.txt) and [x86-64](../evidence/native-toolchain.txt). The guest can build and run Go programs without a local C compiler.
- Verify native QNX messaging, priorities, timer waits and memory locking on [x86-64](../evidence/final/package-amd64.txt) and [ARM64](../evidence/final/package-arm64.txt). The [priority example](../evidence/priority.txt) shows the same server thread handling clients at 10, 21 and 40.

## Does it run real applications?

| Workload | x86-64 | ARM64 |
| --- | --- | --- |
| Unmodified hey v0.1.4, default networking | [80 HTTP 200s](../evidence/final/hey-amd64-default.txt) | [80 HTTP 200s](../evidence/final/hey-arm64-default.txt) |
| Unmodified hey v0.1.4, QNX pulse networking | [80 HTTP 200s](../evidence/final/hey-amd64-qnxpulse.txt) | [80 HTTP 200s](../evidence/final/hey-arm64-qnxpulse.txt) |
| NATS v2.15.3 with the [downstream patch](../patches/extra/nats-server-v2.15.3-qnx.patch) | [Core pub/sub, JetStream and memory metrics](../evidence/final/nats-amd64.txt) | [Core pub/sub, JetStream and memory metrics](../evidence/final/nats-arm64.txt) |

## What passed on the final patch?

Each row below is one invocation of Go’s short tests on patch `44d36fab`. The package and test counts overlap across runs. Skips remain separate.

| Selection | Packages | Top-level passes | Failures | Skips |
| --- | --- | ---: | ---: | ---: |
| [x86-64 default](../evidence/std-amd64-wakeup/summary.md) | 381 selected, 251 with passes | 7,849 | 0 | 344 |
| [x86-64 pulses](../evidence/std-amd64-pulse-final/summary.md) | 381 selected, 251 with passes | 7,849 | 0 | 344 |
| [ARM64 default](../evidence/std-arm64-default-full/summary.md) | 380 selected, 250 with passes | 7,840 | 0 | 340 |
| [ARM64 pulses](../evidence/std-arm64-pulse-full/summary.md) | 380 selected, 250 with passes | 7,840 | 0 | 340 |

Every package reported a result. On x86-64, 120 packages had no test files and ten had no passing tests. On ARM64, 119 had no test files and 11 had no passing tests. Select **List skipped tests** in the offline viewer to inspect each full run.

The [earlier ARM64 sweep](../evidence/std-arm64-parallel/summary.md) identified seven packages that needed follow-up. All seven passed the [focused retest](../evidence/std-arm64-fixed/summary.md) and both full runs above. The two [fresh guest runs](qemu.md#reproduce-the-two-clean-arm64-runs) agreed on every named top-level outcome, including the skips.

## What changed after failures?

| Observation | Correction and verification |
| --- | --- |
| 19 of 20 atomic ordering repetitions failed on stock QEMU 8.2.2 | The [same test binary](../evidence/arm64/ordering.txt) passed 20 of 20 after the [emulator ordering fix](qemu.md#arm64-guest). |
| The board name QEMU_virt broke native Go architecture discovery | Use the compiled CPU architecture on QNX. Both [crypto](../evidence/arm64/dist-crypto.txt) and [target generation from source](../evidence/arm64/platform-retest.txt) passed. |
| An interrupted write could leave a poller asleep | Retry EINTR. [Injected interruptions](../evidence/poll-wakeup.txt) stalled both old builds. The corrected builds completed 100 pipe deadlines each. |
| Elevated FIFO priority could persist into Go bookkeeping | Restore the original schedule inside the native wait. [The test](../qnx/qnx_test.go) checks it after 100 ticks. |
| An earlier run exposed 78 filesystem failures | [Original failure events](../evidence/std-default/os-reproduction/results.jsonl.gz), [QNX path semantics](qnx-behaviour.md) and the final package tables show the investigation and 249 passing os tests on each target. |
| Overlapping compilers and runtime helpers exceeded guest resources | [First run](../evidence/std-amd64-parallel/summary.md), [three-package retest](../evidence/std-amd64-serial/summary.md) and a complete serial rerun on a 3 GiB guest. |

## Reproduce or review

Start with the [build guide](getting-started.md), [guest configuration](qemu.md) and [recording guide](demo-script.md). On a prepared guest, run the following from the repository root. Choose the matching architecture. The standard-library run needs its own guest as described in the [suite instructions](qemu.md#run-the-standard-library-suite).

```sh
export GOQNX_ARCH=arm64
export GO_QNX_GOROOT="$(scripts/goqnx --arch "$GOQNX_ARCH" env GOROOT)"
scripts/goqnx --arch "$GOQNX_ARCH" demo
scripts/verify-poll-wakeup
scripts/verify-package
scripts/verify-ecosystem
GOQNX_BUILD_TAGS=qnxpulse scripts/verify-ecosystem
GOQNX_SERVO_SECONDS=30 scripts/verify-servo
```

For the offline viewer, run `python3 scripts/showcase` and open `out/proof/Go-on-QNX.html`. Each new suite directory includes a package table, invocation, runner hashes, source revision, guest details, compressed test outcomes and the digest of the raw JSON. Run `sha256sum -c SHA256SUMS` inside a report directory, then inspect `gzip -dc outcomes.tsv.gz`. The [full evidence index](../evidence/README.md) keeps the historical results and limitations.

The project is maintained downstream. See the [native QNX work](https://github.com/krishnakumar-101/go-on-qnx/pull/7), [ARM64 port](https://github.com/krishnakumar-101/go-on-qnx/pull/9), [compiler package and validation](https://github.com/krishnakumar-101/go-on-qnx/pull/10), [upstream codelab contribution](https://github.com/qnx/codelabs/pull/122), [closed Go proposal](https://github.com/golang/go/issues/83946) and [source attribution](provenance.md). The contribution and proposal do not imply upstream endorsement.
