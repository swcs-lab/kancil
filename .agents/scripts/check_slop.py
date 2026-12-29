#!/usr/bin/env python3
"""Detect common AI-design slop patterns and visual quality defects in web/src/."""

import glob
import re
import sys

RULES = [
    (
        "background_grid_slop",
        re.compile(r"bg-\[radial-gradient\([^\]]*1px|background-size:\s*24px\s*24px"),
        "Dot-grid / blueprint-grid background slop detected (antislop-ui: Background Grid).",
    ),
    (
        "blurred_hero_orb",
        re.compile(r"\bblur-(?:xl|2xl|3xl)\b"),
        "Blurred ambient orb detected (antislop-ui: R-01/R-13 forbid decorative blur orbs).",
    ),
    (
        "generic_gradient_slop",
        re.compile(r"\bbg-gradient-to-(?:br|tr|r|b)\b[^\n]*(?:from-slate-900|from-purple|from-indigo|via-purple|to-pink)"),
        "Generic decorative gradient detected (antislop-ui: Generic Gradient).",
    ),
    (
        "glassmorphism_blur",
        re.compile(r"\bbackdrop-blur-(?:xs|sm|md|lg|xl)\b"),
        "Excessive glassmorphism/backdrop-blur detected (antislop-ui: R-10).",
    ),
    (
        "decorative_eyebrow_pill",
        re.compile(r"rounded-full[^\n]*(?:tracking-wider[^\n]*uppercase|uppercase[^\n]*tracking-wider)"),
        "Decorative uppercase eyebrow pill detected above heading (antislop-ui: Decorative Eyebrow Pills).",
    ),
    (
        "decorative_header_icon_box",
        re.compile(r"flex\s+size-(?:9|10)\s+shrink-0\s+items-center\s+justify-center\s+rounded-xl\s+bg-sky-50"),
        "Decorative non-interactive tinted icon box detected (antislop-ui: Decorative Header Icon Boxes).",
    ),
    (
        "neon_tinted_badge",
        re.compile(r"bg-(?:amber|emerald|rose|purple|pink|cyan|violet|fuchsia|lime|teal)-(?:400|500)/(?:10|15|20)|text-(?:amber|emerald|rose|purple|pink|cyan|violet|fuchsia|lime|teal)-300"),
        "Neon/candy-tinted micro-badge detected (antislop-ui: Neon / Candy-Tinted Micro-Badges).",
    ),
    (
        "cramped_card_padding",
        re.compile(r"rounded-2xl[^\n]*\bborder\b[^\n]*\b(?:p-[23](?:\.5)?|px-[1234]\s+py-[123](?:\.5)?)\b"),
        "Cramped padding on rounded-2xl card detected (antislop-ui: Cramped Card Padding). Use at least px-5 py-4 or p-5.",
    ),
    (
        "no_lucide_icons",
        re.compile(r"""from\s+['"]lucide-vue-next['"]"""),
        "Lucide Icons are forbidden (antislop-ui: No Lucide Icons). Use vue-icons-plus instead.",
    ),
]

errors: list[str] = []
files = sorted(
    p
    for p in glob.glob("web/src/**/*", recursive=True)
    if p.endswith((".vue", ".css", ".ts")) and not p.endswith(".d.ts")
)

has_reduced_motion = False
uses_motion = False

for path in files:
    with open(path, "r", encoding="utf-8") as fh:
        content = fh.read()
    if "prefers-reduced-motion" in content:
        has_reduced_motion = True
    if "gsap" in content or "@keyframes" in content:
        uses_motion = True

    for idx, line in enumerate(content.splitlines(), start=1):
        for rule_id, pattern, message in RULES:
            if pattern.search(line):
                errors.append(f"{path}:{idx}: [{rule_id}] {message}")

if uses_motion and not has_reduced_motion:
    errors.append("web/src/style.css: [missing_reduced_motion] Motion/GSAP used without prefers-reduced-motion guard.")

if errors:
    print("AI design slop check failed:", file=sys.stderr)
    for err in errors:
        print(f"  - {err}", file=sys.stderr)
    sys.exit(1)

print(f"Anti-slop check passed across {len(files)} frontend files.")
