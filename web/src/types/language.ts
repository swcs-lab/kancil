import type { LanguageKey } from '@/types/world'

export type LanguageText = Record<string, unknown>

export default interface Language {
  code: LanguageKey
  label: string
  nativeLabel: string
  flag: string
  rtl?: boolean
  source: LanguageText
}
