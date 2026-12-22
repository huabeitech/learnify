import io
import os
import subprocess
import unittest
from unittest.mock import call, patch

with patch.dict(os.environ, GITHUB_SHA="abc", GITHUB_RUN_ID="123"):
    import publish


@patch("sys.stdout", new_callable=io.StringIO)
@patch("publish.time.sleep")
@patch("publish.subprocess.run")
class PushTest(unittest.TestCase):
    def test_retry_same_image(self, run, sleep, output):
        def execute(cmd, **kwargs):
            if cmd[0] == "sudo":
                return subprocess.CompletedProcess(cmd, 0, "push unknown blob token=secret")
            if cmd[1] == "push":
                return subprocess.CompletedProcess(cmd, 1 if sleep.call_count == 0 else 0,
                                                   "unknown blob https://example.org/?token=secret")
            return subprocess.CompletedProcess(cmd, 0, "metadata")

        run.side_effect = execute
        publish.stage("web", "repo/web", "amd64")
        commands = [c.args[0] for c in run.call_args_list]
        self.assertEqual(commands.count(["docker", "push", "repo/web:build-123-amd64"]), 2)
        self.assertEqual(sum(cmd[1] == "tag" for cmd in commands), 1)
        sleep.assert_called_once_with(10)
        self.assertIn("dockerd: unknown blob", output.getvalue())
        self.assertNotIn("secret", output.getvalue())

    def test_exhausted_retries(self, run, sleep, output):
        def execute(cmd, **kwargs):
            if cmd[1] != "push":
                raise FileNotFoundError()
            return subprocess.CompletedProcess(cmd, 1, "unknown blob")

        run.side_effect = execute
        with self.assertRaises(subprocess.CalledProcessError):
            publish.push("repo/web")
        self.assertEqual(sleep.call_args_list, [call(10), call(30), call(60)])
        self.assertEqual(output.getvalue().count("Push failed"), 4)

    @patch("publish.push_diagnostics")
    def test_error_classification(self, diagnostics, run, sleep, output):
        for error in ("connection reset by peer", "i/o timeout", "unexpected status code: 503"):
            run.side_effect = [subprocess.CompletedProcess([], 1, error),
                               subprocess.CompletedProcess([], 0, "ok")]
            publish.push("repo/web")
            sleep.assert_called_once_with(10)
            sleep.reset_mock()
        for error in ("unauthorized: timeout", "denied", "403 Forbidden", "invalid reference"):
            run.side_effect = [subprocess.CompletedProcess([], 1, error)]
            with self.assertRaises(subprocess.CalledProcessError):
                publish.push("repo/web")
            sleep.assert_not_called()
