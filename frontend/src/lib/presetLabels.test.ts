import { afterAll, beforeAll, expect, it, vi } from 'vitest'

beforeAll(() => vi.stubGlobal('localStorage', { getItem: () => null, setItem: () => {} }))
afterAll(() => vi.unstubAllGlobals())

it('translates only original presets and leaves the saved fields intact', async () => {
  const { setLocale } = await import('../i18n')
  const { customerOptionLabel, categoryName, templateName, templateDescription, templateFieldLabel } = await import('./presetLabels')
  const category = { code: 'DEFAULT', name: '未分类' }
  const template = { templateCode: 'SYSTEM_DEFAULT', name: '系统标准询盘模板', createdByName: 'system' }
  const field = { fieldKey: 'product', displayName: '产品' }
  for (const [locale, label] of [['en', 'Uncategorized'], ['es', 'Sin categoría']] as const) {
    await setLocale(locale)
    expect(customerOptionLabel('sourceOptions', { code: 'WEBSITE', label: '网站' })).toBe(locale === 'en' ? 'Website' : 'Sitio web')
    expect(customerOptionLabel('ownerRoles', { code: 'SALES', label: '销售' })).toBe(locale === 'en' ? 'Sales' : 'Ventas')
    expect(customerOptionLabel('ownerRoles', { code: 'SALES', label: '自定义职责' })).toBe('自定义职责')
    expect(customerOptionLabel('sourceOptions', { code: 'CUSTOM', label: '网站' })).toBe('网站')
    expect(categoryName(category)).toBe(label)
    expect(categoryName({ ...category, code: 'CUSTOM' })).toBe('未分类')
    expect(templateDescription('系统内置标准列（毫米尺寸结构）')).toBe(locale === 'en'
      ? 'Standard system columns (dimensions in mm)'
      : 'Columnas estándar del sistema (dimensiones en mm)')
    expect(templateDescription('自定义说明')).toBe('自定义说明')
    expect(templateName(template)).not.toBe(template.name)
    expect(templateName({ ...template, createdByName: 'user' })).toBe('系统标准询盘模板')
    expect(templateFieldLabel(field)).not.toBe('产品')
    expect(templateFieldLabel({ ...field, displayName: '自定义名称' })).toBe('自定义名称')
  }
  await setLocale('zh')
  expect(templateFieldLabel(field)).toBe('产品')
  expect(templateName(template)).toBe('系统标准询盘模板')
})
