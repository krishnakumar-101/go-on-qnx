# Record the Go on QNX demo

Keep the final video under three minutes. Record the QEMU guest commands live, with the toolchain and guest already set up. The last command shows the Go metrics exporter serving HTTP from QNX 8.0.

[See the recorded two-guest output](../evidence/final/live-demo.txt) for a rehearsal reference.

## Prepare off camera

For a two-guest recording, start with [the QEMU prerequisites](qemu.md#arm64-guest). Put the corrected ARM64 emulator on PATH and run these commands from the repository root. The first command boots the two default guests and builds the samples. The second shows live output, including both QNX identities, the two ELF machine types, the 10,000-goroutine runs, priority inheritance and HTTP metrics. Run it once before recording.

```sh
scripts/show-demo prepare
scripts/show-demo run
python3 scripts/showcase
```

Open `out/proof/Go-on-QNX.html` alongside the terminal. Show the priority comparison and both captured servo transcripts. Select **ARM64 · Default**, then **ARM64 · Pulses**. Each shows 380 packages, 7,840 passes, zero failures and 340 skips. Choose **List skipped tests** to inspect the names. Filter for `os` and point to its 249 passes. End on live metrics or the saved NATS JetStream result. Identify saved trials as recorded results.

## Individual shots

Run from the repository root on the Linux host or in WSL2. The patched Go toolchain in this example is at `work/go`. Point `GO_QNX_GOROOT` at your checkout if it lives elsewhere.

```sh
export GO_QNX_GOROOT="${GO_QNX_GOROOT:-$PWD/work/go}"
export GOQNX_HOST_GOROOT="$GO_QNX_GOROOT" GOROOT="$GO_QNX_GOROOT"
export GO_QNX_OUTPUT="$PWD/out/qnx-demo"
mkdir -p "$GO_QNX_OUTPUT"
source "${GOQNX_SDP:-$HOME/qnx800}/qnxsdp-env.sh"
export PATH="$PWD/scripts:$PATH"
scripts/qnx-vm up

GOOS=qnx GOARCH=amd64 CGO_ENABLED=0 "$GO_QNX_GOROOT/bin/go" \
    build -o "$GO_QNX_OUTPUT/hello" ./smoke/hello
GOOS=qnx GOARCH=amd64 CGO_ENABLED=1 CC=qnx-cc "$GO_QNX_GOROOT/bin/go" \
    build -o "$GO_QNX_OUTPUT/priority" ./examples/priority
scripts/build-qnx http
```

## Record

| Time | Show | Narration |
| --- | --- | --- |
| 0:00–0:25 | `scripts/qnx-vm ssh uname -a` and `readelf -l "$GO_QNX_OUTPUT/hello" \| grep interpreter` | This is QNX 8.0 on x86-64. Go's linker built this executable without the QNX SDP. |
| 0:25–0:45 | `scripts/qnx-vm run "$GO_QNX_OUTPUT/hello"` | Here is that Go binary running on the guest. |
| 0:45–1:20 | `scripts/qnx-vm run "$GO_QNX_OUTPUT/priority"` | The QNX kernel passes client priority to the Go thread servicing its message. Here the server receives requests from three priority levels. |
| 1:20–2:10 | Open the [servo example](../examples/servo) and the [test reports](../evidence/README.md). | A C controller runs the 1 kHz loop. Go handles HTTP and telemetry and sends commands over native QNX messages. The project also runs the Go compiler, linker, vet and tests on the guest. |
| 2:10–2:45 | `scripts/verify-qnx http`. Leave the terminal on the response and exported metrics. | The health request reports QNX and amd64. The exporter reads the process count from the guest's `/proc`. |

Record the terminal at a size that is readable at 720p. Upload the finished video as public on YouTube, then add its URL to the Devpost submission.

## Optional ARM64 shot

Prepare the [ARM64 guest](qemu.md#arm64-guest) and `out/qnx-arm64/runtime` before recording. To show both architectures, replace the first hello-only segment with these commands. Run them from the repository root with no VM directory override.

```sh
GOQNX_ARCH=arm64 scripts/qnx-vm ssh uname -a
GOQNX_ARCH=arm64 scripts/qnx-vm run out/qnx-arm64/runtime
```

Show `aarch64le` in the QNX identification and `qnx/arm64` in the 10,000-goroutine result. Identify the guest as emulated. The inline environment assignments keep the rest of the recording on x86-64.
