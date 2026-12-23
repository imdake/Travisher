export type Locale = 'en' | 'zh-CN' | 'zh-TW' | 'ja' | 'ko' | 'es' | 'fr' | 'de'
export type LanguagePref = 'system' | Locale

export const LOCALES: { code: Locale, label: string }[] = [
  { code: 'en', label: 'English' },
  { code: 'zh-CN', label: '简体中文' },
  { code: 'zh-TW', label: '繁體中文' },
  { code: 'ja', label: '日本語' },
  { code: 'ko', label: '한국어' },
  { code: 'es', label: 'Español' },
  { code: 'fr', label: 'Français' },
  { code: 'de', label: 'Deutsch' },
]

// 把系统或设置里的语言标签收成 8 种支持语言之一。
export function matchLocale(raw?: string | null): Locale | null {
  if (!raw) return null
  const tag = raw.trim().toLowerCase().replace(/_/g, '-')
  if (!tag) return null
  if (tag === 'en' || tag.startsWith('en-')) return 'en'
  if (tag === 'zh-tw' || tag === 'zh-hk' || tag === 'zh-mo' || tag.startsWith('zh-hant')) return 'zh-TW'
  if (tag === 'zh' || tag === 'zh-cn' || tag === 'zh-sg' || tag.startsWith('zh-hans') || tag.startsWith('zh-')) return 'zh-CN'
  if (tag === 'ja' || tag.startsWith('ja-')) return 'ja'
  if (tag === 'ko' || tag.startsWith('ko-')) return 'ko'
  if (tag === 'es' || tag.startsWith('es-')) return 'es'
  if (tag === 'fr' || tag.startsWith('fr-')) return 'fr'
  if (tag === 'de' || tag.startsWith('de-')) return 'de'
  return null
}

export function detectSystemLocale(): Locale {
  const tags = [...(navigator.languages || []), navigator.language]
  for (const tag of tags) {
    const hit = matchLocale(tag)
    if (hit) return hit
  }
  return 'en'
}

export function resolveLocale(pref?: string | null): Locale {
  if (!pref || pref === 'system') return detectSystemLocale()
  return matchLocale(pref) || detectSystemLocale()
}

export function normalizeLanguagePref(raw?: string | null): LanguagePref {
  if (!raw || raw === 'system') return 'system'
  return matchLocale(raw) || 'system'
}
