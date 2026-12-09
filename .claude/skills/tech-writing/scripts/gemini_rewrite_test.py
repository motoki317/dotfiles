#!/usr/bin/env python3
"""Argument parsing of gemini-rewrite. Run it as `python3 -I <this file>`."""
import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parent / "gemini-rewrite"


class ContextArgs(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.paths = {}
        for name in ("draft", "src1", "src2", "src3"):
            self.paths[name] = Path(tmp.name) / f"{name}.md"
            self.paths[name].write_text(f"text of {name}\n", encoding="utf-8")

    def run_script(self, *names, stdin=None):
        argv = [str(self.paths.get(n, n)) for n in names]
        return subprocess.run([sys.executable, "-I", str(SCRIPT), "--print-prompt", *argv],
                              input=stdin or "", capture_output=True, text=True)

    def test_context_takes_several_sources_and_repeats(self):
        p = self.run_script("draft", "--context", "src1", "src2", "--kind", "pr", "--context", "src3")
        self.assertEqual(p.returncode, 0, p.stderr)
        self.assertIn("text of draft", p.stdout)
        for name in ("src1", "src2", "src3"):
            self.assertIn(f"- {self.paths[name]}", p.stdout)
            self.assertNotIn(f"text of {name}", p.stdout)

    def test_draft_after_context_fails_before_any_model_runs(self):
        p = self.run_script("--context", "src1", "src2", "src3", "draft", stdin="text from stdin\n")
        self.assertEqual(p.returncode, 1)
        self.assertIn("before --context", p.stderr)

    def test_no_file_fails_instead_of_reading_stdin(self):
        p = self.run_script(stdin="text from stdin\n")
        self.assertEqual(p.returncode, 1)
        self.assertIn("no FILE to rewrite", p.stderr)
        self.assertNotIn("text from stdin", p.stdout)

    def test_edit_with_no_file_does_not_offer_stdin(self):
        p = self.run_script("--edit")
        self.assertEqual(p.returncode, 1)
        self.assertIn("no FILE to edit", p.stderr)
        self.assertNotIn("stdin", p.stderr)

    def test_dash_reads_the_draft_from_stdin(self):
        p = self.run_script("-", "--context", "src1", stdin="text from stdin\n")
        self.assertEqual(p.returncode, 0, p.stderr)
        self.assertIn("text from stdin", p.stdout)

    def test_usage_names_file_before_context(self):
        p = self.run_script("--help")
        self.assertEqual(p.returncode, 0, p.stderr)
        usage = p.stdout.split("\n\n")[0]
        self.assertTrue(usage.startswith("usage:"), usage)
        self.assertLess(usage.index("FILE"), usage.index("--context"), usage)


class SlackVoice(unittest.TestCase):
    ENV = {"GEMINI_REWRITE_SLACK_VOICE": "env voice"}

    def prompt(self, *args, env=ENV):
        p = subprocess.run([sys.executable, "-I", str(SCRIPT), "--print-prompt", *args, "-"], input="draft\n",
                           capture_output=True, text=True, env={**os.environ, **env})
        self.assertEqual(p.returncode, 0, p.stderr)
        return p.stdout

    def test_slack_takes_the_voice_from_the_environment(self):
        self.assertIn("env voice", self.prompt("--kind", "slack"))

    def test_voice_option_replaces_the_environment(self):
        out = self.prompt("--kind", "slack", "--voice", "option voice")
        self.assertIn("option voice", out)
        self.assertNotIn("env voice", out)

    def test_other_kinds_ignore_the_environment(self):
        for args in (("--kind", "pr"), ()):
            self.assertNotIn("env voice", self.prompt(*args))


if __name__ == "__main__":
    unittest.main()
