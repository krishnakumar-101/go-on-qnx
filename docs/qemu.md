# Run the port in QNX 8.0 under QEMU

Use Linux x86-64 or Ubuntu under WSL2 with your licensed QNX SDP 8.0, QEMU for x86-64, OpenSSH, and Python 3. The host must be able to run `mkqnximage`. An existing QNX 8.0 guest with SSH also works.

## Start a local QEMU guest

```sh
scripts/qnx-vm up
scripts/qnx-vm status
```

The first run builds a QNX disk and boot image with `mkqnximage` and creates a dedicated SSH key. The tool keeps its state in `${XDG_CACHE_HOME:-$HOME/.cache}/go-on-qnx/guest`. It uses KVM when accessible and software emulation otherwise. Host loopback ports 12222 and 18080 forward to guest SSH and port 8080. Set `GOQNX_SDP`, `GOQNX_VM_DIR`, `GOQNX_VM_SSH_PORT`, or `GOQNX_VM_HTTP_PORT` to override the defaults. Use `GOQNX_VM_HTTP_PORT=none` to disable the HTTP forward. Use the same VM directory for subsequent commands.

If the guest's stock OpenSSH configuration fails to start, the tool can use its local serial console to start key-only SSH. Inspect `boot.log` in the VM directory for boot failures. QNX installations with OpenSSH 10.4p1 and an older image generator may require the `sshd-auth` image snippet. [QNX image generator reference](https://qnx.com/developers/docs/8.0/com.qnx.doc.neutrino.utilities/topic/m/mkqnximage.html) · [QNX OpenSSH release notes](https://qnx.com/developers/docs/relnotes8.0/com.qnx.doc.release_notes/topic/8.0.5_prod_release_notes/8.0.5_networking.html)

## Run a QNX binary

```sh
source ~/qnx800/qnxsdp-env.sh
scripts/probe-sdk
scripts/qnx-vm run out/sdk-probe/probe
```

The same command runs a cross-compiled Go program. The runner uploads the binary to a private directory under the guest's `/tmp`, preserves the argument boundaries and exit status, and removes its temporary copy.

Use `scripts/qnx-vm ssh uname -a` to identify the target for a test log. Record the binary's interpreter, architecture, and SHA-256 on the host when capturing evidence. A successful link and the guest's execution status are distinct checks.

For an existing guest, use `GOQNX_SSH=qnx8 scripts/run-guest path/to/binary`. Here `qnx8` is a configured SSH destination with key access. The guest requires `mktemp` and a writable `/tmp`. The runner transfers the executable over the SSH stream.

A test binary that expects local fixtures needs those files deployed separately. Use `scripts/qnx-vm ssh` for interactive debugging and `scripts/qnx-vm down` to stop the virtual machine. The built guest disk persists for the next run.

## Run the standard-library suite

After building the host tooling, start a dedicated test guest with a fresh VM directory and a separate SSH port:

```sh
export GOQNX_VM_DIR="$HOME/.cache/go-on-qnx/std-guest"
export GOQNX_VM_SSH_PORT=12232 GOQNX_VM_HTTP_PORT=none
export GOQNX_VM_DATA_MB=2048 GOQNX_VM_MEM_MB=1536 GOQNX_VM_CPUS=4
scripts/qnx-vm up
GOMAXPROCS=4 GOQNX_TEST_TAGS= GOQNX_TEST_PARALLEL=4 GOQNX_TEST_TIMEOUT=240s bash scripts/verify-std
```

The disk-size options apply when the image is first built. Use a new VM directory if you have an older image with a small `/data` partition; the script does not resize or discard existing guests. Use the complete GOROOT produced by `scripts/build-host`, including `src/time/tzdata/zzipdata.go` for `-tags=timetzdata`. The suite copies `GOROOT/src`, `lib` and `test` so package-relative and GOROOT-relative fixtures are available. This can take several minutes. The guest needs at least 512 MiB free under `/data`. Keep the GOROOT and runner unchanged until the run ends; use another checkout to work on fixes while a test is running.

Pass package names such as `os net net/http` to reproduce failures. `GOQNX_TEST_PARALLEL` sets the number of packages built or run concurrently (default `2`), and `GOQNX_TEST_TIMEOUT` sets the per-package timeout (default `10m`). The same runner reproduces the eight-package pulse check. To run it in parallel with the default suite, use another `GOQNX_VM_DIR` with its own SSH port:

```sh
GOMAXPROCS=3 GOQNX_TEST_TAGS=qnxpulse GOQNX_TEST_PARALLEL=2 GOQNX_TEST_TIMEOUT=240s \
    bash scripts/verify-std os internal/poll os/signal net net/http net/http/httptest net/rpc net/textproto
```

The [recorded default run](../evidence/std-default/notes.md) accounted for all 381 packages: 237 passed, 10 failed, 14 had no tests pass, and 120 had no test files. No build or runner failures were classified and no results were missing; `go test` exited 1. Its top-level totals were 7,452 passed, 110 failed, and 470 skipped. The [eight-package pulse result](../evidence/std-pulse/notes.md) is separate. Both reports were regenerated from verified raw logs from the pre-v2 runner. The current runner has a [separate end-to-end native check](../evidence/runner.txt), not a second full-suite run.

The current runner records fixture staging and SSH setup separately. If either fails, no native tests ran. It starts a detached SSH master for each run and buffers the Go test JSON. The report distinguishes native failures (including on-target timeouts), build failures, classified runner failures (such as a host watchdog or output drain failure), packages where no tests passed, packages with no test files, and missing terminal results. It counts only top-level tests, examples and fuzz seed drivers; subtests roll up into their parents. A failed or incomplete run returns nonzero. Find the manifest, raw JSON, stderr, target, version, patch and runner hashes, flags, exit statuses, and table in the printed evidence directory (`out/std-*` by default). Run `sha256sum -c SHA256SUMS` there to verify the manifest, logs, and table. A `go build` or a no-execution cross-build check is not native test coverage.

On WSL, use Linux filesystem paths for the Go checkout, VM directory and large raw test logs. For example, `export GO_QNX_OUTPUT="$HOME/goqnx-validation"` keeps the output off the Windows mount even if the port repository is under `/mnt/c`.

The [CI workflow](../.github/workflows/verify.yml) can check the host toolchain without a license. The optional manual link job needs a trusted, access-restricted self-hosted runner with the SDP already installed; do not expose that runner to untrusted pull-request workflows. The link job does not replace the QNX guest tests.

The optional [heap-profiling patch](../patches/extra/go-qnx-pprof.patch) is not applied by `build-host` and was not used for the full suite. To reproduce its [targeted check](../evidence/pprof-followup.txt), apply it with `git -C "$GOQNX_HOST_GOROOT" apply "$PWD/patches/extra/go-qnx-pprof.patch"` in a separate Go checkout, then run the `TestMemoryProfiler` case in `runtime/pprof` and `TestHandlers` in `net/http/pprof` natively. The fix omits QNX's unsupported peak-RSS line; it does not substitute current RSS.

## Try the pulse poller and the ecosystem demo

Use a VM started with its HTTP forward enabled for the `hey` check. The tests do not need an external network from the guest.

```sh
source "${GOQNX_SDP:-$HOME/qnx800}/qnxsdp-env.sh"
export GOQNX_BUILD_TAGS=qnxpulse
export GO_QNX_OUTPUT="$PWD/out/pulse"
scripts/build-qnx hello http netpoll
scripts/verify-qnx hello netpoll
bash scripts/verify-ecosystem
```

`verify-ecosystem` downloads and builds the upstream `hey` module, starts the Go HTTP exporter on QNX, and checks for 80 HTTP 200 responses from `hey` running in the same guest. This is a functional check, not a throughput comparison.

## Verify the separately patched NATS build

Fetch [nats-server v2.15.3](https://github.com/nats-io/nats-server/tree/v2.15.3) at commit `2a9066eb57ff4aa50d8e6a979bdfbd6a8b9db251` into a local checkout. With the Go cross-toolchain built and a QNX VM running, run:

```sh
bash scripts/verify-nats /path/to/nats-server
```

The verifier archives the pinned commit and applies [the NATS patch](../patches/extra/nats-server-v2.15.3-qnx.patch) to that copy; it does not modify your NATS checkout. The QNX server and the test driver use guest loopback and a temporary JetStream store. The driver uses the upstream NATS Go client v1.55.0, checks the `/varz` RSS and storage values, and checks that the auto-sized JetStream memory limit is 75% of usable guest RAM. The patch uses QNX `statvfs`, `/proc/self/as`, and system-page `sysram` ranges when `_SC_PHYS_PAGES` is unavailable. The [unmodified source fails to build](../evidence/nats-unmodified.txt), so this is downstream compatibility evidence only.

## Render the demo locally

Install Pillow and FFmpeg (including `libx264`), then run from the repository root:

```sh
python3 scripts/render-demo \
    --default evidence/native-default-current.txt \
    --pulse evidence/native-pulse-current.txt \
    --suite evidence/std-default/summary.md
```

The renderer needs the manifest and run metadata next to the suite report. It rejects an incomplete report, a pulse-only selection, or mismatched Go patch hashes. It produces `go-on-qnx-8.mp4`, `go-on-qnx-8.gif`, and `poster.png` in `out/demo/` by default. The media uses excerpts from the native transcripts, not a live recording. See the [submission drafts](submission.md#video-and-submission-checklist) for the description and review checklist.
