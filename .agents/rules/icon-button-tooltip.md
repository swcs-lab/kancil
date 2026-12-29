---
trigger: always_on
---

# Rule: Mandatory 1-Second Tooltip on Icon-Only Buttons

Every icon-only `<button>` anywhere in `web/src/` (any button that renders only an icon without a visible text label) **MUST** define a descriptive localized `:title` / `title` attribute (e.g., `:title="language('common.action.delete')"`).

- Do NOT rely on `aria-label` alone, because `TooltipOverlay.vue` reads `title` / `data-tooltip` to render the standardized 1-second hover tooltip across the UI.
- Exception: interactive switch controls should also pass `:title` (supported by `DynamicSwitch`).
