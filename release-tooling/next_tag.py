#!/usr/bin/env python3
"""Compute a release's tag and refuse a release that breaks semver.

Reads the repository's tags on stdin, one per line:

	git tag --list 'v*' | release-tooling/next_tag.py --bump minor --changelog CHANGELOG.md --go-mod go.mod

Prints `new_tag=vX.Y.Z` on stdout, in the form $GITHUB_OUTPUT takes, and everything else on stderr.
Exits 1, printing no tag, when the release is refused.
"""

import argparse
import re
import sys

TAG = re.compile(r"v(\d+)\.(\d+)\.(\d+)")
# An entry breaks its users when it opens with the bold word, with the colon inside or outside the bold.
BREAKING_ENTRY = re.compile(r"\s*[-*] \*\*Breaking(:\*\*|\*\*:)")


def check_release(tags: list[str], bump: str, changelog_text: str, go_mod_text: str) -> tuple[str, list[str]]:
	"""Return the next tag, and the reasons to refuse the release: none when it may be tagged."""
	latest = latest_version(tags)
	major, minor, patch = latest
	if bump == "major":
		new = (major + 1, 0, 0)
	elif bump == "minor":
		new = (major, minor + 1, 0)
	elif bump == "patch":
		new = (major, minor, patch + 1)
	else:
		raise ValueError(f"unknown bump {bump!r}")
	latest_tag = "v" + ".".join(map(str, latest))
	errors = changelog_errors(changelog_text, new, bump, latest_tag) + module_path_errors(go_mod_text, new[0])
	return "v" + ".".join(map(str, new)), errors


def latest_version(tags: list[str]) -> tuple[int, int, int]:
	"""Return the highest vX.Y.Z among tags, or 0.0.0 before the first release."""
	versions = [tuple(map(int, match.groups())) for match in map(TAG.fullmatch, tags) if match]
	return max(versions, default=(0, 0, 0))


def changelog_errors(changelog_text: str, new: tuple[int, int, int], bump: str, latest_tag: str) -> list[str]:
	"""A release's entries sit under its own heading, and only a minor release before v1.0.0 or a major one may break its users."""
	heading = "## " + ".".join(map(str, new))
	lines = changelog_text.splitlines()
	if heading not in lines:
		errors = [f"CHANGELOG.md has no '{heading}' heading: on main, rename '## Unreleased' to it, add an empty '## Unreleased' above, and run the release again"]
		# A run that failed after pushing its tag leaves the tag without a release, and the next run lands here.
		if latest_tag != "v0.0.0":
			errors.append(f"If the tag {latest_tag} has no GitHub release, don't rename anything: create the release by hand with: gh release create {latest_tag} --generate-notes --title {latest_tag}")
		return errors
	may_break = bump == "major" or (bump == "minor" and new[0] == 0)
	if may_break:
		return []
	in_section = False
	for line in lines:
		if line.startswith("## "):
			in_section = line == heading
		elif in_section and BREAKING_ENTRY.match(line):
			return [f"CHANGELOG.md has a **Breaking:** entry under '{heading}': a {bump} release from {latest_tag} must not break its users. Rename the heading to the next major version, or before v1.0.0 to the next minor version, and run the release with that bump"]
	return []


def module_path_errors(go_mod_text: str, major: int) -> list[str]:
	"""A module at v2 or above needs a /vN suffix on its path: https://go.dev/ref/mod#major-version-suffixes"""
	if major < 2:
		return []
	module = next((line.split()[1] for line in go_mod_text.splitlines() if line.startswith("module ") and len(line.split()) > 1), "")
	if module.endswith(f"/v{major}"):
		return []
	return [f"Releasing v{major}.x requires go.mod module path ending with /v{major} (current: {module})"]


def main(argv: list[str]) -> int:
	parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
	parser.add_argument("--bump", required=True, choices=("major", "minor", "patch"))
	parser.add_argument("--changelog", required=True, help="path of CHANGELOG.md")
	parser.add_argument("--go-mod", required=True, help="path of go.mod")
	args = parser.parse_args(argv)
	tags = sys.stdin.read().split()
	with open(args.changelog, encoding="utf-8") as file:
		changelog_text = file.read()
	with open(args.go_mod, encoding="utf-8") as file:
		go_mod_text = file.read()
	print("Latest tag: v" + ".".join(map(str, latest_version(tags))), file=sys.stderr)
	new_tag, errors = check_release(tags, args.bump, changelog_text, go_mod_text)
	for error in errors:
		print(f"::error::{error}", file=sys.stderr)
	if errors:
		return 1
	print(f"new_tag={new_tag}")
	return 0


if __name__ == "__main__":
	sys.exit(main(sys.argv[1:]))
