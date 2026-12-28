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

## 🔄 3. Format Auto-Detection Debounce & Debounce Service

1. **Backend (`debounce.service.go`)**:
   - Endpoint backend debounce (`/api/debounce/*`) **DILARANG KERAS** mengembalikan map pesan 2 bahasa (`fiber.Map{"id": "...", "en": "..."}`).
   - Backend hanya bertugas mengembalikan status ketersediaan: `{ "available": boolean }`.
2. **Frontend (`DynamicDebouncedInput.vue`)**:
   - Frontend secara otomatis menyusun dan mencari i18n translation key dengan pola:
     `debounce_${data.available}_${f.value.debounce}`
     *(Contoh: `debounce_true_product-sku`, `debounce_false_product-sku`, `debounce_true_username`, `debounce_false_username`)*.
3. **Registrasi Kunci Debounce**:
   - Seluruh kunci debounce otomatis tersebut **WAJIB** didaftarkan secara identik di seluruh `web/src/languages/locales/*.json`.
