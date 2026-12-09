# Go standard library on QNX 8.0 (`go test -short`)

- Package manifest: **8** selected, **8** with test files.
- Package outcomes: **5 pass**, 3 fail, 0 build failure, 0 with no tests passed, 0 with no test files, 0 without a terminal result.
- Top-level test, example and fuzz-seed-driver outcomes: **1116 passed**, 91 failed, 81 skipped (subtests are not counted separately).

| Package | Result | Passed | Failed | Skipped | Failing tests |
| --- | --- | ---: | ---: | ---: | --- |
| `net` | fail | 249 | 2 | 45 | TestInterfaceMulticastAddrs, TestUnixConnSpecificMethods |
| `os` | fail | 162 | 83 | 24 | TestAppend, TestAppendDoesntOverwrite, TestDirSeek, TestExecutable, TestFileRDWRFlags, TestGetwdDeep … |
| `os/signal` | fail | 13 | 6 | 1 | TestNotifyContextCancelParent, TestNotifyContextNotifications, TestNotifyContextPrematureCancelParent, TestNotifyContextSimultaneousStop, TestNotifyContextStop, TestNotifyContextStringer |
| `internal/poll` | pass | 10 | 0 | 0 |  |
| `net/http` | pass | 623 | 0 | 9 |  |
| `net/http/httptest` | pass | 19 | 0 | 0 |  |
| `net/rpc` | pass | 13 | 0 | 2 |  |
| `net/textproto` | pass | 27 | 0 | 0 |  |
