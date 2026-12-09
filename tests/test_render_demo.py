import runpy
import tempfile
import unittest
from pathlib import Path


render_demo = runpy.run_path(str(Path(__file__).resolve().parents[1] / "scripts" / "render-demo"))
suite_excerpt = render_demo["suite_excerpt"]
OPTIONS = "Packages: std\nFlags: -short -tags=timetzdata -count=1 -p=4 -timeout=240s\n"
PACKAGES = "example\ttest\nexample/internal\tno-test\n"
SUMMARY = """\
- Package manifest: **2** selected, **1** with test files.
- Package outcomes: **1 pass**, 0 fail, 0 build failure, 0 with no tests passed, 1 with no test files, 0 without a terminal result.
- Top-level test, example and fuzz-seed-driver outcomes: **2 passed**, 0 failed, 0 skipped (subtests are not counted separately).
"""


class RenderDemoTest(unittest.TestCase):
    def test_accepts_accounted_baseline(self):
        manifest, outcomes, tests = suite_excerpt(SUMMARY, OPTIONS, PACKAGES)
        self.assertEqual(manifest, "2 selected, 1 with test files.")
        self.assertEqual(outcomes[0], "1 pass")
        self.assertEqual(tests, "2 passed, 0 failed, 0 skipped")

    def test_rejects_wrong_suite_or_poller(self):
        for options in (OPTIONS.replace("std", "example"), OPTIONS.replace("timetzdata", "timetzdata,qnxpulse")):
            with self.subTest(options=options), self.assertRaises(SystemExit):
                suite_excerpt(SUMMARY, options, PACKAGES)

    def test_rejects_incomplete_or_empty_native_run(self):
        incomplete = SUMMARY.replace("1 with no test files, 0 without", "0 with no test files, 1 without")
        for summary in (incomplete, SUMMARY.replace("2 passed", "0 passed")):
            with self.subTest(summary=summary), self.assertRaises(SystemExit):
                suite_excerpt(summary, OPTIONS, PACKAGES)

    def test_rejects_mismatched_manifest(self):
        with self.assertRaisesRegex(SystemExit, "does not match"):
            suite_excerpt(SUMMARY, OPTIONS, "example\ttest\n")

    def test_rejects_mismatched_smoke_transcripts_or_failed_writer(self):
        with tempfile.TemporaryDirectory() as work:
            run = Path(work)
            version = f"{'a' * 64}  patches/0001-qnx-amd64.patch\n"
            default = run / "default.txt"
            pulse = run / "pulse.txt"
            summary = run / "summary.md"
            default.write_text("Mode: default; sample build tags: <none>\n" + version, encoding="utf-8")
            pulse.write_text("Mode: pulse; sample build tags: qnxpulse\n" + version, encoding="utf-8")
            (run / "repository-patch.sha256").write_text(version.replace("a" * 64, "b" * 64), encoding="utf-8")
            load = render_demo["load_evidence"]
            with self.assertRaisesRegex(SystemExit, "same Go patch"):
                load(default, pulse, summary)
            with self.assertRaisesRegex(SystemExit, "Mode: default"):
                load(pulse, default, summary)
            (run / "repository-patch.sha256").write_text(version, encoding="utf-8")
            (run / "log-writer-exit-status.txt").write_text("1\n", encoding="utf-8")
            with self.assertRaisesRegex(SystemExit, "writer failed"):
                load(default, pulse, summary)
