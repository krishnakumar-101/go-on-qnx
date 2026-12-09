id: go-on-qnx-8
title: Your first Go program on QNX 8.0
summary: Build a Go cross-compiler on Linux, run a native QNX executable in QEMU, and verify a small HTTP service.
categories: Getting Started
tags: intermediate
platforms: QEMU
published: 2026-12-09
featured: false
status: draft
feedback_link: https://github.com/qnx/codelabs/issues

# Your first Go program on QNX 8.0

## Overview
Duration: 2:00

Build a Linux-hosted Go toolchain that targets QNX OS 8.0 on x86-64. First, run a program that prints its operating system and architecture. Then query a Go HTTP service running inside the same guest.

### What you need

- A Linux x86-64 host or Ubuntu on WSL2, with Git, Go 1.27.2, binutils, Python 3, QEMU, OpenSSH and `curl`.
- A licensed [QNX SDP 8.0 installation](https://qnx.software/en/developers/get-started/qnx-everywhere) with `qcc`, `mkqnximage` and the x86-64 build target.
- A copy of the [Go on QNX port](https://github.com/krishnakumar-101/go-on-qnx). Run the following commands from its root directory. The QNX SDP and guest images are not included.

## Build the cross-toolchain
Duration: 8:00

Check that your host Go installation is on `PATH` and run the port's build and verification scripts:

```bash
go version
scripts/build-host
scripts/verify-host
```

`build-host` checks out the exact Go source revision in `upstream.env` and applies the port. The resulting toolchain runs on Linux. Look for `PASS compiler emitted a qnx/amd64 object` in the verifier output.

## Boot the QNX guest
Duration: 4:00

Point `GOQNX_SDP` at your SDP if it is not installed in `~/qnx800`. Load the SDP environment, then start QEMU:

```bash
source "${GOQNX_SDP:-$HOME/qnx800}/qnxsdp-env.sh"
scripts/qnx-vm up
scripts/qnx-vm status
```

Expect `QEMU guest running` and a guest identity including `QNX ... 8.0.0 ... x86_64`. The VM exposes SSH and HTTP forwards only on your host loopback. If those ports are already taken, set `GOQNX_VM_SSH_PORT` and `GOQNX_VM_HTTP_PORT` before starting a guest with a fresh `GOQNX_VM_DIR`.

## Cross-compile and run a Go executable
Duration: 4:00

```bash
mkdir -p out
cat > out/first.go <<'EOF'
package main

import (
    "fmt"
    "runtime"
)

func main() {
    fmt.Printf("Hello from %s/%s\n", runtime.GOOS, runtime.GOARCH)
}
EOF

export PATH="$PWD/scripts:$PATH"
GOOS=qnx GOARCH=amd64 CGO_ENABLED=1 CC=qnx-cc \
    work/go/bin/go build -o out/first out/first.go
readelf -l out/first | grep interpreter
scripts/qnx-vm run out/first
```

The interpreter should be `/usr/lib/ldqnx-64.so.2`. `run` transfers the binary over SSH and prints the guest output: `Hello from qnx/amd64`. Do not run the binary directly on Linux; it is linked for QNX.

## Verify an HTTP service on the guest
Duration: 4:00

```bash
scripts/build-qnx http
scripts/verify-qnx http
```

The verifier starts a Go HTTP process in QNX, calls `/healthz` from Linux through a loopback forward, and reads `/metrics`. The health response identifies `qnx/amd64`; `goqnx_proc_processes` is computed from the guest's `/proc`. The verifier stops its HTTP process when it finishes.

## Next steps and cleanup
Duration: 1:00

When you are finished, stop the VM with `scripts/qnx-vm down`. This keeps the local disk image for your next run. See the port's `docs/qemu.md` for troubleshooting and the standard-library test runner.
