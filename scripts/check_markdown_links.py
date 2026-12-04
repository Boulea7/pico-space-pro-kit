#!/usr/bin/env python3
"""Local Markdown link gate (Python fallback for `spacepro docs check-links`).

This is the exact rule set previously embedded in .github/workflows/ci.yml:
scan README.md, docs/*.md (non-recursive) and skills/**/*.md, skip links inside
code fences and inline code spans, ignore external/mailto/pure-anchor targets,
and resolve every relative link against the linking file's directory.

The Go command `spacepro docs check-links` is the primary gate and adds
GitHub-style anchor and code-fence pairing checks. This script remains as the
dependency-free fallback when no built `spacepro` binary is available.
"""

from __future__ import annotations

import re
import sys
from pathlib import Path
from urllib.parse import unquote


def main() -> int:
    root = Path(sys.argv[1]).resolve() if len(sys.argv) > 1 else Path(".").resolve()
    md_files = [root / "README.md"]
    md_files += sorted((root / "docs").glob("*.md"))
    md_files += sorted((root / "skills").rglob("*.md"))

    link_re = re.compile(r"\[[^\]]*\]\(([^)]+)\)")
    code_fence_re = re.compile(r"^\s*(`{3,}|~{3,})")

    errors: list[str] = []
    checked = 0

    for md in md_files:
        if not md.exists():
            continue
        in_fence = False
        fence_marker = ""
        for lineno, line in enumerate(md.read_text(encoding="utf-8").splitlines(), 1):
            m = code_fence_re.match(line)
            if m:
                marker = m.group(1)[0]
                if not in_fence:
                    in_fence = True
                    fence_marker = marker
                elif marker == fence_marker:
                    in_fence = False
                continue
            if in_fence:
                continue
            # Strip inline code spans so code examples aren't misparsed as links.
            cleaned = re.sub(r"`[^`]*`", "", line)
            for match in link_re.finditer(cleaned):
                raw = match.group(1).strip().split()[0]
                if not raw or raw.startswith(("http://", "https://", "mailto:", "#")):
                    continue
                path_part = unquote(raw.split("#", 1)[0].split("?", 1)[0])
                if not path_part:
                    continue
                checked += 1
                target = (md.parent / path_part).resolve()
                if not target.exists():
                    rel = md.relative_to(root)
                    errors.append(f"{rel}:{lineno} -> broken link: {raw}")

    print(f"Checked {checked} local Markdown links across {len(md_files)} files.")
    if errors:
        for e in errors:
            print(f"[LINK ERROR] {e}", file=sys.stderr)
        return 1
    print("All local Markdown links resolved cleanly.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
