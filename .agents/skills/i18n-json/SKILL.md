---
name: i18n-json
description: Standard for authoring, organizing, and scaling compact, reusable JSON i18n locales in web/src/languages/locales/*.json (compiled into bundle, zero public/ JSON) with shared common.* tokens, interpolation, RTL support, and parity checks.
---

# i18n JSON Architecture & Maintenance Skill

## 1. Core Principles
- **Code Identifiers in English**: All variables, functions, DB tables, columns, and API JSON keys MUST be in **English**.
- **Zero Hardcoded UI Copy**: Every user-facing label, heading, button, placeholder, badge, and validation error MUST destructure `const { language } = useLanguageStore()` and call `language("...")`. Never chain `useLanguageStore().language(...)` or `useLanguageStore().setLanguage(...)` directly.
- **Pure FE i18n & Backend Chain Keys**: Never put `notes_i18n` maps or localized prose in `web/public/*.json` or Go backend responses. Return only structured booleans/metrics (`connected`, `latency_ms`, `reply`) or i18n chain keys (`notes_key`, `error_key`) and resolve them on the frontend with `language(chainKey, params)`.
- **Bundle-Compiled Locales**: All locale JSON files (`en.json`, `id.json`, `zh.json`, `ja.json`, `ar.json`, `ru.json`) live in `web/src/languages/locales/` and are imported in `web/src/languages/index.ts`. **Never** place locale JSON files in `web/public/`.

---

## 2. Compact, Reusable JSON Structure

Organize every locale file into **two layers** and keep nesting **compact (max 3–4 levels deep)**:

```json
{
  "common": {
    "action": {
      "back": "Back",
      "cancel": "Cancel",
      "close": "Close",
      "confirm": "Confirm",
      "continue": "Continue",
      "delete": "Delete",
      "edit": "Edit",
      "save": "Save",
      "saving": "Saving...",
      "skip": "Skip"
    },
    "status": {
      "loading": "Loading...",
      "ready": "Ready",
      "error": "Error",
      "success": "Success"
    },
    "validation": {
      "required": "This field is required.",
      "min_length": "Must be at least {min} characters.",
      "mismatch": "Values do not match."
    }
  },
  "onboarding": {
    "step": {
      "welcome": "Welcome",
      "language": "Choose Language"
    },
    "welcome": {
      "description": "..."
    }
  },
  "chat": {
    "placeholder": "Ask Kancil anything...",
    "empty": "Start a new conversation"
  }
}
```

### When to put a key in `common` vs `<page>`
1. **`common.<group>.<key>`**: Put any word/phrase reused across 2+ pages/components (`Back`, `Skip`, `Continue`, `Save`, `Cancel`, `Delete`, `Loading...`, `Ready`, `Optional`, generic validation errors).
   - Standard groups: `action`, `status`, `label`, `validation`, `empty`.
2. **`<page>.<section>.<key>`**: Put page-specific titles, subtitles, and domain copy (`onboarding.*`, `chat.*`, `settings.*`, `auth.*`).
   - Inside `<page>`, group multi-item elements (`field.<name>.{label,placeholder}`, `button.*`, `badge.*`, `card.*`) as nested objects rather than flat suffixes (`save_button` -> `action.save`).

---

## 3. Interpolation (`{param}`)
Avoid splitting sentences or string concatenation in templates. Use named `{param}` placeholders:

- **JSON**: `"step_progress": "Step {current} of {total}"`
- **Vue/TS**: `const { language } = useLanguageStore()`
`language('common.label.step_progress', { current: 1, total: 8 })`

`const { language } = useLanguageStore()` automatically replaces `{current}` and `{total}` across all languages (including RTL).

---

## 4. RTL & Language-Specific Rules
- **RTL Languages** (`ar`, or future `he`/`fa`/`ur`):
  - Set `rtl: true` in `web/src/languages/index.ts`.
  - `languageStore` automatically sets `document.documentElement.dir = 'rtl'` and `lang`.
  - Use logical CSS utilities (`text-start`, `ms-*`, `me-*`, `ps-*`, `pe-*`) and `rtl:rotate-180` on directional arrows.
- **Indonesian (`id.json`)**: Use formal, natural Indonesian (*Bahasa Indonesia baku*). Do not mix English words like *"Add"*, *"Delete"*, or *"Save"* when Indonesian equivalents exist (*"Tambah"*, *"Hapus"*, *"Simpan"*).

---

## 5. How to Add a New Language (e.g. `fr` / French)
1. Add the enum entry in `web/src/types/world.ts` (`FR = 'fr'`).
2. Copy `web/src/languages/locales/en.json` to `web/src/languages/locales/fr.json` and translate every value (preserving all keys and `{param}` placeholders).
3. Add the SVG flag under `web/src/assets/flags/` and register the language entry in `web/src/languages/index.ts` (set `rtl: true` if applicable).
4. Run `python3 .agents/scripts/check_i18n.py` to confirm 100% key parity.

---

## 6. Verification Checklist
1. Every `language("...")` call in `web/src/` exists in **all** `web/src/languages/locales/*.json` files.
2. Shared buttons/statuses use `common.*` instead of duplicating across pages.
3. Run `./.agents/scripts/verify.sh` (executes `check_i18n.py`, `check_slop.py`, `oxlint`, `eslint`, `vue-tsc`, and `vite build`).
