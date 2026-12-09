import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


SCRIPT = Path(__file__).resolve().parents[1] / "scripts" / "summarize-std"


class SummarizeStdTest(unittest.TestCase):
    def run_summary(self, packages, events):
        with tempfile.TemporaryDirectory() as work:
            manifest = Path(work) / "packages.tsv"
            log = Path(work) / "results.jsonl"
            manifest.write_text("".join(f"{p}\t{k}\n" for p, k in packages), encoding="utf-8")
            log.write_text("".join(f"{json.dumps(e) if isinstance(e, dict) else e}\n" for e in events), encoding="utf-8")
            return subprocess.run(
                [sys.executable, str(SCRIPT), str(log), "--packages", str(manifest)],
                text=True, capture_output=True, check=False,
            )

    def test_manifest_accounting(self):
        packages = [(p, "test") for p in ("passed", "failed", "skipped", "missing", "testbuild")]
        packages += [("notest", "no-test"), ("broken", "no-test")]
        result = self.run_summary(packages, [
            {"Package": "passed", "Action": "pass", "Test": "TestReady/child"},
            {"Package": "passed", "Action": "pass", "Test": "TestReady"},
            {"Package": "passed", "Action": "pass"},
            {"Package": "failed", "Action": "fail", "Test": "TestError"},
            {"Package": "failed", "Action": "fail"},
            {"Package": "skipped", "Action": "skip", "Test": "TestNeedCompiler"},
            {"Package": "skipped", "Action": "pass"},
            {"Package": "missing", "Action": "start"},
            {"Package": "notest", "Action": "skip"},
            {"ImportPath": "broken", "Action": "build-fail"},
            {"Package": "testbuild", "Action": "fail", "FailedBuild": "internal/broken"},
            {"ImportPath": "internal/broken", "Action": "build-fail"},
        ])
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertIn("**7** selected, **5** with test files", result.stdout)
        self.assertIn(
            "**1 pass**, 1 fail, 2 build failure, 1 with no tests passed, 1 with no test files, 1 without a terminal result",
            result.stdout,
        )
        self.assertIn("**1 passed**, 1 failed, 1 skipped", result.stdout)
        self.assertIn("`failed` | fail | 0 | 1 | 0 | TestError", result.stdout)
        self.assertNotIn("`internal/broken`", result.stdout)

    def test_invalid_json_does_not_hide_counts(self):
        result = self.run_summary([("notest", "no-test")], ["{", {"Package": "notest", "Action": "skip"}])
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertIn("1 lines were not JSON", result.stdout)
        self.assertIn("1 with no test files, 0 without a terminal result", result.stdout)

    def test_package_skips_are_not_counted_as_passes(self):
        result = self.run_summary([("p", "test")], [{"Package": "p", "Action": "skip"}])
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("**0 pass**, 0 fail, 0 build failure, 1 with no tests passed", result.stdout)

    def test_runner_failures_do_not_erase_native_outcomes(self):
        names = ("upload", "drain", "native")
        result = self.run_summary([(p, "test") for p in names], [
            {"Package": "upload", "Action": "output", "Output": "goqnx runner: test binary staging failed\n"},
            {"Package": "upload", "Action": "fail"},
            {"Package": "drain", "Action": "pass", "Test": "TestCompleted"},
            {"Package": "drain", "Action": "output", "Output": "*** Test I/O incomplete 24s after exiting.\n"},
            {"Package": "drain", "Action": "fail"},
            {"Package": "native", "Action": "fail", "Test": "TestNativeFailure"},
            {"Package": "native", "Action": "output", "Output": "goqnx runner: SSH transport returned 255\n"},
            {"Package": "native", "Action": "fail"},
        ])
        self.assertIn("0 without a terminal result, 2 runner failure", result.stdout)
        self.assertIn("`upload` | runner failure | 0 | 0 | 0 |", result.stdout)
        self.assertIn("`drain` | runner failure | 1 | 0 | 0 |", result.stdout)
        self.assertIn("`native` | fail | 0 | 1 | 0 | TestNativeFailure", result.stdout)

    def test_host_watchdog_is_distinct_from_a_native_timeout(self):
        noisy = "TestStillRunning *** Test killed with quit: ran too long"
        result = self.run_summary([("host", "test"), ("guest", "test")], [
            {"Package": "host", "Action": "output", "Test": noisy, "Output": f"--- PASS: {noisy} (5m0s).\n"},
            {"Package": "host", "Action": "pass", "Test": noisy},
            {"Package": "host", "Action": "fail"},
            {"Package": "guest", "Action": "output", "Output": "panic: test timed out after 4m0s\n"},
            {"Package": "guest", "Action": "fail"},
        ])
        self.assertIn("`host` | runner failure | 0 | 0 | 0 |", result.stdout)
        self.assertIn("`guest` | fail | 0 | 0 | 0 |", result.stdout)


if __name__ == "__main__":
    unittest.main()
