import { i18n, uiText } from '../i18n'
import defaults from '../locales/importValidation.zh'

// Workbook parsers may also run standalone, before the app loads its locale.
export function importText(key: keyof typeof defaults, params: Record<string, string | number> = {}) {
  if (i18n.global.availableLocales.length) return uiText('importValidation.' + key, params)
  return defaults[key].replace(/\{(\w+)\}/g, (_, k) => String(params[k]))
}
