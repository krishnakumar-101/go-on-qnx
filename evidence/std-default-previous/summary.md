# Go standard library on QNX 8.0 (`go test -short`)

- Package manifest: **381** selected, **261** with test files.
- Package outcomes: **232 pass**, 12 fail, 1 build failure, 14 with no tests passed, 120 with no test files, 0 without a terminal result, 2 runner failure.
- Top-level test, example and fuzz-seed-driver outcomes: **7342 passed**, 48 failed, 503 skipped (subtests are not counted separately).

| Package | Result | Passed | Failed | Skipped | Failing tests |
| --- | --- | ---: | ---: | ---: | --- |
| `go/internal/srcimporter` | fail | 0 | 0 | 1 |  |
| `go/types` | fail | 135 | 0 | 25 |  |
| `net` | fail | 249 | 2 | 45 | TestInterfaceMulticastAddrs, TestUnixConnSpecificMethods |
| `net/http/cgi` | fail | 12 | 20 | 0 | TestCGIBasicGet, TestCGIBasicGetAbsPath, TestCGIBasicPost, TestCGIEnvIPv6, TestChildContentType, TestChildOnlyHeaders … |
| `net/http/pprof` | fail | 1 | 1 | 0 | TestHandlers |
| `os` | fail | 42 | 7 | 7 | TestAppend, TestFileRDWRFlags, TestGetwdDeep, TestGetwdDeepWithPWDSet, TestHardLink, TestOpenFileCreateExclDanglingSymlink … |
| `os/exec` | fail | 36 | 3 | 3 | TestCredentialNoSetGroups, TestExplicitPWD, TestImplicitPWD |
| `os/signal` | fail | 13 | 6 | 1 | TestNotifyContextCancelParent, TestNotifyContextNotifications, TestNotifyContextPrematureCancelParent, TestNotifyContextSimultaneousStop, TestNotifyContextStop, TestNotifyContextStringer |
| `runtime` | fail | 384 | 2 | 171 | TestPhysPageSize, TestTracebackSystem |
| `runtime/pprof` | fail | 2 | 1 | 0 | TestMemoryProfiler |
| `syscall` | fail | 18 | 4 | 3 | TestDirent, TestDirentRepeat, TestFcntlFlock, TestOpenFileLimit |
| `testing` | fail | 89 | 2 | 5 | TestFlag, TestMorePanic |
| `internal/syscall/unix` | build failure | 0 | 0 | 0 |  |
| `crypto/cipher` | runner failure | 10 | 0 | 0 |  |
| `crypto/rand` | runner failure | 18 | 0 | 1 |  |
| `crypto/internal/cryptotest` | no tests passed | 0 | 0 | 1 |  |
| `crypto/internal/fips140/aes/gcm` | no tests passed | 0 | 0 | 0 |  |
| `crypto/internal/fips140/drbg` | no tests passed | 0 | 0 | 0 |  |
| `crypto/internal/fips140/nistec` | no tests passed | 0 | 0 | 0 |  |
| `crypto/internal/fips140/nistec/fiat` | no tests passed | 0 | 0 | 0 |  |
| `crypto/internal/fips140deps` | no tests passed | 0 | 0 | 1 |  |
| `crypto/internal/fips140only` | no tests passed | 0 | 0 | 1 |  |
| `embed` | no tests passed | 0 | 0 | 0 |  |
| `go/importer` | no tests passed | 0 | 0 | 1 |  |
| `go/internal/gcimporter` | no tests passed | 0 | 0 | 18 |  |
| `internal/platform` | no tests passed | 0 | 0 | 1 |  |
| `internal/runtime/cgobench` | no tests passed | 0 | 0 | 0 |  |
| `internal/runtime/wasitest` | no tests passed | 0 | 0 | 2 |  |
| `internal/trace/testtrace` | no tests passed | 0 | 0 | 1 |  |
| `archive/tar` | pass | 45 | 0 | 0 |  |
| `archive/zip` | pass | 49 | 0 | 7 |  |
| `bufio` | pass | 88 | 0 | 0 |  |
| `bytes` | pass | 159 | 0 | 0 |  |
| `cmp` | pass | 8 | 0 | 0 |  |
| `compress/bzip2` | pass | 4 | 0 | 0 |  |
| `compress/flate` | pass | 44 | 0 | 2 |  |
| `compress/gzip` | pass | 18 | 0 | 1 |  |
| `compress/lzw` | pass | 9 | 0 | 0 |  |
| `compress/zlib` | pass | 8 | 0 | 0 |  |
| `container/heap` | pass | 9 | 0 | 0 |  |
| `container/list` | pass | 11 | 0 | 0 |  |
| `container/ring` | pass | 15 | 0 | 0 |  |
| `context` | pass | 46 | 0 | 0 |  |
| `crypto` | pass | 9 | 0 | 1 |  |
| `crypto/aes` | pass | 4 | 0 | 0 |  |
| `crypto/des` | pass | 19 | 0 | 0 |  |
| `crypto/dsa` | pass | 3 | 0 | 2 |  |
| `crypto/ecdh` | pass | 8 | 0 | 4 |  |
| `crypto/ecdsa` | pass | 20 | 0 | 1 |  |
| `crypto/ed25519` | pass | 9 | 0 | 2 |  |
| `crypto/elliptic` | pass | 13 | 0 | 1 |  |
| `crypto/fips140` | pass | 1 | 0 | 1 |  |
| `crypto/hkdf` | pass | 4 | 0 | 1 |  |
| `crypto/hmac` | pass | 7 | 0 | 1 |  |
| `crypto/hpke` | pass | 4 | 0 | 0 |  |
| `crypto/internal/boring` | pass | 3 | 0 | 0 |  |
| `crypto/internal/boring/bcache` | pass | 1 | 0 | 0 |  |
| `crypto/internal/fips140` | pass | 1 | 0 | 0 |  |
| `crypto/internal/fips140/aes` | pass | 5 | 0 | 0 |  |
| `crypto/internal/fips140/bigmod` | pass | 20 | 0 | 0 |  |
| `crypto/internal/fips140/ecdh` | pass | 1 | 0 | 0 |  |
| `crypto/internal/fips140/ecdsa` | pass | 2 | 0 | 0 |  |
| `crypto/internal/fips140/edwards25519` | pass | 28 | 0 | 0 |  |
| `crypto/internal/fips140/edwards25519/field` | pass | 15 | 0 | 0 |  |
| `crypto/internal/fips140/mldsa` | pass | 17 | 0 | 1 |  |
| `crypto/internal/fips140/mlkem` | pass | 11 | 0 | 0 |  |
| `crypto/internal/fips140/rsa` | pass | 4 | 0 | 0 |  |
| `crypto/internal/fips140/subtle` | pass | 1 | 0 | 0 |  |
| `crypto/internal/fips140cache` | pass | 1 | 0 | 0 |  |
| `crypto/internal/fips140test` | pass | 26 | 0 | 9 |  |
| `crypto/internal/sysrand` | pass | 4 | 0 | 2 |  |
| `crypto/md5` | pass | 11 | 0 | 0 |  |
| `crypto/mldsa` | pass | 12 | 0 | 4 |  |
| `crypto/mlkem` | pass | 4 | 0 | 4 |  |
| `crypto/pbkdf2` | pass | 5 | 0 | 1 |  |
| `crypto/rc4` | pass | 3 | 0 | 0 |  |
| `crypto/rsa` | pass | 37 | 0 | 5 |  |
| `crypto/sha1` | pass | 11 | 0 | 0 |  |
| `crypto/sha256` | pass | 15 | 0 | 0 |  |
| `crypto/sha3` | pass | 9 | 0 | 1 |  |
| `crypto/sha512` | pass | 9 | 0 | 0 |  |
| `crypto/subtle` | pass | 8 | 0 | 3 |  |
| `crypto/tls` | pass | 215 | 0 | 14 |  |
| `crypto/x509` | pass | 136 | 0 | 7 |  |
| `database/sql` | pass | 125 | 0 | 0 |  |
| `database/sql/driver` | pass | 1 | 0 | 0 |  |
| `debug/buildinfo` | pass | 6 | 0 | 1 |  |
| `debug/dwarf` | pass | 29 | 0 | 0 |  |
| `debug/elf` | pass | 14 | 0 | 2 |  |
| `debug/gosym` | pass | 7 | 0 | 4 |  |
| `debug/macho` | pass | 7 | 0 | 0 |  |
| `debug/pe` | pass | 6 | 0 | 8 |  |
| `debug/plan9obj` | pass | 2 | 0 | 0 |  |
| `embed/internal/embedtest` | pass | 7 | 0 | 0 |  |
| `encoding/ascii85` | pass | 9 | 0 | 0 |  |
| `encoding/asn1` | pass | 43 | 0 | 0 |  |
| `encoding/base32` | pass | 31 | 0 | 0 |  |
| `encoding/base64` | pass | 23 | 0 | 0 |  |
| `encoding/binary` | pass | 42 | 0 | 0 |  |
| `encoding/csv` | pass | 9 | 0 | 0 |  |
| `encoding/gob` | pass | 97 | 0 | 5 |  |
| `encoding/hex` | pass | 18 | 0 | 0 |  |
| `encoding/json` | pass | 122 | 0 | 1 |  |
| `encoding/json/internal/jsonflags` | pass | 1 | 0 | 0 |  |
| `encoding/json/internal/jsonopts` | pass | 2 | 0 | 0 |  |
| `encoding/json/internal/jsonwire` | pass | 13 | 0 | 0 |  |
| `encoding/json/jsontext` | pass | 28 | 0 | 0 |  |
| `encoding/json/v2` | pass | 44 | 0 | 3 |  |
| `encoding/pem` | pass | 14 | 0 | 0 |  |
| `encoding/xml` | pass | 86 | 0 | 2 |  |
| `errors` | pass | 22 | 0 | 0 |  |
| `expvar` | pass | 11 | 0 | 0 |  |
| `flag` | pass | 29 | 0 | 0 |  |
| `fmt` | pass | 67 | 0 | 1 |  |
| `go/ast` | pass | 20 | 0 | 0 |  |
| `go/build` | pass | 30 | 0 | 5 |  |
| `go/build/constraint` | pass | 11 | 0 | 0 |  |
| `go/constant` | pass | 16 | 0 | 0 |  |
| `go/doc` | pass | 8 | 0 | 0 |  |
| `go/doc/comment` | pass | 5 | 0 | 1 |  |
| `go/format` | pass | 5 | 0 | 0 |  |
| `go/internal/gccgoimporter` | pass | 2 | 0 | 2 |  |
| `go/parser` | pass | 32 | 0 | 1 |  |
| `go/printer` | pass | 22 | 0 | 0 |  |
| `go/scanner` | pass | 16 | 0 | 0 |  |
| `go/token` | pass | 22 | 0 | 0 |  |
| `go/version` | pass | 3 | 0 | 0 |  |
| `hash` | pass | 2 | 0 | 0 |  |
| `hash/adler32` | pass | 3 | 0 | 0 |  |
| `hash/crc32` | pass | 10 | 0 | 0 |  |
| `hash/crc64` | pass | 4 | 0 | 0 |  |
| `hash/fnv` | pass | 14 | 0 | 0 |  |
| `hash/maphash` | pass | 22 | 0 | 7 |  |
| `html` | pass | 6 | 0 | 0 |  |
| `html/template` | pass | 113 | 0 | 3 |  |
| `image` | pass | 10 | 0 | 0 |  |
| `image/color` | pass | 10 | 0 | 0 |  |
| `image/draw` | pass | 9 | 0 | 0 |  |
| `image/gif` | pass | 25 | 0 | 1 |  |
| `image/jpeg` | pass | 16 | 0 | 1 |  |
| `image/png` | pass | 18 | 0 | 2 |  |
| `index/suffixarray` | pass | 7 | 0 | 0 |  |
| `internal/abi` | pass | 1 | 0 | 1 |  |
| `internal/buildcfg` | pass | 4 | 0 | 0 |  |
| `internal/chacha8rand` | pass | 4 | 0 | 0 |  |
| `internal/copyright` | pass | 1 | 0 | 0 |  |
| `internal/coverage/cfile` | pass | 2 | 0 | 5 |  |
| `internal/coverage/cformat` | pass | 2 | 0 | 0 |  |
| `internal/coverage/cmerge` | pass | 2 | 0 | 0 |  |
| `internal/coverage/pods` | pass | 1 | 0 | 0 |  |
| `internal/coverage/slicereader` | pass | 1 | 0 | 0 |  |
| `internal/coverage/slicewriter` | pass | 1 | 0 | 0 |  |
| `internal/coverage/test` | pass | 6 | 0 | 0 |  |
| `internal/cpu` | pass | 5 | 0 | 4 |  |
| `internal/dag` | pass | 4 | 0 | 0 |  |
| `internal/diff` | pass | 1 | 0 | 0 |  |
| `internal/fmtsort` | pass | 3 | 0 | 0 |  |
| `internal/fuzz` | pass | 9 | 0 | 0 |  |
| `internal/gate` | pass | 3 | 0 | 0 |  |
| `internal/godebug` | pass | 4 | 0 | 2 |  |
| `internal/godebugs` | pass | 1 | 0 | 1 |  |
| `internal/gover` | pass | 5 | 0 | 0 |  |
| `internal/mediatype` | pass | 7 | 0 | 0 |  |
| `internal/nettest` | pass | 26 | 0 | 1 |  |
| `internal/pkgbits` | pass | 2 | 0 | 0 |  |
| `internal/poll` | pass | 10 | 0 | 0 |  |
| `internal/profile` | pass | 1 | 0 | 0 |  |
| `internal/reflectlite` | pass | 24 | 0 | 2 |  |
| `internal/runtime/atomic` | pass | 15 | 0 | 1 |  |
| `internal/runtime/cgroup` | pass | 11 | 0 | 0 |  |
| `internal/runtime/gc/scan` | pass | 2 | 0 | 3 |  |
| `internal/runtime/maps` | pass | 20 | 0 | 0 |  |
| `internal/runtime/math` | pass | 1 | 0 | 0 |  |
| `internal/runtime/sys` | pass | 4 | 0 | 0 |  |
| `internal/saferio` | pass | 3 | 0 | 0 |  |
| `internal/singleflight` | pass | 5 | 0 | 0 |  |
| `internal/strconv` | pass | 42 | 0 | 0 |  |
| `internal/sync` | pass | 4 | 0 | 0 |  |
| `internal/synctest` | pass | 42 | 0 | 0 |  |
| `internal/sysinfo` | pass | 1 | 0 | 0 |  |
| `internal/testenv` | pass | 1 | 0 | 3 |  |
| `internal/trace` | pass | 16 | 0 | 14 |  |
| `internal/trace/internal/tracev1` | pass | 3 | 0 | 0 |  |
| `internal/trace/tracev2` | pass | 1 | 0 | 0 |  |
| `internal/types/errors` | pass | 1 | 0 | 1 |  |
| `internal/unsafeheader` | pass | 2 | 0 | 0 |  |
| `internal/xcoff` | pass | 3 | 0 | 0 |  |
| `internal/zstd` | pass | 8 | 0 | 6 |  |
| `io` | pass | 72 | 0 | 0 |  |
| `io/fs` | pass | 22 | 0 | 0 |  |
| `io/ioutil` | pass | 11 | 0 | 1 |  |
| `iter` | pass | 12 | 0 | 0 |  |
| `log` | pass | 11 | 0 | 1 |  |
| `log/slog` | pass | 71 | 0 | 1 |  |
| `log/slog/internal/benchmarks` | pass | 1 | 0 | 0 |  |
| `log/slog/internal/buffer` | pass | 2 | 0 | 0 |  |
| `log/syslog` | pass | 5 | 0 | 3 |  |
| `maps` | pass | 24 | 0 | 0 |  |
| `math` | pass | 111 | 0 | 0 |  |
| `math/big` | pass | 219 | 0 | 2 |  |
| `math/big/internal/asmgen` | pass | 1 | 0 | 0 |  |
| `math/bits` | pass | 62 | 0 | 0 |  |
| `math/cmplx` | pass | 27 | 0 | 0 |  |
| `math/rand` | pass | 19 | 0 | 1 |  |
| `math/rand/v2` | pass | 21 | 0 | 1 |  |
| `mime` | pass | 22 | 0 | 0 |  |
| `mime/multipart` | pass | 33 | 0 | 1 |  |
| `mime/quotedprintable` | pass | 7 | 0 | 0 |  |
| `net/http` | pass | 623 | 0 | 9 |  |
| `net/http/cookiejar` | pass | 18 | 0 | 0 |  |
| `net/http/fcgi` | pass | 8 | 0 | 0 |  |
| `net/http/httptest` | pass | 19 | 0 | 0 |  |
| `net/http/httptrace` | pass | 2 | 0 | 0 |  |
| `net/http/httputil` | pass | 50 | 0 | 0 |  |
| `net/http/internal` | pass | 10 | 0 | 1 |  |
| `net/http/internal/ascii` | pass | 2 | 0 | 0 |  |
| `net/http/internal/http2` | pass | 396 | 0 | 5 |  |
| `net/internal/cgotest` | pass | 1 | 0 | 0 |  |
| `net/internal/socktest` | pass | 2 | 0 | 0 |  |
| `net/mail` | pass | 14 | 0 | 0 |  |
| `net/netip` | pass | 47 | 0 | 1 |  |
| `net/rpc` | pass | 13 | 0 | 2 |  |
| `net/rpc/jsonrpc` | pass | 9 | 0 | 0 |  |
| `net/smtp` | pass | 15 | 0 | 0 |  |
| `net/textproto` | pass | 27 | 0 | 0 |  |
| `net/url` | pass | 57 | 0 | 0 |  |
| `os/exec/internal/fdtest` | pass | 1 | 0 | 0 |  |
| `os/user` | pass | 6 | 0 | 0 |  |
| `path` | pass | 16 | 0 | 1 |  |
| `path/filepath` | pass | 50 | 0 | 2 |  |
| `plugin` | pass | 1 | 0 | 0 |  |
| `reflect` | pass | 221 | 0 | 3 |  |
| `regexp` | pass | 74 | 0 | 1 |  |
| `regexp/syntax` | pass | 12 | 0 | 0 |  |
| `runtime/cgo` | pass | 2 | 0 | 0 |  |
| `runtime/debug` | pass | 9 | 0 | 1 |  |
| `runtime/metrics` | pass | 3 | 0 | 0 |  |
| `runtime/trace` | pass | 13 | 0 | 0 |  |
| `slices` | pass | 106 | 0 | 0 |  |
| `sort` | pass | 47 | 0 | 1 |  |
| `strconv` | pass | 70 | 0 | 1 |  |
| `strings` | pass | 128 | 0 | 0 |  |
| `sync` | pass | 53 | 0 | 0 |  |
| `sync/atomic` | pass | 95 | 0 | 1 |  |
| `testing/cryptotest` | pass | 1 | 0 | 0 |  |
| `testing/fstest` | pass | 8 | 0 | 0 |  |
| `testing/iotest` | pass | 16 | 0 | 0 |  |
| `testing/quick` | pass | 8 | 0 | 0 |  |
| `testing/slogtest` | pass | 2 | 0 | 0 |  |
| `testing/synctest` | pass | 19 | 0 | 0 |  |
| `text/scanner` | pass | 22 | 0 | 0 |  |
| `text/tabwriter` | pass | 6 | 0 | 0 |  |
| `text/template` | pass | 53 | 0 | 2 |  |
| `text/template/parse` | pass | 17 | 0 | 0 |  |
| `time` | pass | 181 | 0 | 3 |  |
| `unicode` | pass | 42 | 0 | 0 |  |
| `unicode/utf16` | pass | 9 | 0 | 0 |  |
| `unicode/utf8` | pass | 31 | 0 | 0 |  |
| `unique` | pass | 9 | 0 | 0 |  |
| `uuid` | pass | 8 | 0 | 0 |  |
| `weak` | pass | 8 | 0 | 1 |  |
| `crypto/internal/boring/bbig` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/boring/sig` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/constanttime` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/cryptotest/wycheproof` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/cryptotest/x509limbo` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/entropy` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/entropy/v1.0.0` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/alias` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/check` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/check/checktest` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/ed25519` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/hkdf` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/hmac` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/pbkdf2` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/sha256` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/sha3` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/sha512` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/ssh` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/tls12` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140/tls13` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140deps/byteorder` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140deps/cpu` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140deps/godebug` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140deps/time` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/fips140hash` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/impl` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/rand` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/randutil` | no test files | 0 | 0 | 0 |  |
| `crypto/internal/sysrand/internal/seccomp` | no test files | 0 | 0 | 0 |  |
| `crypto/mlkem/mlkemtest` | no test files | 0 | 0 | 0 |  |
| `crypto/tls/internal/fips140tls` | no test files | 0 | 0 | 0 |  |
| `crypto/x509/pkix` | no test files | 0 | 0 | 0 |  |
| `database/sql/internal` | no test files | 0 | 0 | 0 |  |
| `encoding` | no test files | 0 | 0 | 0 |  |
| `encoding/json/internal` | no test files | 0 | 0 | 0 |  |
| `encoding/json/internal/jsontest` | no test files | 0 | 0 | 0 |  |
| `image/color/palette` | no test files | 0 | 0 | 0 |  |
| `image/internal/imageutil` | no test files | 0 | 0 | 0 |  |
| `internal/asan` | no test files | 0 | 0 | 0 |  |
| `internal/bisect` | no test files | 0 | 0 | 0 |  |
| `internal/bytealg` | no test files | 0 | 0 | 0 |  |
| `internal/byteorder` | no test files | 0 | 0 | 0 |  |
| `internal/cfg` | no test files | 0 | 0 | 0 |  |
| `internal/coverage` | no test files | 0 | 0 | 0 |  |
| `internal/coverage/calloc` | no test files | 0 | 0 | 0 |  |
| `internal/coverage/decodecounter` | no test files | 0 | 0 | 0 |  |
| `internal/coverage/decodemeta` | no test files | 0 | 0 | 0 |  |
| `internal/coverage/encodecounter` | no test files | 0 | 0 | 0 |  |
| `internal/coverage/encodemeta` | no test files | 0 | 0 | 0 |  |
| `internal/coverage/rtcov` | no test files | 0 | 0 | 0 |  |
| `internal/coverage/stringtab` | no test files | 0 | 0 | 0 |  |
| `internal/coverage/uleb128` | no test files | 0 | 0 | 0 |  |
| `internal/exportdata` | no test files | 0 | 0 | 0 |  |
| `internal/filepathlite` | no test files | 0 | 0 | 0 |  |
| `internal/goarch` | no test files | 0 | 0 | 0 |  |
| `internal/goexperiment` | no test files | 0 | 0 | 0 |  |
| `internal/goos` | no test files | 0 | 0 | 0 |  |
| `internal/goroot` | no test files | 0 | 0 | 0 |  |
| `internal/goversion` | no test files | 0 | 0 | 0 |  |
| `internal/lazyregexp` | no test files | 0 | 0 | 0 |  |
| `internal/lazytemplate` | no test files | 0 | 0 | 0 |  |
| `internal/msan` | no test files | 0 | 0 | 0 |  |
| `internal/nettrace` | no test files | 0 | 0 | 0 |  |
| `internal/obscuretestdata` | no test files | 0 | 0 | 0 |  |
| `internal/oserror` | no test files | 0 | 0 | 0 |  |
| `internal/profilerecord` | no test files | 0 | 0 | 0 |  |
| `internal/race` | no test files | 0 | 0 | 0 |  |
| `internal/runtime/exithook` | no test files | 0 | 0 | 0 |  |
| `internal/runtime/gc` | no test files | 0 | 0 | 0 |  |
| `internal/runtime/gc/internal/gen` | no test files | 0 | 0 | 0 |  |
| `internal/runtime/pprof/label` | no test files | 0 | 0 | 0 |  |
| `internal/runtime/startlinetest` | no test files | 0 | 0 | 0 |  |
| `internal/stringslite` | no test files | 0 | 0 | 0 |  |
| `internal/syscall/execenv` | no test files | 0 | 0 | 0 |  |
| `internal/syslist` | no test files | 0 | 0 | 0 |  |
| `internal/testhash` | no test files | 0 | 0 | 0 |  |
| `internal/testlog` | no test files | 0 | 0 | 0 |  |
| `internal/testpty` | no test files | 0 | 0 | 0 |  |
| `internal/trace/internal/testgen` | no test files | 0 | 0 | 0 |  |
| `internal/trace/raw` | no test files | 0 | 0 | 0 |  |
| `internal/trace/traceviewer` | no test files | 0 | 0 | 0 |  |
| `internal/trace/traceviewer/format` | no test files | 0 | 0 | 0 |  |
| `internal/trace/version` | no test files | 0 | 0 | 0 |  |
| `internal/txtar` | no test files | 0 | 0 | 0 |  |
| `log/internal` | no test files | 0 | 0 | 0 |  |
| `log/slog/internal` | no test files | 0 | 0 | 0 |  |
| `net/http/internal/httpcommon` | no test files | 0 | 0 | 0 |  |
| `net/http/internal/httpsfv` | no test files | 0 | 0 | 0 |  |
| `net/http/internal/testcert` | no test files | 0 | 0 | 0 |  |
| `reflect/internal/example1` | no test files | 0 | 0 | 0 |  |
| `reflect/internal/example2` | no test files | 0 | 0 | 0 |  |
| `runtime/coverage` | no test files | 0 | 0 | 0 |  |
| `runtime/race` | no test files | 0 | 0 | 0 |  |
| `structs` | no test files | 0 | 0 | 0 |  |
| `testing/internal/testdeps` | no test files | 0 | 0 | 0 |  |
| `time/tzdata` | no test files | 0 | 0 | 0 |  |
| `unsafe` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/crypto/chacha20` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/crypto/chacha20poly1305` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/crypto/cryptobyte` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/crypto/cryptobyte/asn1` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/crypto/hkdf` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/crypto/internal/alias` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/crypto/internal/poly1305` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/net/dns/dnsmessage` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/net/http/httpguts` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/net/http/httpproxy` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/net/http2/hpack` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/net/http3` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/net/idna` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/net/internal/http3` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/net/internal/httpcommon` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/net/internal/quic/quicwire` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/net/nettest` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/net/quic` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/sys/cpu` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/text/secure/bidirule` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/text/transform` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/text/unicode/bidi` | no test files | 0 | 0 | 0 |  |
| `vendor/golang.org/x/text/unicode/norm` | no test files | 0 | 0 | 0 |  |
