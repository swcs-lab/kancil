<!-- SCOPE: [appN, app-mobile-internal] -->
# Internationalization (i18n) Synchronization Rule (i18n-sync.md)

This rule establishes synchronization and localization standards for all language files in `vue-go`.

---

## 🌐 1. Sinkronisasi Tiga Elemen Bahasa (Triple Synchronization)

Setiap kali menambahkan atau memperbarui kunci bahasa (`language("lang_key")` atau teks terjemahan), Agent **WAJIB** mengeksekusi 3 langkah sinkronisasi:

1. **Sinkronisasi File Terjemahan**:
   Pastikan setiap kunci terdaftar secara identik di seluruh file bahasa:
   - [`web/src/languages/locales/en.json`](./web/src/languages/locales/en.json) (English)
   - [`web/src/languages/locales/id.json`](./web/src/languages/locales/id.json) (Indonesian)
   - [`web/src/languages/locales/zh.json`](./web/src/languages/locales/zh.json) (Chinese)
   - [`web/src/languages/locales/ja.json`](./web/src/languages/locales/ja.json) (Japanese)
   - [`web/src/languages/locales/ar.json`](./web/src/languages/locales/ar.json) (Arabic)
   - [`web/src/languages/locales/ru.json`](./web/src/languages/locales/ru.json) (Russian)
   - Seluruh JSON wajib di-import di [`web/src/languages/index.ts`](./web/src/languages/index.ts) agar ikut ter-compile ke bundle (dilarang ditaruh di `web/public/`).
2. **Unlimited Nested Grouping**:
   - Kelompokkan elemen UI yang bisa lebih dari satu (seperti `button`, `message`, `error`, `label`, `placeholder`, `step`) ke dalam nested object JSON, misalnya `onboarding.button.finish`, `onboarding.activation.button.trial`, `onboarding.activation.code.label` — **dilarang** memakai suffix datar seperti `finish_button` atau `trial_button`.
3. **Tipe TypeScript Generik**:
   [`web/src/types/language.ts`](./web/src/types/language.ts) menggunakan tipe generik `Record<string, unknown>` sehingga penambahan key nested JSON baru di `locales/*.json` langsung terkompilasi tanpa perlu duplikasi interface manual.

---

## 🇮🇩 2. Standar Ketat Bahasa Indonesia (Strict Indonesian Translations)

- Terjemahan pada `id.json` **WAJIB menggunakan Bahasa Indonesia yang baku dan tepat**.
- **Dilarang mencampuradukkan istilah Bahasa Inggris ke dalam terjemahan Bahasa Indonesia** (contoh: gunakan *"Tambah Data"* bukan *"Add Data"*, gunakan *"Daftar Pembelian"* bukan *"Purchase List"*, gunakan *"Hapus"* bukan *"Delete"*).

---

## 🔄 3. Pure Frontend i18n & Backend Chain-Key Rule

1. **Zero Backend UI Prose / Zero Embedded `*_i18n` Maps**:
   - The Go backend (`server/`) and static data catalogs (`web/public/*.json`) **MUST NOT** return hardcoded human-readable sentences (e.g., `"Connection OK (2062 ms)"`) or embed multi-language maps (`notes_i18n: { en, id, ... }`).
   - Backend endpoints **MUST** return only structured state/metrics (e.g., `connected: true`, `latency_ms: 2062`, `reply: "OK"`) or an **i18n chain key** (e.g., `"notes_key": "embedding.models.all_minilm_l6_v2.notes"`, `"error_key": "onboarding.provider.error.auth_failed"`).
2. **Frontend Resolution (`language(key, params)`)**:
   - The Vue frontend resolves every chain key and formats metrics cleanly via `useLanguageStore().language(key, params)` against compiled `web/src/languages/locales/*.json`.
3. **Debounce Auto-Detection**:
   - Debounce endpoints return `{ "available": boolean }` only, resolved by the frontend as `debounce_${data.available}_${field.debounce}`.
