# /// script
# requires-python = ">=3.12"
# dependencies = ["jsonschema==4.23.0", "pyyaml==6.0.2"]
# ///
"""Artifact validator (standards/artifacts.md). Run by scripts/artifact-check.sh
in a pinned uv container; it never reads the host directly.

Usage: artifact_check.py SCHEMA_DIR INDEX
  INDEX is a tab-separated file, one artifact candidate per line:
    <snapshot path> <TAB> <original path> <TAB> <require: 1|0>
  require=1 when the file sits under a work root or --require-type was given:
  such a file fails without frontmatter or without `type`. Otherwise a file
  without `type` is not an artifact and is skipped.

Exit 0: every artifact valid. 1: a violation (file, field, rule).
2: usage, an unknown `type`, or a missing or broken schema.
"""
import re
import sys
from pathlib import Path

import yaml
from jsonschema import Draft202012Validator


class Loader(yaml.SafeLoader):
    """SafeLoader that keeps timestamps and dates as strings, as written."""


Loader.yaml_implicit_resolvers = {
    k: [(tag, rx) for tag, rx in v if tag != "tag:yaml.org,2002:timestamp"]
    for k, v in yaml.SafeLoader.yaml_implicit_resolvers.items()
}

TYPE_RE = re.compile(r"^[a-z][a-z-]*$")


def frontmatter(text):
    """The YAML text between the first two '---' lines, or None."""
    lines = text.split("\n")
    if not lines or lines[0].rstrip("\r") != "---":
        return None
    for i in range(1, len(lines)):
        if lines[i].rstrip("\r") == "---":
            return "\n".join(lines[1:i])
    return None


def main(argv):
    if len(argv) != 3:
        print(__doc__, file=sys.stderr)
        return 2
    schema_dir, index = Path(argv[1]), Path(argv[2])
    validators = {}
    checked = skipped = 0
    violations, fatal = [], []

    def report(orig, field, rule):
        violations.append(f"{orig}: {field}: {rule}")

    for row in index.read_text(encoding="utf-8").splitlines():
        if not row:
            continue
        snap, orig, require = row.split("\t")
        text = Path(snap).read_text(encoding="utf-8", errors="replace")
        fm = frontmatter(text)
        if fm is None:
            if require == "1":
                report(orig, "(frontmatter)", "no frontmatter; create artifacts with /factory-new")
            else:
                skipped += 1
            continue
        try:
            data = yaml.load(fm, Loader=Loader)  # noqa: S506 (SafeLoader subclass)
        except yaml.YAMLError as e:
            report(orig, "(frontmatter)", "not valid YAML: " + " ".join(str(e).split()))
            continue
        if not isinstance(data, dict) or "type" not in data:
            if require == "1":
                report(orig, "type", "missing; every artifact names its type")
            else:
                skipped += 1
            continue
        t = data["type"]
        if not isinstance(t, str) or not TYPE_RE.match(t):
            fatal.append(f"{orig}: type: {t!r} is not a type name")
            continue
        if t not in validators:
            path = schema_dir / f"{t}.schema.yaml"
            if not path.is_file():
                validators[t] = None
            else:
                try:
                    schema = yaml.load(path.read_text(encoding="utf-8"), Loader=Loader)  # noqa: S506
                    Draft202012Validator.check_schema(schema)
                    validators[t] = Draft202012Validator(schema)
                except Exception as e:  # a broken schema fails closed
                    fatal.append(f"schemas/{t}.schema.yaml: broken schema: {' '.join(str(e).split()[:30])}")
                    validators[t] = False
        v = validators[t]
        if v is None:
            fatal.append(f"{orig}: type: unknown type {t!r} (no schemas/{t}.schema.yaml)")
            continue
        if v is False:
            continue
        checked += 1
        for err in sorted(v.iter_errors(data), key=lambda e: list(map(str, e.absolute_path))):
            field = "/".join(map(str, err.absolute_path)) or "(top level)"
            report(orig, field, err.message)

    for line in violations + fatal:
        print(line)
    print(f"artifact-check: {checked} checked, {skipped} skipped, {len(violations)} violations"
          + (f", {len(fatal)} errors" if fatal else ""))
    if fatal:
        return 2
    return 1 if violations else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
