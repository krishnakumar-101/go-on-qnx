# Go standard library on QNX 8.0 (`go test -short`)

- Package manifest: **9** selected, **9** with test files.
- Package outcomes: **7 pass**, 2 fail, 0 build failure, 0 with no tests passed, 0 with no test files, 0 without a terminal result, 0 runner failure.
- Top-level test, example and fuzz-seed-driver outcomes: **1583 passed**, 12 failed, 138 skipped (subtests are not counted separately).

| Package | Result | Passed | Failed | Skipped | Failing tests |
| --- | --- | ---: | ---: | ---: | --- |
| `go/types` | fail | 118 | 3 | 0 | TestCheck, TestFixedbugs, TestIssue43124 |
| `runtime` | fail | 486 | 9 | 62 | TestCgoCallbackPprof, TestCgoExecSignalMask, TestEINTR, TestEnsureDropM, TestFakeTime, TestPanicWithDirectlyPrintableCustomTypes … |
| `internal/platform` | pass | 1 | 0 | 0 |  |
| `internal/poll` | pass | 10 | 0 | 0 |  |
| `internal/trace` | pass | 27 | 0 | 3 |  |
| `net` | pass | 251 | 0 | 45 |  |
| `net/http/internal/http2` | pass | 396 | 0 | 5 |  |
| `os` | pass | 249 | 0 | 21 |  |
| `runtime/pprof` | pass | 45 | 0 | 2 |  |
