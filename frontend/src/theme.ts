export type ThemePref = 'light' | 'dark' | 'system'
export type ResolvedTheme = 'light' | 'dark'

export const THEME_KEY = 'travisher_theme'
export const LANG_KEY = 'travisher_language'

export function normalizeTheme(raw?: string | null): ThemePref {
  if (raw === 'light' || raw === 'dark' || raw === 'system') return raw
  return 'system'
}

export function systemTheme(): ResolvedTheme {
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export function resolveTheme(pref?: string | null): ResolvedTheme {
  const mode = normalizeTheme(pref)
  return mode === 'system' ? systemTheme() : mode
}

export function applyTheme(pref?: string | null) {
  const resolved = resolveTheme(pref)
  const root = document.documentElement
  root.dataset.theme = resolved
  root.style.colorScheme = resolved
  try { localStorage.setItem(THEME_KEY, normalizeTheme(pref)) } catch { /* 忽略本地存储限制 */ }
  return resolved
}
