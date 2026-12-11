# Use Go on QNX 8.0

Use Linux x86-64 or Ubuntu under WSL2 as the build host. A Linux x86-64 computer can build both targets. A GPU and an ARM laptop are unnecessary. You need a QNX system to execute the resulting programs.

| Goal | Requirements |
| --- | --- |
| Cross-compile pure Go | The Linux compiler archive from a successful main build, or a source build |
| Build the compiler | Bash, a bootstrap Go installation (1.24.6 or later), Git, Python 3, binutils, coreutils and util-linux |
| Call C or import this repository’s `qnx` package | Licensed QNX SDP 8.0 with the compiler and target libraries for the selected architecture |
| Run the demo locally | SDP image tools, matching QEMU system emulator, SSH, curl and [the guest drivers](qemu.md) |

## Use the wrapper in another project

From the port checkout, run the commands below. Keep the wrapper in its checkout. It finds the patch and helper scripts relative to its own location. It makes no edits to your shell profile.

```bash
export GOQNX="$PWD/scripts/goqnx"
"$GOQNX" doctor
"$GOQNX" setup
"$GOQNX" --arch arm64 env GOOS GOARCH GOROOT CGO_ENABLED
```

In your application’s module directory, run

```bash
"$GOQNX" --arch arm64 build -trimpath -o app .
"$GOQNX" --arch arm64 test -o app.test .
readelf -hl app | grep -E 'Machine:|interpreter'
```

Expect `AArch64` and `/usr/lib/ldqnx-64.so.2`. Copy the executable to an ARM64 QNX 8.0 system. Run the tests there with `./app.test -test.v`. Use `--arch amd64` to build for x86-64. An ordinary Linux shell cannot execute either QNX binary.

For cgo, set `GOQNX_SDP` to your SDK directory if it differs from `$HOME/qnx800`. Run `"$GOQNX" --arch arm64 --cgo doctor`, then `"$GOQNX" --arch arm64 --cgo build -trimpath -o app .`. The wrapper selects the QNX C compiler inside the build process. Go's `-trimpath` flag also works when the module directory contains spaces.

## Verify an installation

From the checkout, `scripts/goqnx --arch arm64 demo` starts an emulated target and runs the [guest checks](qemu.md#arm64-guest). The demo keeps the guest running so you can use it again. Set `GOQNX_ARCH=arm64` on each subsequent VM command.

```bash
GOQNX_ARCH=arm64 scripts/qnx-vm status
GOQNX_ARCH=arm64 scripts/qnx-vm run /path/to/app.test -test.v
GOQNX_ARCH=arm64 scripts/qnx-vm down
```

For x86-64, use `scripts/goqnx demo` and omit the architecture override. Keep the default SSH and HTTP forwards on loopback. VM disks, SSH keys, QNX binaries and SDK credentials stay local.

## Upgrade or recover

- After pulling a new patch, run `scripts/goqnx setup` again. The default cache separates versions by Go tag and patch digest. To roll back, return to the earlier repository revision and use its wrapper.
- A custom `GO_QNX_GOROOT` must point to a patched Git checkout at the pinned Go revision. Unset it to return to the managed cache. The portable archive runs directly through its own `go/bin/go` as described in the [README](../README.md#start-with-the-linux-toolchain).
- If the bootstrap is too old, set `GOROOT_BOOTSTRAP` to a newer Go installation, then run `doctor` again. The wrapper sets `GOTOOLCHAIN=local` to prevent a module directive from switching to an unpatched compiler.
- If the ARM64 ordering checks fail, verify the [QEMU ordering fix](qemu.md#arm64-guest) and confirm that the guest has at least two CPUs. Run `scripts/verify-arm64` with the patched checkout selected.

## Deployment checks

The [results](../evidence/README.md) describe QNX 8.0 virtual machines. Before deployment, run your module tests on the intended board and OS image, verify its runtime libraries and measure peak memory, restart behavior, network recovery and deadline misses under representative load. A guest timing measurement cannot establish a board’s worst-case latency. This downstream port has no safety certification or upstream Go support commitment.
