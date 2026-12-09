# Go standard library on QNX 8.0 (`go test -short`)

- Package manifest: **8** selected, **8** with test files.
- Package outcomes: **7 pass**, 1 fail, 0 build failure, 0 with no tests passed, 0 with no test files, 0 without a terminal result, 0 runner failure.
- Top-level test, example and fuzz-seed-driver outcomes: **1127 passed**, 80 failed, 81 skipped (subtests are not counted separately).

| Package | Result | Passed | Failed | Skipped | Failing tests |
| --- | --- | ---: | ---: | ---: | --- |
| `os` | fail | 165 | 80 | 24 | TestAppend, TestAppendDoesntOverwrite, TestExecutable, TestFileRDWRFlags, TestGetwdDeep, TestGetwdDeepWithPWDSet … |
| `internal/poll` | pass | 10 | 0 | 0 |  |
| `net` | pass | 251 | 0 | 45 |  |
| `net/http` | pass | 623 | 0 | 9 |  |
| `net/http/httptest` | pass | 19 | 0 | 0 |  |
| `net/rpc` | pass | 13 | 0 | 2 |  |
| `net/textproto` | pass | 27 | 0 | 0 |  |
| `os/signal` | pass | 19 | 0 | 1 |  |
