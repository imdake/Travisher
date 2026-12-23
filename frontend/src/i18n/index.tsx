import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { AppService } from '../../bindings/github.com/imdake/travisher'
import { translateBackend } from './backend'
import { detectSystemLocale, normalizeLanguagePref, resolveLocale, type LanguagePref, type Locale } from './match'
import { en, zhCN, type Messages } from './messages'
import { ja, zhTW } from './messages-more'
import { es, ko } from './messages-eu'
import { de, fr } from './messages-frde'
import { LANG_KEY } from '../theme'

const dictionaries: Record<Locale, Messages> = { en, 'zh-CN': zhCN, 'zh-TW': zhTW, ja, ko, es, fr, de }

type I18nValue = {
  pref: LanguagePref
  locale: Locale
  dict: Messages
  t: (template: string, vars?: Record<string, string | number>) => string
  tb: (text: string) => string
  setPref: (pref: LanguagePref) => void
}

const I18nContext = createContext<I18nValue | null>(null)

function fill(template: string, vars?: Record<string, string | number>) {
  if (!vars) return template
  return template.replace(/\{(\w+)\}/g, (_, key) => String(vars[key] ?? ''))
}

export function formatMessage(dict: Messages, path: string, vars?: Record<string, string | number>) {
  const value = path.split('.').reduce<unknown>((acc, key) => (acc as Record<string, unknown>)?.[key], dict)
  return fill(typeof value === 'string' ? value : path, vars)
}

export function I18nProvider({ children }: { children: ReactNode }) {
  const [pref, setPrefState] = useState<LanguagePref>(() => {
    try { return normalizeLanguagePref(localStorage.getItem(LANG_KEY)) } catch { return 'system' }
  })
  const [locale, setLocale] = useState<Locale>(() => resolveLocale(pref))

  const apply = (next: LanguagePref) => {
    const resolved = resolveLocale(next)
    setPrefState(next)
    setLocale(resolved)
    document.documentElement.lang = resolved
    try { localStorage.setItem(LANG_KEY, next) } catch { /* 忽略本地存储限制 */ }
    void AppService.SetLocale(resolved).catch(() => {})
  }

  useEffect(() => {
    apply(pref)
    const onLang = () => { if (pref === 'system') apply('system') }
    window.addEventListener('languagechange', onLang)
    return () => window.removeEventListener('languagechange', onLang)
  }, [pref])

  const dict = dictionaries[locale] || en
  const value = useMemo<I18nValue>(() => ({
    pref,
    locale,
    dict,
    t: (template, vars) => fill(template, vars),
    tb: text => translateBackend(locale, text),
    setPref: apply,
  }), [pref, locale, dict])

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>
}

export function useI18n() {
  const ctx = useContext(I18nContext)
  if (!ctx) throw new Error('useI18n requires I18nProvider')
  return ctx
}

export function currentSystemLocale() {
  return detectSystemLocale()
}
