# Pinia Store Destructuring Style

- **Never chain store calls directly** (e.g. `useLanguageStore().setLanguage(...)` or `useSetupStore().initBoot()`).
- Always destructure actions/helpers first:
  ```ts
  const { setLanguage, language } = useLanguageStore()
  setLanguage(code)
  ```
- When reactive state or computed getters from a store are needed, use `storeToRefs(store)` (or bind `const setupStore = useSetupStore()` and access `setupStore.status`).
