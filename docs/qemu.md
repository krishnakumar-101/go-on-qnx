# Run the port in QNX 8.0 under QEMU

Building pure-Go QNX executables needs only the patched Go toolchain ([README](../README.md#build-and-run)). Everything on this page runs them, or builds cgo programs, and needs a licensed QNX SDP 8.0 on Linux x86-64 or Ubuntu under WSL2, with QEMU for the chosen guest architecture, OpenSSH and Python 3. The host must be able to run `mkqnximage`. An existing QNX 8.0 machine reachable over SSH also works.

## Start a local x86-64 QEMU guest

```sh
source ~/qnx800/qnxsdp-env.sh
scripts/qnx-vm up
scripts/qnx-vm status
```

The first run builds a QNX disk and boot image with `mkqnximage` and creates a dedicated SSH key. The tool keeps its state in `${XDG_CACHE_HOME:-$HOME/.cache}/go-on-qnx/guest`. It uses KVM when accessible and software emulation otherwise. Host loopback ports 12222 and 18080 forward to guest SSH and port 8080. Set `GOQNX_SDP`, `GOQNX_VM_DIR`, `GOQNX_VM_SSH_PORT`, or `GOQNX_VM_HTTP_PORT` to override the defaults. Use `GOQNX_VM_HTTP_PORT=none` to disable the HTTP forward. Use the same VM directory for subsequent commands.

If the guest's stock OpenSSH configuration fails to start, the tool can use its local serial console to start key-only SSH. Inspect `boot.log` in the VM directory for boot failures. QNX installations with OpenSSH 10.4p1 and an older image generator may require the `sshd-auth` image snippet, which the tool adds. [QNX image generator reference](https://qnx.com/developers/docs/8.0/com.qnx.doc.neutrino.utilities/topic/m/mkqnximage.html) · [QNX OpenSSH release notes](https://qnx.com/developers/docs/relnotes8.0/com.qnx.doc.release_notes/topic/8.0.5_prod_release_notes/8.0.5_networking.html)

## ARM64 guest

Install `qemu-system-aarch64` on the Linux host. In QNX Software Center select the SDP 8.0 AArch64 runtime and compiler, QEMU Virtualization Drivers (Startup), Virtualization Drivers (Block), and the VirtIO network driver. The launcher checks for `startup-qemu-virt`, `devb-virtio`, and `devs-vtnet_mmio.so`. A guest that reaches the kernel and stops before mounting its disk needs the block driver in its boot image.

Use a QEMU build containing [the AArch64 store-release ordering fix](https://github.com/qemu/qemu/commit/9567b4d2c38cf9a44bdcda39163c01d7dc23bd55). On an x86 host, older multithreaded TCG builds can reorder an ARM64 release store and a subsequent acquire load. This breaks Go's sequentially consistent atomics even when ordinary smoke programs work. See [QEMU issue 4872](https://gitlab.com/qemu-project/qemu/-/issues/4872).

Run `scripts/build-host` once for both targets. In a fresh shell at the repository root, run

```sh
export GOQNX_ARCH=arm64 GOQNX_SSH_CONNECT_TIMEOUT=30
scripts/verify-host out/qnx-arm64
source ~/qnx800/qnxsdp-env.sh
scripts/qnx-vm up
scripts/qnx-vm status                    # QEMU_virt aarch64le
GO_QNX_OUTPUT=out/qnx-arm64 scripts/verify-qnx hello runtime os http netpoll
export GO_QNX_OUTPUT="$PWD/out/arm64"
scripts/build-qnx hello runtime os http netpoll
scripts/verify-qnx hello runtime os http netpoll
GOQNX_BUILD_TAGS=qnxpulse GO_QNX_OUTPUT=out/arm64-pulse scripts/build-qnx http netpoll
GO_QNX_OUTPUT=out/arm64-pulse scripts/verify-qnx http netpoll
scripts/verify-package
scripts/verify-arm64
scripts/verify-ecosystem                 # unmodified hey on guest loopback
scripts/verify-toolchain                 # cold native build, allow time under emulation
scripts/qnx-vm down
```

The ARM64 launcher uses QEMU’s Cortex-A57 CPU with software emulation and VirtIO MMIO devices. It uses `guest-arm64` under the same cache root, SSH port 12272 and HTTP port 18082. Keep `GOQNX_ARCH=arm64` set for all guest commands. Unset any overrides pointing to an x86-64 guest first. For direct Go commands use `GOOS=qnx GOARCH=arm64`. For cgo, set `CGO_ENABLED=1` and put `scripts` on your PATH with `CC=qnx-cc`.

The ordering check requires at least two virtual CPUs. If it fails, stop the guest, put a corrected `qemu-system-aarch64` first on PATH, then start the guest again. A running VM keeps its original emulator. The recorded comparison used QEMU v8.2.2 with the two AArch64 post-store barriers from the linked commit backported to `target/arm/tcg/translate-a64.c`. To build that configuration from a clean QEMU v8.2.2 checkout with the QEMU build dependencies installed, run

```sh
curl -fsSL https://github.com/qemu/qemu/commit/9567b4d2c38cf9a44bdcda39163c01d7dc23bd55.patch -o release.patch
git apply --include=target/arm/tcg/translate-a64.c release.patch
mkdir build-arm64 && cd build-arm64
../configure --target-list=aarch64-softmmu --enable-slirp --disable-docs
ninja qemu-system-aarch64
export PATH="$PWD:$PATH"
```

## Run a QNX binary

```sh
scripts/verify-host out/qnx        # pure-Go executables, linked by Go
scripts/qnx-vm run out/qnx/hello
```

The runner uploads the binary to a private directory under the guest's `/tmp`, preserves the argument boundaries and exit status, and removes its copy. Use `scripts/qnx-vm ssh uname -a` to identify the target, `scripts/qnx-vm ssh` for a shell, and `scripts/qnx-vm down` to stop the virtual machine. The disk persists for the next run.

For an existing machine, use `GOQNX_SSH=qnx8 scripts/run-guest path/to/binary`, where `qnx8` is an SSH destination with key access. The target needs `mktemp` and a writable `/tmp`.

## cgo programs and the pulse poller

Programs that use cgo link through `qcc`. The scripts put a small wrapper, `scripts/qnx-cc`, on `PATH` as the C compiler:

```sh
scripts/probe-sdk                  # a C program, to check the SDP itself
scripts/build-qnx                  # the samples, with cgo
scripts/verify-qnx                 # run them on the guest
```

The `ionotify()` poller is selected with a build tag and needs cgo. The Go driver supplies the pulse bridge even for programs that do not import cgo themselves. The linker uses `qcc` for that bridge.

```sh
export GOQNX_BUILD_TAGS=qnxpulse GO_QNX_OUTPUT="$PWD/out/pulse"
scripts/build-qnx hello http netpoll
scripts/verify-qnx hello netpoll
bash scripts/verify-ecosystem      # unmodified hey against the HTTP sample
```

`verify-ecosystem` builds the upstream `hey` module and the HTTP sample with the selected poller. It starts the sample on QNX and checks for 80 HTTP 200 responses from `hey` on the guest's loopback interface. Enable the guest's HTTP forward for the health and metrics checks.

## Package `qnx` and the servo example

```sh
scripts/verify-package             # package qnx's tests, natively
scripts/verify-servo               # C controller + Go gateway, with timing tables
```

`verify-servo` builds `examples/servo/servoctl.c` with `qcc` and the gateway and load generator with Go, starts them on the guest, and measures the control loop's wake-up lateness with the gateway idle and loaded. It runs three cases: everything bound to CPU 0 with the control thread at priority 50, the same at priority 10, and all CPUs with the gateway's watchdog waiting at priority 40. Set `GOQNX_SERVO_SECONDS` to change the 10 seconds per phase. The guest should have at least two CPUs.

The watchdog uses `Ticker.WaitFIFO` for the priority-40 case. It raises the waiting thread’s priority in native code, samples the clock and observed priority after the pulse, then restores the previous schedule before returning to Go. The reported timestamp measures the native wake-up. Go bookkeeping and garbage collection run at normal priority.

The [summary script](../scripts/summarize-servo) checks that the controller clamps and settles the target, that the gateway receives both pulses, and that the elevated-priority controller has a lower late-step rate under the same type of load. The idle rows make host scheduling jitter visible. Use the timings to compare the example's configurations on the test machine.

## Run the Go toolchain on QNX

```sh
scripts/verify-toolchain
```

This links the Go command, compiler, assembler, linker and vet for QNX, copies them and the standard library's source to `/data` on the guest, and runs `go build`, `go run`, `go vet` and `go test` there. The guest has no C compiler, so `CGO_ENABLED` is 0 on the target. Use a guest with at least 512 MiB free in `/data`. If the existing disk is too small, set `GOQNX_VM_DIR` to a fresh directory and start it with `GOQNX_VM_DATA_MB=2048`.

## Run the standard-library suite

Start a dedicated test guest with a fresh VM directory, a separate SSH port and a larger disk:

```sh
export GOQNX_VM_DIR="$HOME/.cache/go-on-qnx/std-guest"
export GOQNX_VM_SSH_PORT=12232 GOQNX_VM_HTTP_PORT=none
export GOQNX_VM_DATA_MB=3072 GOQNX_VM_MEM_MB=3072 GOQNX_VM_CPUS=2
scripts/qnx-vm up
GOMAXPROCS=3 GOQNX_TEST_PARALLEL=1 bash scripts/verify-std
GOMAXPROCS=3 GOQNX_TEST_PARALLEL=1 GOQNX_TEST_TAGS=qnxpulse bash scripts/verify-std
```

The disk-size options apply when the image is first built; the script does not resize an existing guest. Use the complete GOROOT produced by `scripts/build-host`, including `src/time/tzdata/zzipdata.go` for `-tags=timetzdata`.

### Reproduce the two clean ARM64 runs

Use the [corrected ARM64 emulator](#arm64-guest) and the same patched host toolchain for both runs. This Bash example gives each poller a new image, guest home, temporary directory and log directory. The host can reuse compiled objects from this patch. The runner uses `-count=1` to disable cached test results. Each invocation selects all of `std`.

```bash
(
  set -eo pipefail
  export GOQNX_ARCH=arm64 GOQNX_VM_MEM_MB=3072 GOQNX_VM_DATA_MB=2048 GOQNX_VM_CPUS=2
  export GOQNX_VM_HTTP_PORT=none GOQNX_SSH_CONNECT_TIMEOUT=60
  export GOMAXPROCS=3 GOQNX_TEST_PARALLEL=1 GOQNX_TEST_TIMEOUT=100m
  unset GOQNX_BUILD_TAGS GOQNX_TEST_TAGS
  runs=$(mktemp -d "$HOME/arm64-std.XXXXXXXX")
  echo "Logs and guest images in $runs"
  for mode in default pulse; do
    export GOQNX_VM_DIR="$runs/$mode-vm" GO_QNX_OUTPUT="$runs/$mode"
    export GOQNX_VM_SSH_PORT=12483
    if [[ $mode == pulse ]]; then
      export GOQNX_TEST_TAGS=qnxpulse GOQNX_VM_SSH_PORT=12484
    fi
    scripts/qnx-vm up
    trap 'scripts/qnx-vm down' EXIT
    scripts/verify-std std
    (cd "$GO_QNX_OUTPUT"/std-* && sha256sum -c SHA256SUMS)
    scripts/qnx-vm down
    trap - EXIT
  done
  cmp "$runs"/default/std-*/packages.tsv "$runs"/pulse/std-*/packages.tsv
)
```

Keep the raw JSON, guest images and SSH keys private. Each public report includes the event stream digest and a compressed ledger of named top-level results. Compare the boot times in `target-memory.txt` and the flags in `options.txt` to distinguish the two runs.

### How the runner works

The runner prepares the guest once and then lets `go test -exec` run each test binary there:

- It copies `GOROOT/src`, `lib` and `test`, so package-relative and GOROOT-relative fixtures exist on the target.
- It links the Go command and compiler for QNX and installs them in the guest's GOROOT, so tests that build or inspect Go programs run rather than skip.
- For the runtime's cgo cases, the host cross-builds the C test helper with the SDK and stages it beside the Go toolchain. The guest can run the helper and build pure-Go programs without a C compiler of its own.
- It gives the guest copy the host's GOROOT path with a process-manager link (`ln -sP`), because test binaries carry the host's source paths.

Options:

- Pass package names, such as `os net net/http`, to run part of the suite.
- `GOQNX_TEST_TAGS=qnxpulse` selects the `ionotify()` poller.
- `GOQNX_CGO_ENABLED=0` tests executables linked by Go, without cgo.
- `GOQNX_TEST_PARALLEL` sets how many packages build or run at once (default 1). A 1.5 GB guest exhausted memory when runtime subprocesses and on-target compiler jobs overlapped.
- `GOQNX_TEST_TIMEOUT` sets the per-package timeout. Defaults are `20m` for x86-64 and `100m` for ARM64. On software-emulated ARM64, source import alone exceeded 30 minutes with concurrent packages. Keep the default single-package setting for the full run.

The report distinguishes native failures (including on-target timeouts), build failures, runner failures (such as a host watchdog or SSH failure), packages where no test passed, packages with no test files, and missing results. It counts top-level tests, examples and fuzz seed drivers; subtests roll up into their parents. A failed or incomplete run returns nonzero. The evidence directory (`out/std-*` by default) holds the manifest, raw JSON, stderr, target, version, patch and runner hashes, flags and exit status; run `sha256sum -c SHA256SUMS` there to check them. The recorded runs are described in [evidence/README.md](../evidence/README.md).

On WSL, keep the Go checkout, VM directory and raw logs on the Linux filesystem. For example, `export GO_QNX_OUTPUT="$HOME/goqnx-out"` keeps the output off the Windows mount even if this repository is under `/mnt/c`. Do not change the GOROOT while a run is in progress.

When comparing different ports of the same upstream release, build and test each patch with its own `GOCACHE`. Release builds of patched tools still report the upstream release version, so a shared cache can reuse an executable linked by an earlier patch.

## Probe QNX behaviour

```sh
scripts/probe-behaviour
```

Builds the C programs in `sdk/probes` and runs them on the guest. Their output is the evidence for [qnx-behaviour.md](qnx-behaviour.md).

## Verify the separately patched NATS build

Fetch [nats-server v2.15.3](https://github.com/nats-io/nats-server/tree/v2.15.3) at commit `2a9066eb57ff4aa50d8e6a979bdfbd6a8b9db251` into a local checkout. With the toolchain built and a guest running:

```sh
bash scripts/verify-nats /path/to/nats-server
```

The verifier archives the pinned commit and applies [the NATS patch](../patches/extra/nats-server-v2.15.3-qnx.patch) to that copy; it does not modify your checkout. The QNX server and the test driver use guest loopback and a temporary JetStream store. The driver uses the upstream NATS Go client v1.55.0, checks the `/varz` RSS and storage values, and checks that the auto-sized JetStream memory limit is 75% of usable guest RAM. The patch uses QNX `statvfs`, `/proc/self/as`, and system-page `sysram` ranges when `_SC_PHYS_PAGES` is unavailable. The [unmodified source fails to build](../evidence/nats-unmodified.txt), so this is downstream compatibility evidence only.

## Continuous integration

The [workflow](../.github/workflows/verify.yml) builds the patched toolchain on a GitHub-hosted runner, links QNX executables for the samples and for the Go toolchain with it, checks their ELF headers, and uploads them as `qnx-amd64-executables` and `qnx-arm64-executables`. It needs no license. It does not run them: a hosted runner has no QNX guest. The optional manual job links the cgo programs on a self-hosted runner that has the SDP; do not expose such a runner to untrusted pull requests.
