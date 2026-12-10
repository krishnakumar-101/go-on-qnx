# Validation evidence

The [Go source pin](../upstream.env) and the SHA-256 of `patches/0001-qnx-amd64.patch` identify the code in each run. Results from different Go patches or pollers are independent. Only guest execution counts as native coverage; host bootstrap, cross-link checks and staged fixtures are prerequisites, not test results.

- [Focused native compatibility checks](compat-native.txt) cover the directory descriptor and rewind fixes, terminal process groups, `fchmodat`, signal handling, multicast membership, and Unix datagrams. Foreground process-group tests skipped because the runner has no controlling TTY.
- [Runner validation](runner.txt) measures the Windows-mount logging overhead and verifies that an intentionally missing guest fixture is classified as a runner failure. The promoted v2 scripts also passed a separate end-to-end check with four native packages, full staging, a detached SSH master, and buffered output verified by checksum.
- Native [`poll()`](native-default-current.txt) and [`qnxpulse`](native-pulse-current.txt) smoke tests on the integrated patch passed, with unmodified `hey` returning 80 HTTP 200 responses in each mode. An earlier attempt on a different guest did not finish; that guest became unresponsive on SSH and serial, and the cause was not established. The retained checks ran on a responsive QNX guest.
- [Integrated default `poll()` baseline](std-default/notes.md): the [full short-mode report](std-default/summary.md) accounts for 381 selected packages: 244 pass, 3 fail, 14 with no tests passed, 120 with no test files, and zero build failures, classified runner failures, or missing results. The top-level totals are 7,555 pass, 79 fail, 478 skip. Go exited 1.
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
