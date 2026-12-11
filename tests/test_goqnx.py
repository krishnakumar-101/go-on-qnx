"""Check the user entry point without an SDK or a live guest."""

import os
from pathlib import Path
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]


class GoQNXTest(unittest.TestCase):
    def invoke(self, *args, **overrides):
        with tempfile.TemporaryDirectory(prefix="goqnx outside repo ") as work:
            env = {"PATH": os.environ["PATH"], "HOME": work, **overrides}
            return subprocess.run(
                [ROOT / "scripts/goqnx", *args], cwd=work, env=env,
                capture_output=True, text=True, timeout=30,
            )

    def test_help_does_not_require_a_toolchain(self):
        result = self.invoke("--help")
        self.assertEqual(result.returncode, 0)
        self.assertIn("--arch amd64|arm64", result.stdout)

    def test_invalid_commands_and_targets_fail_before_setup(self):
        for args, expected in [
            (["--arch"], "missing --arch"),
            (["--arch", "arm", "build"], "Unsupported GOQNX_ARCH"),
            (["push"], "unknown command"),
            (["demo", "foo"], "takes no arguments"),
            (["build", "."], "missing toolchain"),
            (["--cgo", "build", "."], "GOQNX_SDP"),
        ]:
            with self.subTest(args=args):
                result = self.invoke(*args)
                self.assertNotEqual(result.returncode, 0)
                self.assertIn(expected, result.stderr)

    def test_rejects_a_non_port_toolchain(self):
        with tempfile.TemporaryDirectory() as checkout:
            binary = Path(checkout) / "bin/go"
            binary.parent.mkdir()
            binary.write_text("#!/bin/sh\necho unexpected-execution\n")
            binary.chmod(0o755)
            result = self.invoke("env", "GOARCH", GO_QNX_GOROOT=checkout)
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("wrong Go revision", result.stderr)
            self.assertNotIn("unexpected-execution", result.stdout)
