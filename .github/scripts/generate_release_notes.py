#!/usr/bin/env python3
"""Generate release notes for GUI.for.SingBox.

The release workflow passes build results and release metadata through
environment variables. Git history is read from the checked-out tag, so the
workflow must check out the repository with full history.
"""

from __future__ import annotations

import argparse
import os
import re
import subprocess
import sys
from collections import OrderedDict
from pathlib import Path

CATEGORIES = OrderedDict(
    [
        ("feat", ("🚀", "新功能")),
        ("fix", ("🐛", "问题修复")),
        ("perf", ("⚡", "性能优化")),
        ("refactor", ("♻️", "重构")),
        ("docs", ("📝", "文档")),
        ("build", ("📦", "构建与打包")),
        ("ci", ("🤖", "CI 与自动化")),
        ("test", ("✅", "测试")),
        ("style", ("🎨", "代码风格")),
        ("chore", ("🧹", "维护工作")),
    ]
)
OTHER = ("🔧", "其他变更")

CONVENTIONAL_RE = re.compile(
    r"^(?P<type>[A-Za-z][A-Za-z0-9_-]*)(?:\((?P<scope>[^)]+)\))?"
    r"(?P<breaking>!)?:\s+(?P<subject>.+)$"
)
CO_AUTHOR_RE = re.compile(
    r"^Co-authored-by:\s*(?P<name>.+?)\s*<(?P<email>[^>]+)>\s*$",
    re.IGNORECASE | re.MULTILINE,
)
NOREPLY_RE = re.compile(
    r"^(?:\d+\+)?(?P<username>[A-Za-z0-9](?:[A-Za-z0-9-]{0,38}))"
    r"@users\.noreply\.github\.com$",
    re.IGNORECASE,
)
BOT_RE = re.compile(r"(?:\[bot\]$|^(?:github-actions|dependabot|renovate)$)", re.IGNORECASE)

STATUS_LABELS = {
    "success": "✅ 成功",
    "failure": "❌ 失败",
    "cancelled": "⚠️ 已取消",
    "abandoned": "⚠️ 已放弃（runner 不可用）",
    "skipped": "⏭️ 已跳过",
    "timed_out": "⏱️ 已超时",
    "startup_failure": "❌ 启动失败",
    "unknown": "❔ 未知",
}
PLATFORM_ORDER = ("Linux", "Windows", "macOS", "Other")


def git(*args: str) -> str:
    result = subprocess.run(
        ["git", *args],
        check=True,
        text=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    return result.stdout


def previous_tag(version: str) -> str | None:
    explicit = os.environ.get("PREVIOUS_TAG", "").strip()
    if explicit:
        return explicit

    try:
        return git(
            "describe",
            "--tags",
            "--abbrev=0",
            "--match",
            "v*",
            "--exclude",
            version,
            "HEAD^",
        ).strip()
    except subprocess.CalledProcessError:
        return None


def parse_commits(rev_range: str) -> list[dict[str, object]]:
    # Use control characters as separators so commit bodies can contain
    # arbitrary text without breaking parsing.
    raw = git(
        "log",
        "--no-merges",
        "--format=%H%x1f%h%x1f%an%x1f%ae%x1f%s%x1f%b%x1e",
        rev_range,
    )
    commits: list[dict[str, object]] = []

    for record in raw.split("\x1e"):
        record = record.strip("\n")
        if not record:
            continue
        fields = record.split("\x1f", 5)
        if len(fields) != 6:
            continue

        full_hash, short_hash, author, email, subject, body = fields
        match = CONVENTIONAL_RE.match(subject)
        if match:
            commit_type = match.group("type").lower()
            scope = match.group("scope") or ""
            description = match.group("subject").strip()
            breaking = bool(match.group("breaking"))
        else:
            commit_type = "other"
            scope = ""
            description = subject.strip()
            breaking = False

        breaking_notes = [
            line.strip()
            for line in body.splitlines()
            if re.match(r"^BREAKING[ -]CHANGE:\s*", line, re.IGNORECASE)
        ]
        if breaking_notes:
            breaking = True

        commits.append(
            {
                "hash": full_hash,
                "short": short_hash,
                "author": author,
                "email": email,
                "subject": description,
                "scope": scope,
                "type": commit_type,
                "breaking": breaking,
                "breaking_notes": breaking_notes,
                "body": body,
                "category": commit_type if commit_type in CATEGORIES else "other",
            }
        )

    return commits


def github_username(name: str, email: str) -> str | None:
    match = NOREPLY_RE.match(email.strip())
    if match:
        return match.group("username")
    return None


def contributor_label(name: str, email: str) -> str:
    username = github_username(name, email)
    if username:
        return f"[@{username}](https://github.com/{username})"
    return name.strip() or email.strip()


def collect_contributors(commits: list[dict[str, object]]) -> list[str]:
    contributors: dict[str, str] = {}
    for commit in commits:
        people = [(str(commit["author"]), str(commit["email"]))]
        for match in CO_AUTHOR_RE.finditer(str(commit["body"])):
            people.append((match.group("name"), match.group("email")))

        for name, email in people:
            username = github_username(name, email)
            if BOT_RE.search(name) or BOT_RE.search(username or ""):
                continue
            key = (username or email).lower()
            contributors[key] = contributor_label(name, email)

    return sorted(contributors.values(), key=str.lower)


def format_size(size: int) -> str:
    value = float(size)
    for unit in ("B", "KiB", "MiB", "GiB"):
        if value < 1024 or unit == "GiB":
            return f"{value:.1f} {unit}" if unit != "B" else f"{int(value)} B"
        value /= 1024
    return f"{size} B"


def classify_asset(name: str) -> str:
    lowered = name.lower()
    if "darwin" in lowered or "macos" in lowered:
        return "macOS"
    if "windows" in lowered:
        return "Windows"
    if "linux" in lowered or lowered.endswith((".deb", ".rpm", ".pkg.tar.zst")):
        return "Linux"
    return "Other"


def collect_assets(assets_dir: Path) -> dict[str, list[tuple[str, int]]]:
    assets: dict[str, list[tuple[str, int]]] = {platform: [] for platform in PLATFORM_ORDER}
    if not assets_dir.is_dir():
        return assets

    for path in sorted(assets_dir.rglob("*")):
        if path.is_file():
            assets[classify_asset(path.name)].append((path.name, path.stat().st_size))
    return assets


def render_commit(commit: dict[str, object], repository: str) -> str:
    subject = str(commit["subject"])
    scope = str(commit["scope"])
    if scope:
        subject = f"**{scope}**: {subject}"
    url = f"https://github.com/{repository}/commit/{commit['hash']}"
    return f"- {subject} ([`{commit['short']}`]({url}))"


def build_status_table() -> list[str]:
    results = [
        ("Linux", os.environ.get("LINUX_RESULT", "unknown").lower()),
        ("Windows", os.environ.get("WINDOWS_RESULT", "unknown").lower()),
        ("macOS", os.environ.get("MACOS_RESULT", "unknown").lower()),
    ]
    lines = ["## 📦 构建状态", "", "| 平台 | 状态 |", "| --- | --- |"]
    for platform, result in results:
        lines.append(f"| {platform} | {STATUS_LABELS.get(result, STATUS_LABELS['unknown'])} |")
    return lines


def render_assets(assets: dict[str, list[tuple[str, int]]]) -> list[str]:
    lines: list[str] = []
    present = {platform for platform, files in assets.items() if files}
    missing = [platform for platform in ("Linux", "Windows", "macOS") if platform not in present]

    if missing:
        statuses = {
            "Linux": os.environ.get("LINUX_RESULT", "unknown").lower(),
            "Windows": os.environ.get("WINDOWS_RESULT", "unknown").lower(),
            "macOS": os.environ.get("MACOS_RESULT", "unknown").lower(),
        }
        details = "、".join(
            f"{platform}（{STATUS_LABELS.get(statuses[platform], STATUS_LABELS['unknown'])}）"
            for platform in missing
        )
        lines.extend(
            [
                "> [!NOTE]",
                f"> 本次发布缺少以下平台的构建产物：{details}。其余平台产物仍可正常下载使用。",
                "",
            ]
        )

    if present:
        lines.extend(
            [
                "## 📥 发布产物",
                "",
                "| 平台 | 文件 | 大小 |",
                "| --- | --- | --- |",
            ]
        )
        for platform in PLATFORM_ORDER:
            for name, size in assets[platform]:
                safe_name = name.replace("|", "\\|")
                lines.append(f"| {platform} | `{safe_name}` | {format_size(size)} |")
        lines.append("")

    return lines


def render_notes(args: argparse.Namespace) -> str:
    version = args.version or os.environ.get("GITHUB_REF_NAME", "unknown")
    repository = args.repository or os.environ.get(
        "GITHUB_REPOSITORY", "Bubble-droid/GUI.for.SingBox"
    )
    prerelease = os.environ.get("IS_PRERELEASE", "").lower() == "true"

    previous = previous_tag(version)
    rev_range = f"{previous}..HEAD" if previous else "HEAD"
    all_commits = parse_commits(rev_range)
    total_commits = len(all_commits)
    commits = all_commits[: args.max_commits] if args.max_commits > 0 else all_commits

    lines: list[str] = [f"# GUI.for.SingBox {version}", ""]

    if prerelease:
        lines.extend(
            [
                "> [!WARNING]",
                "> 这是一个预发布版本，可能包含不稳定或未经充分审计的改动，请自行评估风险。",
                "",
            ]
        )

    lines.extend(
        [
            "> [!IMPORTANT]",
            "> 这是社区 fork，请只在 "
            f"[Bubble-droid/GUI.for.SingBox/issues](https://github.com/{repository}/issues) "
            "反馈问题，不要提交到上游仓库。",
            "",
            "## 📌 发布信息",
            "",
            "| 项目 | 内容 |",
            "| --- | --- |",
            f"| 版本 | `{version}` |",
            f"| 类型 | {'预发布（Pre-release）' if prerelease else '正式版（Stable）'} |",
            f"| 提交数 | {total_commits} |",
        ]
    )

    if len(commits) < total_commits:
        lines.append(f"| 说明 | 以下仅列出最近 {len(commits)} 个提交 |")

    if previous:
        lines.append(
            f"| 对比基线 | [`{previous}`](https://github.com/{repository}/tree/{previous}) |"
        )
        lines.append(
            f"| 完整变更 | [查看 {previous}...{version}]"
            f"(https://github.com/{repository}/compare/{previous}...{version}) |"
        )
    else:
        lines.append(
            f"| 完整变更 | [查看提交历史](https://github.com/{repository}/commits/{version}) |"
        )
    lines.append("")

    lines.extend(build_status_table())
    lines.append("")

    breaking = [commit for commit in commits if commit["breaking"]]
    if breaking:
        lines.extend(["## 💥 破坏性变更", ""])
        for commit in breaking:
            lines.append(render_commit(commit, repository))
            for note in commit["breaking_notes"]:
                lines.append(f"  - {re.sub(r'^BREAKING[ -]CHANGE:\s*', '', str(note), flags=re.IGNORECASE)}")
        lines.append("")

    for category, (emoji, title) in CATEGORIES.items():
        items = [commit for commit in commits if commit["category"] == category]
        if not items:
            continue
        lines.extend([f"## {emoji} {title}", ""])
        lines.extend(render_commit(commit, repository) for commit in items)
        lines.append("")

    other = [commit for commit in commits if commit["category"] == "other"]
    if other:
        emoji, title = OTHER
        lines.extend([f"## {emoji} {title}", ""])
        lines.extend(render_commit(commit, repository) for commit in other)
        lines.append("")

    contributors = collect_contributors(commits)
    if contributors:
        lines.extend(["## 👥 贡献者", ""])
        lines.extend(f"- {contributor}" for contributor in contributors)
        lines.append("")

    assets = collect_assets(Path(args.assets_dir))
    lines.extend(render_assets(assets))

    return "\n".join(lines).rstrip() + "\n"


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--version",
        default=os.environ.get("RELEASE_VERSION") or os.environ.get("GITHUB_REF_NAME", ""),
        help="Release version/tag, for example v2.0.0-alpha.3",
    )
    parser.add_argument(
        "--repository",
        default=os.environ.get("GITHUB_REPOSITORY", "Bubble-droid/GUI.for.SingBox"),
        help="GitHub repository in owner/name form",
    )
    parser.add_argument(
        "--assets-dir",
        default="release-assets",
        help="Directory containing the downloaded release assets",
    )
    parser.add_argument(
        "--max-commits",
        type=int,
        default=150,
        help="Maximum number of commits to list (0 to list all)",
    )
    parser.add_argument(
        "--output",
        default="-",
        help="Output file, or - for stdout",
    )
    args = parser.parse_args()

    notes = render_notes(args)
    if args.output == "-":
        sys.stdout.write(notes)
    else:
        Path(args.output).write_text(notes, encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
