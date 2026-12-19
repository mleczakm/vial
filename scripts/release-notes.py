#!/usr/bin/env python3
"""Generate GitHub release notes for Vial.

The tag workflow uses --from-changelog to publish the reviewed entry, including
fork-only changes and upgrade instructions. For an upstream review, use --since
to list the PRs added to VIAL.md since a previous tag and the issues they solve.

usage: scripts/release-notes.py VERSION [--from-changelog | --since TAG] [--extra FILE]
"""
import argparse, re, subprocess, sys
from pathlib import Path

U = "https://github.com/henrygd/beszel"
V = "https://github.com/mleczakm/vial"


def vial_md(ref):
    if ref is None:
        return open("VIAL.md").read()
    r = subprocess.run(["git", "show", f"{ref}:VIAL.md"], capture_output=True, text=True)
    return r.stdout if r.returncode == 0 else ""


def section(md, start, end):
    if start not in md:
        return ""
    s = md.split(start, 1)[1]
    return s.split(end, 1)[0] if end in s else s


def pr_rows(md):
    """{first PR number: (all PR numbers, title, author)}, in file order, one entry per row."""
    out = {}
    for line in section(md, "## Merged upstream pull requests", "\n## ").splitlines():
        if not line.startswith("| [henrygd"):
            continue
        c = [x.strip() for x in line.strip("|").split("|")]
        nums = list(dict.fromkeys(int(n) for n in re.findall(r"/pull/(\d+)", c[0])))
        if nums and nums[0] not in out:
            out[nums[0]] = (nums, c[1], c[2] if len(c) > 2 else "")
    return out


def issue_map(md):
    """{PR number: [(issue number, title)]} from the 'Fixed upstream issues' table."""
    out = {}
    for line in section(md, "## Fixed upstream issues", "\n## ").splitlines():
        m = re.match(r"\| \[henrygd/beszel#(\d+)\]\([^)]*\) \| (.*?) \| (.*) \|$", line)
        if not m:
            continue
        for p in dict.fromkeys(re.findall(r"/pull/(\d+)", m.group(3))):
            out.setdefault(int(p), []).append((int(m.group(1)), m.group(2)))
    return out


def previous_tag(version):
    tags = subprocess.run(["git", "tag", "--list", "v*", "--sort=-v:refname"], capture_output=True, text=True).stdout.split()
    def key(t):
        return tuple(int(x) for x in re.findall(r"\d+", t)[:3])
    cur = tuple(int(x) for x in re.findall(r"\d+", version)[:3])
    older = [t for t in tags if key(t) < cur and "-" not in t]
    return older[0] if older else None


def changelog_notes(version):
    md = Path("supplemental/CHANGELOG.md").read_text(encoding="utf-8")
    heading = f"## Vial {version}"
    entries = []
    for section in re.split(r"(?m)(?=^##[ \t]+)", md):
        title, _, body = section.partition("\n")
        if title.rstrip() == heading:
            entries.append(body.strip())
    if len(entries) != 1 or not entries[0]:
        sys.exit(f"Expected one non-empty '{heading}' section in supplemental/CHANGELOG.md")
    return entries[0]


def upstream_notes(since):
    now = vial_md(None)
    rows, issues = pr_rows(now), issue_map(now)
    before = {p for nums, _, _ in pr_rows(vial_md(since)).values() for p in nums} if since else set()

    lines, solved = [], {}
    for first, (nums, title, author) in rows.items():
        if before.issuperset(nums):
            continue
        s = f"- {', '.join(f'[#{n}]({U}/pull/{n})' for n in nums)}: {title} ({author})"
        its = {}
        for n in nums:
            for i, t in issues.get(n, []):
                its.setdefault(i, t)
        if its:
            s += " — solves " + ", ".join(f"[#{i}]({U}/issues/{i})" for i in sorted(its))
        lines.append(s)
        solved.update(its)

    if not lines:
        return ""
    summary = f"Upstream pull requests added since {since or 'the start'} ({len(lines)}), with the upstream issues they solve ({len(solved)}):"
    return "\n".join([summary, "", *lines])


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("version")
    source = ap.add_mutually_exclusive_group()
    source.add_argument("--since")
    source.add_argument("--from-changelog", action="store_true")
    ap.add_argument("--extra")
    a = ap.parse_args()
    notes = changelog_notes(a.version) if a.from_changelog else upstream_notes(a.since or previous_tag(a.version))
    extra = Path(a.extra).read_text(encoding="utf-8").strip() if a.extra else ""
    out = [
        f"Vial is a fork of [Beszel]({U}). [Migrate from Beszel]({V}#migrating-from-beszel) by replacing the image or binary and keeping your data, volumes and environment.",
        "",
        f"## New in {a.version}",
        "",
    ]
    if notes:
        out += [notes, ""]
    if extra:
        out += [extra, ""]
    out += [f"[All upstream changes and fixes]({V}/blob/main/VIAL.md) · [Documentation](https://mleczakm.github.io/vial/)", ""]
    sys.stdout.write("\n".join(out))


if __name__ == "__main__":
    main()
