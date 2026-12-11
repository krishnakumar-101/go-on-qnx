import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


SCRIPT = Path(__file__).resolve().parents[1] / "scripts" / "summarize-servo"
SECONDS = 2


def controller(priority, late=0, overruns=0, cpu=0, steps=2050):
    histogram = [steps - late, 0, 0, 0, 0, 0, late, 0]
    return {
        "stat_steps": steps, "late": late, "overruns": overruns, "latency_max_ns": 900_000 if late else 8_000,
        "histogram": histogram, "priority": priority, "cpu": cpu, "position_deg": 170.0, "settled": True,
    }


def watchdog(priority):
    return {"count": 2050, "overruns": 0, "latency_max_ns": 5_000, "histogram": [2050, 0, 0, 0, 0, 0, 0, 0], "priority": priority}


class SummarizeServoTest(unittest.TestCase):
    def write_run(self, out, late, overruns):
        """late maps (case, phase) to the number of late control steps."""
        for case, priority, wd in (("p50", 50, 10), ("p10", 10, 10), ("smp", 50, 40)):
            for phase in ("idle", "load"):
                missed = overruns if (case, phase) == ("p50", "load") else 0
                state = {"controller": controller(priority, late.get((case, phase), 0), overruns=missed),
                         "go_watchdog": watchdog(wd)}
                (out / f"{case}-{phase}.json").write_text(json.dumps(state))
            (out / f"{case}-load.txt").write_text("1000 requests in 2s, 0 failed\n")
            (out / f"{case}-gc.json").write_text(json.dumps({"gc_cycles": 500, "gc_pause_total_ns": 80_000_000}))
            (out / f"{case}-clamped.json").write_text(json.dumps({"target_deg": 500, "clamped": True}))
            (out / f"{case}-moved.json").write_text(json.dumps({"controller": controller(priority)}))
            (out / f"{case}-events.json").write_text(json.dumps({"counts": {"settled": 1, "clamped": 1}, "recent": []}))

    def run_summary(self, late, overruns=0):
        with tempfile.TemporaryDirectory() as work:
            self.write_run(Path(work), late, overruns)
            return subprocess.run([sys.executable, str(SCRIPT), work, str(SECONDS)], text=True, capture_output=True, check=False)

    def test_isolation_passes(self):
        result = self.run_summary({("p50", "idle"): 2, ("p50", "load"): 3, ("p10", "load"): 60})
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn("PASS", result.stdout)
        self.assertIn("| CPU 0 only | priority 10 | gateway under HTTP load and GC | 2050 |", result.stdout)

    def test_no_contrast_fails(self):
        result = self.run_summary({("p50", "load"): 3, ("p10", "load"): 4})
        self.assertEqual(result.returncode, 1)
        self.assertIn("too little interference", result.stdout)

    def test_invalid_load_fails(self):
        with tempfile.TemporaryDirectory() as work:
            self.write_run(Path(work), {("p10", "load"): 60}, 0)
            for report in ("0 requests in 2s, 0 failed", "100 requests in 2s, 1 failed",
                           "100 requests in 1s, 0 failed", ""):
                with self.subTest(report=report):
                    (Path(work) / "smp-load.txt").write_text(report)
                    result = subprocess.run([sys.executable, str(SCRIPT), work, str(SECONDS)],
                                            text=True, capture_output=True, check=False)
                    self.assertEqual(result.returncode, 1)
                    self.assertIn("failed HTTP load", result.stdout)

    def test_host_jitter_is_reported(self):
        result = self.run_summary({("p50", "load"): 40, ("p10", "load"): 400})
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn("40 of 2050 steps (1.95%", result.stdout)

    def test_high_priority_timer_overrun_fails(self):
        result = self.run_summary({("p50", "load"): 3, ("p10", "load"): 60}, overruns=1)
        self.assertEqual(result.returncode, 1)
        self.assertIn("timer overruns at priority 50: 1", result.stdout)


if __name__ == "__main__":
    unittest.main()
