import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import languages from '@/languages'
import type { LanguageText } from '@/types/language'
import { LanguageKey } from '@/types/world'

export const SUPPORTED_LANGUAGES = languages.map((l) => l.code)
export type LanguageCode = LanguageKey

export const useLanguageStore = defineStore('language', () => {
  const getInitialLanguage = (): LanguageCode => {
    if (import.meta.env.SSR) return LanguageKey.EN
    try {
      const saved = localStorage.getItem('kancil-language')
      if (saved) {
        const parsed = JSON.parse(saved) as { languageCode?: LanguageCode } | null
        if (parsed?.languageCode && SUPPORTED_LANGUAGES.includes(parsed.languageCode)) {
          return parsed.languageCode
        }
      }
    } catch {
      // ignore
    }
    return LanguageKey.EN
  }

  const languageCode = ref<LanguageCode>(getInitialLanguage())

  const direction = computed<'rtl' | 'ltr'>(() =>
    languageCode.value === LanguageKey.AR ? 'rtl' : 'ltr',
  )
  const isRtl = computed(() => direction.value === 'rtl')

  const syncDocumentDirection = (code: LanguageCode) => {
    if (import.meta.env.SSR || typeof document === 'undefined') return
    document.documentElement.dir = code === LanguageKey.AR ? 'rtl' : 'ltr'
    document.documentElement.lang = code || 'en'
  }
  syncDocumentDirection(languageCode.value)

  const currentText = computed<LanguageText>(() => {
    const lang = languages.find((l) => l.code === languageCode.value)
    if (lang) return lang.source
    const fallback = languages[0]
    return fallback ? fallback.source : ({} as LanguageText)
  })

  const setLanguage = (code: LanguageCode) => {
    languageCode.value = code
    syncDocumentDirection(code)
    try {
      localStorage.setItem('kancil-language', JSON.stringify({ languageCode: code }))
    } catch {
      // ignore
    }
  }

  const language = (key: string, params?: Record<string, string | number>): string => {
    const parts = key.split('.')
    let cur: unknown = currentText.value
    for (const part of parts) {
      if (typeof cur !== 'object' || cur === null || !(part in cur)) {
        return key
      }
      cur = (cur as Record<string, unknown>)[part]
    }
    if (typeof cur !== 'string') return key
    if (!params) return cur
    return cur.replace(/\{([a-zA-Z0-9_]+)\}/g, (_, token: string) =>
      token in params ? String(params[token]) : `{${token}}`,
    )
  }

  return {
    languageCode,
    direction,
    isRtl,
    currentText,
    setLanguage,
    language,
  }
})
