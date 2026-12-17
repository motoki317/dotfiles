#!/usr/bin/env python3
"""CLI tests for gemini-rewrite. Run it as `python3 -I <this file>`."""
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


class Research(unittest.TestCase):
    def prompt(self, **hub):
        env = {k: v for k, v in os.environ.items() if not k.startswith("NOCTILUCA_")}
        p = subprocess.run([sys.executable, "-I", str(SCRIPT), "--print-prompt", "-"], input="draft\n",
                           capture_output=True, text=True, env={**env, **hub})
        self.assertEqual(p.returncode, 0, p.stderr)
        return p.stdout

    def test_noctiluca_research_is_read_only_and_needs_the_session_hub(self):
        out = self.prompt(NOCTILUCA_HUB_URL="http://127.0.0.1:1/mcp", NOCTILUCA_HUB_BEARER="t")
        self.assertIn("noctiluca/SKILL.md", out)
        self.assertIn("これらのサービスには読むツールとコマンド", out)
        for hub in ({}, {"NOCTILUCA_HUB_URL": "http://127.0.0.1:1/mcp"}):
            out = self.prompt(**hub)
            self.assertNotIn("noctiluca", out)
            self.assertIn("コマンドは実行しないでください", out)


class Engines(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.agy = self.root / "agy"
        self.freehand = self.root / "freehand"
        self.fake(self.agy, "exit 7")
        self.fake(self.freehand, "echo '<<<REWRITE>>>'; echo revised")

    def fake(self, path, body):
        path.write_text(f"#!/bin/sh\nset -eu\n{body}\n")
        path.chmod(0o700)

    def rewrite(self, *args):
        env = {**os.environ, "TMPDIR": str(self.root), "GEMINI_REWRITE_AGY": str(self.agy),
               "GEMINI_REWRITE_FREEHAND": str(self.freehand)}
        return subprocess.run([sys.executable, "-I", str(SCRIPT), *args], input="original draft\n",
                              text=True, capture_output=True, env=env)

    def test_auto_falls_back_with_prompt_on_stdin(self):
        self.fake(self.freehand, '''
            test "$*" = '-p - --model gpt-6.3-astra'
            cmp - ../prompt.md
            grep -q 'original draft' ../prompt.md
            echo diagnostic >&2
            echo '<<<REWRITE>>>'
            echo revised
        ''')
        p = self.rewrite("-")
        self.assertEqual(p.returncode, 0, p.stderr)
        self.assertIn("agy exited with status 7", p.stderr)
        self.assertIn("falling back to FreeHand", p.stderr)
        self.assertIn("result by FreeHand (gpt-6.3-astra, through freehand -p)", p.stderr)
        tmp = next(self.root.glob("gemini-rewrite-*"))
        self.assertEqual((tmp / "rewrite.md").read_text(), "revised\n")
        self.assertEqual((tmp / "freehand.stderr").read_text(), "diagnostic\n")

    def test_auto_keeps_successful_gemini_result(self):
        self.fake(self.agy, '''echo '{"event":"result","result":{"status":"SUCCESS","response":"first"}}' ''')
        p = self.rewrite("-")
        self.assertEqual(p.returncode, 0, p.stderr)
        self.assertEqual(p.stdout.strip(), "first")

    def test_gemini_only_does_not_fall_back(self):
        p = self.rewrite("--engine", "gemini", "-")
        self.assertEqual(p.returncode, 1)
        self.assertNotIn("falling back", p.stderr)

    def test_freehand_cannot_start_a_nested_rewrite(self):
        self.fake(self.freehand, f'exec "{sys.executable}" -I "{SCRIPT}" --engine gemini -')
        p = self.rewrite("--engine", "freehand", "-")
        self.assertEqual(p.returncode, 1)
        self.assertIn("refusing to run a nested rewrite", p.stderr)
        self.assertNotIn("gemini failed", p.stderr)

    def test_claude_is_not_an_engine(self):
        p = self.rewrite("--engine", "claude", "-")
        self.assertEqual(p.returncode, 2)
        self.assertIn("invalid choice", p.stderr)

    def test_freehand_failure_discards_partial_output(self):
        self.fake(self.freehand, "echo partial; echo unavailable >&2; exit 9")
        p = self.rewrite("--engine", "freehand", "-")
        self.assertEqual(p.returncode, 1)
        self.assertIn("freehand exited with status 9: unavailable", p.stderr)
        self.assertEqual(p.stdout, "")

    def test_freehand_rejects_empty_output(self):
        self.fake(self.freehand, "echo ' '")
        p = self.rewrite("--engine", "freehand", "-")
        self.assertEqual(p.returncode, 1)
        self.assertIn("freehand returned no text", p.stderr)

    def test_freehand_edits_a_copy_or_warns_if_unchanged(self):
        subprocess.run(["git", "init", "-q", str(self.root)], check=True)
        file = self.root / "source.py"
        file.write_text("# original\n")
        base = subprocess.check_output(["git", "write-tree"], cwd=self.root, text=True).strip()
        args = ("--engine", "freehand", "--edit", "--base", base, str(file))
        p = self.rewrite(*args)
        self.assertEqual(p.returncode, 0, p.stderr)
        self.assertIn("changed none of the files", p.stderr)
        self.fake(self.freehand, "echo '# revised' > ../edit/1/source.py; echo done")
        p = self.rewrite(*args)
        self.assertEqual(p.returncode, 0, p.stderr)
        self.assertIn("-# original\n+# revised", p.stdout)
        self.assertEqual(file.read_text(), "# revised\n")


if __name__ == "__main__":
    unittest.main()
