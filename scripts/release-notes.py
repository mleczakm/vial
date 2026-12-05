#!/usr/bin/env python3
"""Generate GitHub release notes for a Vial release from VIAL.md.

Lists only what is new since the previous tag: the upstream PRs added to VIAL.md
since then, and the upstream issues those PRs solve. The cumulative lists stay in
VIAL.md, so nothing is repeated from release to release.

usage: scripts/release-notes.py VERSION [--since TAG] [--extra FILE]
"""
import argparse, re, subprocess, sys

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


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("version")
    ap.add_argument("--since")
    ap.add_argument("--extra")
    a = ap.parse_args()
    since = a.since or previous_tag(a.version)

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

    extra = open(a.extra).read().strip() if a.extra else ""
    out = [
        f"Vial is a fork of [Beszel]({U}). Migration is 1:1: swap the image or binary and keep your data, volumes and environment ([details]({V}#migrating-from-beszel)).",
        "",
        f"## New in {a.version}",
        "",
    ]
    if lines:
        out += [f"Upstream pull requests added since {since or 'the start'} ({len(lines)}), with the upstream issues they solve ({len(solved)}):", ""] + lines + [""]
    if extra:
        out += [extra, ""]
    out += [f"Everything ported so far and every upstream issue solved: [VIAL.md]({V}/blob/main/VIAL.md). Docs: https://mleczakm.github.io/vial/", ""]
    sys.stdout.write("\n".join(out))


main()
