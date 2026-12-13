# Results

Recorded output from QNX OS 8.0.0 guests (x86-64 and ARM64 under QEMU). Every transcript starts with the guest's `uname -a`. Each standard-library run directory carries a `SHA256SUMS` file; run `sha256sum -c SHA256SUMS` inside it to check the files.

For a searchable, offline view of everything here, download **go-qnx-evidence** from a [successful main build](https://github.com/krishnakumar-101/go-on-qnx/actions/workflows/verify.yml?query=branch%3Amain) and open the HTML file.

## Go standard library, `go test -short std`

| Guest | Poller | Report | Packages | Passed | Failed | Skipped |
| --- | --- | --- | ---: | ---: | ---: | ---: |
| x86-64 | default (`poll`) | [summary](std-amd64-default/summary.md) | 381 / 381 | 7,849 | 0 | 344 |
| x86-64 | QNX pulses (`ionotify`) | [summary](std-amd64-pulse/summary.md) | 381 / 381 | 7,849 | 0 | 344 |
| ARM64 | default (`poll`) | [summary](std-arm64-default/summary.md) | 380 / 380 | 7,840 | 0 | 340 |
| ARM64 | QNX pulses (`ionotify`) | [summary](std-arm64-pulse/summary.md) | 380 / 380 | 7,840 | 0 | 340 |

The two ARM64 runs used fresh guests and agree on all 8,180 named top-level outcomes. Each directory holds the package table (`packages.tsv`), a compressed ledger of every named outcome (`outcomes.tsv.gz`), the guest identity, Go version, flags, patch digest and timing.

## Real-time servo: C controller + Go gateway

| Guest | Steps > 500 µs late, priority 10 | Steps > 500 µs late, priority 50 | HTTP requests |
| --- | ---: | ---: | ---: |
| x86-64 | 15.01% | 1.74% | 104,651 / 104,651 |
| ARM64 | 22.20% | 3.30% | 3,990 / 3,990 |

- [x86-64 trial](servo-long-amd64.txt) · [ARM64 trial](arm64/servo-long.txt): full timing distributions, 30 s per phase, controller and gateway sharing one virtual CPU under HTTP load and garbage collection.
- [Clamp and settle run](servo.txt): the gateway commands a target beyond the axis limit; the controller clamps and settles it and the gateway receives both pulses.

## Go on QNX

| What | x86-64 | ARM64 |
| --- | --- | --- |
| Runtime: 10,000 goroutines, channels, timers, GC, files, signals, HTTP metrics | [amd64.txt](final/amd64.txt) | [arm64.txt](final/arm64.txt) |
| `go build`, `go run`, `go vet`, `go test` running on the QNX guest | [native-toolchain.txt](native-toolchain.txt) | [arm64/native-toolchain.txt](arm64/native-toolchain.txt) |
| Package `qnx`: messages, pulses, names, timers, priorities | [package-amd64.txt](final/package-amd64.txt) · [qnx-package.txt](qnx-package.txt) | [package-arm64.txt](final/package-arm64.txt) |
| Client priority inherited by a Go server thread (10 → 21 → 40) | [priority.txt](priority.txt) | |
| Unmodified `hey` v0.1.4, both pollers | [default](final/hey-amd64-default.txt) · [pulses](final/hey-amd64-qnxpulse.txt) | [default](final/hey-arm64-default.txt) · [pulses](final/hey-arm64-qnxpulse.txt) · [hey.txt](arm64/hey.txt) |
| NATS server v2.15.3 with file-backed JetStream | [nats-amd64.txt](final/nats-amd64.txt) | [nats-arm64.txt](final/nats-arm64.txt) · [nats.txt](arm64/nats.txt) |
| External Go module cross-compiled from Linux (paths with spaces) | | [external-module.txt](arm64/external-module.txt) |
| ARM64 guest image and identity | | [guest.txt](arm64/guest.txt) |
| Two-guest live demo | [live-demo.txt](final/live-demo.txt) | |
| QNX behaviour probes ([notes](../docs/qnx-behaviour.md)) | [qnx-behaviour.txt](qnx-behaviour.txt) | |

`final/SHA256SUMS` covers the files in `final/`.

## Reproduce

[docs/qemu.md](../docs/qemu.md) gives the commands that produced each file: `scripts/verify-std`, `scripts/verify-servo`, `scripts/verify-toolchain`, `scripts/verify-package`, `scripts/verify-ecosystem`, `scripts/verify-nats` and `scripts/probe-behaviour`.
