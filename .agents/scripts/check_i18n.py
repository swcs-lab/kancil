#!/usr/bin/env python3
"""Verify every static language("...") key in web/src/ exists in all locale JSON files."""

import glob
import json
import re
import sys

KEYS: set[str] = set()
PATTERN = re.compile(r"""language\(\s*['"]([a-zA-Z0-9_.-]+)['"](?:\s*,|\s*\))""")

for path in glob.glob("web/src/**/*", recursive=True):
    if path.endswith((".vue", ".ts", ".tsx", ".js")) and not path.endswith(".d.ts"):
        with open(path, "r", encoding="utf-8") as fh:
            for match in PATTERN.finditer(fh.read()):
                KEYS.add(match.group(1))


def has_key(data: dict, dotted_key: str) -> bool:
    cur: object = data
    for part in dotted_key.split("."):
        if not isinstance(cur, dict) or part not in cur:
            return False
        cur = cur[part]
    return isinstance(cur, str) and len(cur.strip()) > 0


errors = 0
for locale_file in sorted(glob.glob("web/src/languages/locales/*.json")):
    with open(locale_file, "r", encoding="utf-8") as fh:
        locale_data = json.load(fh)
    missing = sorted(k for k in KEYS if not has_key(locale_data, k))
    if missing:
        errors += 1
        print(f"ERROR: {locale_file} is missing {len(missing)} i18n key(s): {missing}", file=sys.stderr)

if errors > 0:
    sys.exit(1)

print(f"All {len(KEYS)} language() keys are covered across all locale JSON files.")
