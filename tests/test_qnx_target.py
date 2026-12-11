"""Verify target selection without a QNX installation."""

import os
from pathlib import Path
import subprocess
import unittest


ROOT = Path(__file__).resolve().parents[1]


class TargetTest(unittest.TestCase):
    def target(self, **overrides):
        return subprocess.run(
            ["bash", "-ec", """
                source scripts/qnx-target
                printf '%s %s %s %s %s' "$qnx_arch" "$qnx_cpu" "$qnx_ssh_port" \
                    "$qnx_http_port" "$GOQNX_VM_DIR"
            """],
            cwd=ROOT,
            env={"HOME": "/test", "PATH": os.environ["PATH"], **overrides},
            capture_output=True,
            text=True,
        )

    def test_separate_guests(self):
        self.assertEqual(self.target().stdout,
                         "amd64 x86_64 12222 18080 /test/.cache/go-on-qnx/guest")
        self.assertEqual(self.target(GOQNX_ARCH="arm64").stdout,
                         "arm64 aarch64le 12272 18082 /test/.cache/go-on-qnx/guest-arm64")

    def test_explicit_guest_directory(self):
        result = self.target(GOQNX_ARCH="arm64", GOQNX_VM_DIR="/vm/with spaces")
        self.assertEqual(result.stdout, "arm64 aarch64le 12272 18082 /vm/with spaces")

    def test_unknown_arch_is_an_error(self):
        result = self.target(GOQNX_ARCH="arm")
        self.assertEqual(result.returncode, 2)
        self.assertIn("Unsupported GOQNX_ARCH: arm", result.stderr)
