# /// script
# requires-python = ">=3.12"
# dependencies = ["pyyaml==6.0.2"]
# ///
"""One-off artifact migration (standards/artifacts.md). Run by
scripts/artifact-migrate.sh in a pinned uv container; it never reads the host.

Usage: artifact_migrate.py INDEX OUT_DIR
  INDEX: tab-separated, one file per line:
    <snapshot path> <TAB> <original path> <TAB> <role> <TAB> <arg> <TAB> <created>
  role: manifest (arg: the item's dir name) | work (arg: OWNER/REPO#N) |
        prompt | report (arg: unused).
  Every changed file is written to OUT_DIR/<snapshot name>; the wrapper copies
  it back. Nothing is written when any file can't be mapped (exit 1).

Manifests: add `type: manifest` and `schema_version: 1`; add `claimed_at: null`
when missing; rewrite bare numbers in `blocked_by` as OWNER/REPO#N (the
manifest's own repo); double-quote a scalar whose line is not valid YAML
(a ': ' inside the value); add `closed_as: completed` to a `done` manifest
that has no `closed_as` (#64). Lines that parse are left as written, comments too.
Prose: prepend type, schema_version, work_item (or phase) and created. A file
that already has frontmatter with a `type` is left alone (idempotent).
"""
import json
import re
import sys
from pathlib import Path

import yaml


class Loader(yaml.SafeLoader):
    pass


Loader.yaml_implicit_resolvers = {
    k: [(t, rx) for t, rx in v if t != "tag:yaml.org,2002:timestamp"]
    for k, v in yaml.SafeLoader.yaml_implicit_resolvers.items()
}

BY_NAME = [
    (re.compile(r"^context\.md$"), "context-packet"),
    (re.compile(r"^spec\.md$"), "spec"),
    (re.compile(r"^review(-[0-9]+)?\.md$"), "review"),  # review-N: one file per review attempt
    (re.compile(r"^verify\.md$"), "verify-report"),
    (re.compile(r"^prompt-.+\.md$"), "compiled-prompt"),
    (re.compile(r"^gate-decision.*\.md$"), "escalation"),
]
SCALAR = re.compile(r"^(\s*(?:- )?)([a-z_]+): (.+)$")


def split_fm(text):
    lines = text.split("\n")
    if lines[0] != "---":
        return None, lines
    for i in range(1, len(lines)):
        if lines[i] == "---":
            return lines[1:i], lines[i:]
    return None, lines


def has_type(text):
    fm, _ = split_fm(text)
    if fm is None:
        return False
    try:
        d = yaml.load("\n".join(fm), Loader=Loader)  # noqa: S506
    except yaml.YAMLError:
        return any(l.startswith("type:") for l in fm)
    return isinstance(d, dict) and "type" in d


def migrate_manifest(text, orig):
    fm, rest = split_fm(text)
    if fm is None:
        raise ValueError(f"{orig}: a manifest without frontmatter")
    keys = {m.group(1) for l in fm if (m := re.match(r"^([a-z_]+):", l))}
    out = []
    if "type" not in keys:
        out += ["type: manifest", "schema_version: 1"]
    repo = next((l.split(":", 1)[1].split("#")[0].strip() for l in fm if l.startswith("repo:")), "")
    for line in fm:
        m = re.match(r"^blocked_by: \[(.*)\](\s*#.*)?$", line)
        if m and repo:
            items = [x.strip() for x in m.group(1).split(",") if x.strip()]
            items = [f"{repo}#{x}" if x.isdigit() else x for x in items]
            line = f"blocked_by: [{', '.join(items)}]" + (m.group(2) or "")
        else:
            s = SCALAR.match(line)
            if s and s.group(3)[0] not in "\"'[{|>":
                try:
                    yaml.load(f"{s.group(2)}: {s.group(3)}", Loader=Loader)  # noqa: S506
                except yaml.YAMLError:
                    line = f"{s.group(1)}{s.group(2)}: {json.dumps(s.group(3), ensure_ascii=False)}"
        out.append(line)
        if line.startswith("owner:") and "claimed_at" not in keys:
            out.append("claimed_at: null")
            keys.add("claimed_at")
    if "claimed_at" not in keys:
        out.append("claimed_at: null")
    stage = next((l.split(":", 1)[1].split("#")[0].strip() for l in fm if l.startswith("stage:")), "")
    if stage == "done" and "closed_as" not in keys:
        at = next((i + 1 for i, l in enumerate(out) if l.startswith("stage:")), len(out))
        out.insert(at, "closed_as: completed")
    try:
        yaml.load("\n".join(out), Loader=Loader)  # noqa: S506
    except yaml.YAMLError as e:
        raise ValueError(f"{orig}: frontmatter still not YAML after migration: {' '.join(str(e).split())}")
    return "\n".join(["---"] + out + rest)


def prose_block(t, ident_key, ident, created):
    return f"---\ntype: {t}\nschema_version: 1\n{ident_key}: {json.dumps(ident, ensure_ascii=False) if ident_key == 'phase' else ident}\ncreated: {created}\n---\n\n"


def main(argv):
    if len(argv) != 3:
        print(__doc__, file=sys.stderr)
        return 2
    index, out_dir = Path(argv[1]), Path(argv[2])
    plan, errors = [], []
    for row in index.read_text(encoding="utf-8").splitlines():
        if not row:
            continue
        snap, orig, role, arg, created = row.split("\t")
        text = Path(snap).read_text(encoding="utf-8")
        name = Path(orig).name
        try:
            if role == "manifest":
                new = migrate_manifest(text, orig)
            elif has_type(text):
                new = text
            elif text.startswith("---\n") and split_fm(text)[0] is not None:
                raise ValueError(f"{orig}: frontmatter without a type; fix it by hand")
            elif role == "work" and not arg:
                raise ValueError(f"{orig}: its work directory has no manifest (or the manifest has no repo)")
            elif role == "work":
                t = next((t for rx, t in BY_NAME if rx.match(name)), None)
                if t is None:
                    raise ValueError(f"{orig}: no artifact type for this file name")
                new = prose_block(t, "work_item", arg, created) + text
            elif role == "prompt":
                new = prose_block("compiled-prompt", "phase", name[:-3].split(" — ")[0], created) + text
            elif role == "report":
                m = re.search(r"(Phase [^—]+?)\s+—", name)
                new = prose_block("report", "phase", m.group(1) if m else name[:-3], created) + text
            else:
                raise ValueError(f"{orig}: unknown role {role}")
        except ValueError as e:
            errors.append(str(e))
            continue
        if new != text:
            plan.append((snap, orig, new))
    if errors:
        for e in errors:
            print(e)
        print(f"artifact-migrate: {len(errors)} files could not be migrated; nothing written")
        return 1
    for snap, orig, new in plan:
        (out_dir / Path(snap).name).write_text(new, encoding="utf-8")
        print(f"migrated: {orig}")
    print(f"artifact-migrate: {len(plan)} files changed")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
