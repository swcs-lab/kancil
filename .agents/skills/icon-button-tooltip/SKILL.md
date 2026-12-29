---
name: icon-button-tooltip
description: Standard requiring every icon-only button without a visible text label in Kancil UI to define a localized :title attribute so TooltipOverlay renders a 1-second hover tooltip.
---

# Mandatory 1-Second Icon Button Tooltip Skill

## Rule
Any `<button>` in `web/src/` that contains only an icon (no visible text label) **MUST** declare a descriptive localized `:title` attribute (or `title` on wrapper components like `DynamicSwitch`) in addition to `:aria-label` when appropriate.

## How It Works
- `web/src/components/common/TooltipOverlay.vue` is mounted globally in `App.vue` and listens for `mouseover` events on elements with `title` / `data-tooltip`.
- After a `1000ms` (1-second) hover delay, it renders a floating dark tooltip near the button cleanly via `<Teleport to="body">`.
- If an icon-only button has only `:aria-label` without `:title`, users hovering it will never see the 1-second tooltip.

## Checklist
1. Never ship an icon-only `<button>` without `:title="language(...)"` (or `title`).
2. Whenever adding edit, delete, close, test, refresh, zoom, reorder, copy, or sidebar toggle icon buttons, bind `:title` using `language(...)`.
3. Verify across `web/src/**/*.vue` that zero icon-only `<button>` elements lack `title` / `:title`.
