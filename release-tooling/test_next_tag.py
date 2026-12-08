#!/usr/bin/env python3
"""Tests for next_tag.py."""

import contextlib
import io
import pathlib
import tempfile
import unittest
from unittest import mock

import next_tag

GO_MOD = "module github.com/Timewave-AB/go-telemetry\n\ngo 1.27\n"


def changelog(version: str, *entries: str) -> str:
	body = "".join(entry + "\n" for entry in entries)
	return f"# Changelog\n\n## Unreleased\n\n## {version}\n\n{body}\n## 0.0.0\n\n- **Breaking:** an older release's entry.\n"


class NextTag(unittest.TestCase):
	def test_first_release_counts_from_v0_0_0(self):
		for bump, want in (("patch", "v0.0.1"), ("minor", "v0.1.0"), ("major", "v1.0.0")):
			with self.subTest(bump=bump):
				tag, errors = next_tag.check_release([], bump, changelog(want[1:]), GO_MOD)
				self.assertEqual((tag, errors), (want, []))

	def test_each_bump_resets_the_lower_parts(self):
		for bump, want in (("patch", "v1.2.4"), ("minor", "v1.3.0")):
			with self.subTest(bump=bump):
				tag, errors = next_tag.check_release(["v1.2.3"], bump, changelog(want[1:]), GO_MOD)
				self.assertEqual((tag, errors), (want, []))
		tag, errors = next_tag.check_release(["v1.2.3"], "major", changelog("2.0.0"), GO_MOD.replace("telemetry\n", "telemetry/v2\n"))
		self.assertEqual((tag, errors), ("v2.0.0", []))

	def test_highest_tag_wins_by_number_not_by_text(self):
		tag, _ = next_tag.check_release(["v0.9.0", "v0.10.0", "v0.2.11"], "patch", changelog("0.10.1"), GO_MOD)
		self.assertEqual(tag, "v0.10.1")

	def test_unknown_bump_is_an_error(self):
		with self.assertRaisesRegex(ValueError, "unknown bump 'tiny'"):
			next_tag.check_release([], "tiny", changelog("0.0.1"), GO_MOD)

	def test_tags_that_are_not_plain_versions_are_ignored(self):
		tags = ["v0.1.0", "v9.0.0-rc.1", "v8", "version-7.0.0", "v6.0.0+build", ""]
		tag, _ = next_tag.check_release(tags, "patch", changelog("0.1.1"), GO_MOD)
		self.assertEqual(tag, "v0.1.1")


class ChangelogHeading(unittest.TestCase):
	def test_missing_heading_is_refused(self):
		tag, errors = next_tag.check_release([], "minor", "# Changelog\n\n## Unreleased\n\n- An entry.\n", GO_MOD)
		self.assertEqual(tag, "v0.1.0")
		self.assertEqual(len(errors), 1)
		self.assertIn("CHANGELOG.md has no '## 0.1.0' heading", errors[0])

	def test_missing_heading_after_a_tag_names_the_release_to_create_by_hand(self):
		_, errors = next_tag.check_release(["v0.1.0"], "patch", changelog("0.1.0"), GO_MOD)
		self.assertEqual(len(errors), 2)
		self.assertIn("CHANGELOG.md has no '## 0.1.1' heading", errors[0])
		self.assertIn("gh release create v0.1.0 --generate-notes --title v0.1.0", errors[1])

	def test_heading_must_be_the_whole_line(self):
		for line in ("## 0.1.0 - 2026-01-01", "### 0.1.0", "## 0.1.01", "text ## 0.1.0"):
			with self.subTest(line=line):
				_, errors = next_tag.check_release([], "minor", f"# Changelog\n\n{line}\n\n- An entry.\n", GO_MOD)
				self.assertIn("CHANGELOG.md has no '## 0.1.0' heading", errors[0])


class BreakingEntry(unittest.TestCase):
	SPELLINGS = ("- **Breaking:** Init returns an error.", "  - **Breaking:** an indented entry.", "- **Breaking**: colon outside the bold.", "* **Breaking:** a star bullet.")

	def errors_for(self, latest: str, bump: str, new: str, entry: str) -> list[str]:
		_, errors = next_tag.check_release([latest], bump, changelog(new, "- A fix.", entry), GO_MOD)
		return errors

	def test_patch_release_is_refused_before_and_after_v1(self):
		for latest, new in (("v0.1.0", "0.1.1"), ("v1.0.0", "1.0.1")):
			for entry in self.SPELLINGS:
				with self.subTest(latest=latest, entry=entry):
					errors = self.errors_for(latest, "patch", new, entry)
					self.assertEqual(len(errors), 1)
					self.assertIn(f"**Breaking:** entry under '## {new}'", errors[0])
					self.assertIn(f"a patch release from {latest} must not break its users", errors[0])

	def test_minor_release_is_refused_from_v1(self):
		for entry in self.SPELLINGS:
			with self.subTest(entry=entry):
				errors = self.errors_for("v1.0.0", "minor", "1.1.0", entry)
				self.assertEqual(len(errors), 1)
				self.assertIn("a minor release from v1.0.0 must not break its users", errors[0])

	def test_minor_release_before_v1_may_break(self):
		for entry in self.SPELLINGS:
			with self.subTest(entry=entry):
				self.assertEqual(self.errors_for("v0.9.3", "minor", "0.10.0", entry), [])

	def test_major_release_may_break(self):
		self.assertEqual(self.errors_for("v0.9.3", "major", "1.0.0", self.SPELLINGS[0]), [])

	def test_an_entry_on_the_line_after_the_heading_counts(self):
		text = "## 0.1.1\n- **Breaking:** no blank line above.\n"
		_, errors = next_tag.check_release(["v0.1.0"], "patch", text, GO_MOD)
		self.assertEqual(len(errors), 1)

	def test_only_the_new_versions_section_counts(self):
		# changelog() always holds a Breaking entry under the older ## 0.0.0.
		tag, errors = next_tag.check_release(["v0.1.0"], "patch", changelog("0.1.1", "- A fix."), GO_MOD)
		self.assertEqual((tag, errors), ("v0.1.1", []))

	def test_the_word_inside_an_entry_is_not_a_breaking_entry(self):
		for entry in ("- Fix a typo in the **Breaking:** note.", "Prose that says **Breaking:** outside a list entry."):
			with self.subTest(entry=entry):
				self.assertEqual(self.errors_for("v0.1.0", "patch", "0.1.1", entry), [])


class ModulePath(unittest.TestCase):
	def check(self, latest: str, new: str, module: str) -> list[str]:
		_, errors = next_tag.check_release([latest], "major", changelog(new), f"// A comment.\nmodule {module}\n\ngo 1.27\n")
		return errors

	def test_v1_needs_no_suffix(self):
		self.assertEqual(self.check("v0.4.0", "1.0.0", "example.com/telemetry"), [])

	def test_v2_needs_its_suffix(self):
		errors = self.check("v1.4.0", "2.0.0", "example.com/telemetry")
		self.assertEqual(len(errors), 1)
		self.assertIn("ending with /v2", errors[0])
		self.assertIn("example.com/telemetry", errors[0])

	def test_v2_with_its_suffix_passes(self):
		self.assertEqual(self.check("v1.4.0", "2.0.0", "example.com/telemetry/v2"), [])

	def test_another_majors_suffix_is_refused(self):
		self.assertIn("ending with /v3", self.check("v2.0.0", "3.0.0", "example.com/telemetry/v2")[0])
		self.assertIn("ending with /v2", self.check("v1.0.0", "2.0.0", "example.com/telemetry/v22")[0])
		self.assertIn("ending with /v2", self.check("v1.0.0", "2.0.0", "example.com/telemetryv2")[0])

	def test_missing_module_line_is_refused(self):
		_, errors = next_tag.check_release(["v1.0.0"], "major", changelog("2.0.0"), "go 1.27\n")
		self.assertEqual(errors, ["Releasing v2.x requires a go.mod module path ending with /v2 (current: none)"])

	def test_minor_release_of_v2_still_needs_the_suffix(self):
		_, errors = next_tag.check_release(["v2.0.0"], "minor", changelog("2.1.0"), GO_MOD)
		self.assertIn("ending with /v2", errors[0])


class CommandLine(unittest.TestCase):
	def setUp(self):
		folder = tempfile.TemporaryDirectory()
		self.addCleanup(folder.cleanup)
		self.changelog = pathlib.Path(folder.name, "CHANGELOG.md")
		self.go_mod = pathlib.Path(folder.name, "go.mod")
		self.go_mod.write_bytes(GO_MOD.encode())
		self.ARGUMENTS = ["--bump", "minor", "--changelog", str(self.changelog), "--go-mod", str(self.go_mod)]

	def run_main(self, tags: str, arguments: list[str], changelog_text: str = "") -> tuple[int, str, str]:
		self.changelog.write_bytes(changelog_text.encode())
		stdout, stderr = io.StringIO(), io.StringIO()
		with mock.patch("sys.stdin", io.StringIO(tags)):
			with contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
				try:
					code = next_tag.main(arguments)
				except SystemExit as exit:
					code = exit.code
		return code, stdout.getvalue(), stderr.getvalue()

	def test_prints_only_the_output_line_on_stdout(self):
		code, stdout, stderr = self.run_main("v0.1.0\nv0.1.1\n", self.ARGUMENTS, changelog("0.2.0", "- Stöd för å, ä och ö."))
		self.assertEqual((code, stdout), (0, "new_tag=v0.2.0\n"))
		self.assertIn("Latest tag: v0.1.1", stderr)

	def test_a_refused_release_exits_1_with_error_annotations_and_no_tag(self):
		code, stdout, stderr = self.run_main("v0.1.0\n", ["--bump", "patch"] + self.ARGUMENTS[2:], changelog("0.1.0"))
		self.assertEqual((code, stdout), (1, ""))
		self.assertEqual(len([line for line in stderr.splitlines() if line.startswith("::error::")]), 2)

	def test_the_module_path_is_read_from_the_go_mod_file(self):
		code, stdout, stderr = self.run_main("v1.0.0\n", ["--bump", "major"] + self.ARGUMENTS[2:], changelog("2.0.0"))
		self.assertEqual((code, stdout), (1, ""))
		self.assertIn("(current: github.com/Timewave-AB/go-telemetry)", stderr)

	def test_each_argument_is_required(self):
		for index in (0, 2, 4):
			arguments = self.ARGUMENTS[:index] + self.ARGUMENTS[index + 2 :]
			with self.subTest(missing=self.ARGUMENTS[index]):
				code, stdout, stderr = self.run_main("", arguments)
				self.assertEqual((code, stdout), (2, ""))
				self.assertIn(self.ARGUMENTS[index], stderr)

	def test_a_bump_outside_the_three_is_refused(self):
		code, stdout, stderr = self.run_main("", ["--bump", "tiny"] + self.ARGUMENTS[2:])
		self.assertEqual((code, stdout), (2, ""))
		self.assertIn("'major', 'minor', 'patch'", stderr)

	def test_help_shows_the_usage_example_as_written(self):
		code, stdout, _ = self.run_main("", ["--help"])
		self.assertEqual(code, 0)
		self.assertIn("one per line:\n\n", stdout)
		self.assertIn("git tag --list 'v*' | release-tooling/next_tag.py --bump minor --changelog CHANGELOG.md --go-mod go.mod\n", stdout)


if __name__ == "__main__":
	unittest.main()
