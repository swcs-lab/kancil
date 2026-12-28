---
name: i18n-json
description: Standard for authoring and syncing unlimited nested JSON i18n locales in web/src/languages/locales/*.json (compiled into bundle, zero public/ JSON) and English-only code identifiers.
---

# i18n JSON & Naming Standard

## 1. Code vs UI Language Separation
- **Code Identifiers**: All variables, functions, database tables, columns, and API JSON keys MUST be in **English**.
- **Web UI Text**: All labels, headings, buttons, placeholders, and validation messages MUST use `useLanguageStore().language("dot.nested.path")`.

## 2. Compiled JSON Locales (`web/src/languages/locales/*.json`)
- All 6 locale files (`en.json`, `id.json`, `zh.json`, `ja.json`, `ar.json`, `ru.json`) MUST be imported in `web/src/languages/index.ts` so Vite compiles them into the bundle and Go embeds them via `//go:embed all:web/dist`.
- **Never** place locale JSON files in `web/public/`.

## 3. Unlimited Nested Grouping Rule
- Group pluralizable or multi-item UI elements (`button`, `step`, `code`, `message`, `error`, `features`, etc.) into nested objects rather than flat suffixes.
- **Correct**:
  - `onboarding.button.finish`
  - `onboarding.activation.button.trial`
  - `onboarding.activation.code.label`
  - `onboarding.activation.code.placeholder`
  - `onboarding.activation.error.code_required`
- **Wrong**:
  - `onboarding.finish_button`
  - `onboarding.activation.trial_button`
  - `onboarding.activation.code_label`

## 4. Verification Checklist
1. Every key exists identically across all 6 JSON files (`en`, `id`, `zh`, `ja`, `ar`, `ru`).
2. Run `./.agents/scripts/verify.sh` to confirm `oxlint`, `eslint`, `vue-tsc`, and `vite build` pass.
