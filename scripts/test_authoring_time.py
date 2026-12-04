"""Exercise the authoring timer through its CLI."""
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


class TimingTrial(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.cli = [str(Path(__file__).with_name("authoring-time")),
                    str(Path(self.tmp.name) / "trial.sqlite")]
        self.call("start", "--at", "2026-01-01T00:00:00Z")

    def call(self, *args, code=0):
        p = subprocess.run(self.cli + list(args), capture_output=True, text=True)
        self.assertEqual(p.returncode, code, p.stderr)
        return p.stdout

    def test_historical_trial(self):
        start = "2026-01-01T00:00:01Z"
        self.call("observe", "draft", "--start", start, "--seconds", ".3",
                  "--exit-code", "1", "--check", "caught-issue", "--note", "missing anchor")
        self.call("observe", "draft retry", "--start", start, "--seconds", ".2",
                  "--exit-code", "0", "--kind", "check")
        self.call("observe", "final export", "--start", start, "--seconds", "3", "--kind", "render")
        self.call("assess", "2", "confirmed-fix", "--note", "anchor now resolves")
        self.call("mark", "valid-draft", "--at", "2026-01-01T00:00:03Z")
        self.call("mark", "verified-delivery", "--at", "2026-01-01T00:00:08Z")
        self.call("mark", "visual-approval", "--at", "2026-01-01T00:00:09Z", code=1)
        self.call("start", code=1)
        report = json.loads(self.call("report"))
        self.assertEqual(report["elapsed_wall_seconds"], 8)
        self.assertEqual(report["renders"]["sum_command_seconds"], 3)
        self.assertEqual(report["checks"]["count"], 2)
        self.assertEqual(report["checks"]["documented_helpful"], 2)
        self.assertIsNone(report["commands"][2]["exit_code"])

    def test_command_status_and_parallel_runs(self):
        procs = [subprocess.Popen(self.cli + ["run", "--kind", "check", "check", "--",
                                  sys.executable, "-c", "import time; time.sleep(.04)"],
                                  stdout=subprocess.PIPE, stderr=subprocess.PIPE) for _ in range(4)]
        for p in procs:
            _, err = p.communicate(timeout=10)
            self.assertEqual(p.returncode, 0, err)
        self.call("run", "--kind", "render", "failed", "--", sys.executable,
                  "-c", "raise SystemExit(23)", code=23)
        self.call("run", "missing", "--", "/this-command-cannot-exist", code=127)
        report = json.loads(self.call("report"))
        self.assertEqual(report["checks"]["outcomes"]["unassessed"], 4)
        self.assertEqual(report["checks"]["documented_helpful"], 0)
        self.assertEqual(report["renders"]["completed"], 1)
        self.assertEqual(sorted(r["exit_code"] for r in report["commands"]), [0, 0, 0, 0, 23, 127])
        self.assertTrue(all(r["start"] and r["end"] and r["seconds"] >= 0 for r in report["commands"]))
        self.call("assess", "1", "caught-issue", "--note", "", code=1)


if __name__ == "__main__":
    unittest.main()
