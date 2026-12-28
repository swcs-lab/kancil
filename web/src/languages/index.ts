import type Language from '@/types/language'
import { LanguageKey } from '@/types/world'

import enLocale from '@/languages/locales/en.json'
import idLocale from '@/languages/locales/id.json'
import zhLocale from '@/languages/locales/zh.json'
import jaLocale from '@/languages/locales/ja.json'
import arLocale from '@/languages/locales/ar.json'
import ruLocale from '@/languages/locales/ru.json'

import usFlag from '@/assets/flags/US.svg'
import idFlag from '@/assets/flags/ID.svg'
import cnFlag from '@/assets/flags/CN.svg'
import jpFlag from '@/assets/flags/JP.svg'
import saFlag from '@/assets/flags/SA.svg'
import ruFlag from '@/assets/flags/RU.svg'

const languages: Language[] = [
  {
    code: LanguageKey.EN,
    label: 'English',
    nativeLabel: 'English (US)',
    flag: usFlag,
    source: enLocale,
  },
  {
    code: LanguageKey.ID,
    label: 'Indonesia',
    nativeLabel: 'Bahasa Indonesia',
    flag: idFlag,
    source: idLocale,
  },
  {
    code: LanguageKey.ZH,
    label: 'Chinese',
    nativeLabel: '中文 / Chinese',
    flag: cnFlag,
    source: zhLocale,
  },
  {
    code: LanguageKey.JA,
    label: 'Japanese',
    nativeLabel: '日本語 / Japanese',
    flag: jpFlag,
    source: jaLocale,
  },
  {
    code: LanguageKey.AR,
    label: 'Arabic',
    nativeLabel: 'العربية / Arabic',
    flag: saFlag,
    rtl: true,
    source: arLocale,
  },
  {
    code: LanguageKey.RU,
    label: 'Russian',
    nativeLabel: 'Русский / Russian',
    flag: ruFlag,
    source: ruLocale,
  },
]

export default languages
