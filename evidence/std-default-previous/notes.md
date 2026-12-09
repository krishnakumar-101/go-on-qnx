# Earlier default `poll()` baseline

This is the complete `std` run on the earlier `f7f063dd…` patch, before the integrated `22739bb2…` compatibility fixes. It used the pre-v2 runner, a disk-backed guest, and logs on the Windows mount in WSL. Staging took 594 seconds and succeeded; `go test` returned 1. [`launcher.sha256`](launcher.sha256) identifies the original report and raw events; the retained [summary](summary.md) reclassifies two runner failures without changing native test counts.

| Observation | Classification |
| --- | --- |
| `crypto/rand` printed native `PASS`, then host output draining expired; `crypto/cipher` hit the host command watchdog | Runner failures. Both passed in a [separate focused rerun](../runner.txt) on the integrated patch with Linux-filesystem logging. The original drain delay was not reproduced independently. |
| `internal/syscall/unix` could not compile its `Fchmodat` test | Build failure. The [integrated-patch native test](../compat-native.txt) passed. |
| `go/internal/srcimporter` and `os` ran into Go's four-minute on-target test timeout | Native timeouts, not SSH setup or staging failures. `os` had also emitted failing tests before timing out. |
| `go/types` failed in `ExampleScope` while importing `fmt` via an on-target `go` invocation | Test-environment limitation: no native Go toolchain. |
| `net` multicast and Unix datagram failures; `os/signal` context failures | These paths passed the [focused checks](../compat-native.txt) on the integrated patch. |
| `runtime/pprof` and `net/http/pprof` panicked in `addMaxRSS` | Library incompatibility, not a transport error. |

Other native failures remain in the package table. Do not combine these totals with any other run.
