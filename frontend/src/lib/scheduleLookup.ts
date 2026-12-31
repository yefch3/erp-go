import { get, quietErrors } from '../api'
import { heading, type ImportRow } from './scheduleImport'

interface LookupItem {
  id: string
  name?: string
  shortName?: string
  code?: string
  employeeNo?: string
  nameZh?: string
  nameEn?: string
  unlocode?: string
  aliases?: string[]
}
type Directory = 'ports' | 'customers' | 'suppliers' | 'employees'
type User = { employeeId: string; employeeName: string; can(permission: string): boolean }

async function search(kind: Directory, keyword: string, business_type?: string) {
  if (kind === 'employees') {
    const data = await get<{ employees: LookupItem[] }>('/shipping/responsible-options', { keyword }, quietErrors)
    return data.employees ?? []
  }
  const results: LookupItem[] = []
  for (let page = 1; ; page++) {
    const data = await get<Partial<Record<Directory, LookupItem[]>> & { meta?: { total: string } }>(
      '/' + kind, { keyword, page, page_size: 100, status: 'ACTIVE', business_type }, quietErrors)
    const items = data[kind] ?? []
    results.push(...items)
    if (!items.length || results.length >= Number(data.meta?.total ?? 0)) return results
  }
}

// Cache only for this workbook and current user's scope. Ambiguous matches require correction.
export function scheduleLookup(user: User, locale: string, msg: (key: string, params?: Record<string, string>) => string) {
  const cache = new Map<string, LookupItem | undefined>()
  async function find(kind: Directory, text: string) {
    const keyword = text.toLowerCase()
    const key = kind + ':' + keyword
    if (cache.has(key)) return cache.get(key)
    const items = kind === 'suppliers'
      ? (await Promise.all(['CARRIER', 'FORWARDER'].map(role => search(kind, text, role)))).flat()
      : await search(kind, text)
    const exact = items.filter(i => [i.code, i.employeeNo, i.unlocode, i.name, i.shortName, i.nameZh, i.nameEn, ...(i.aliases ?? [])]
      .some(label => label?.trim().toLowerCase() === keyword))
    const match = new Set(exact.map(i => i.id)).size === 1 ? exact[0] : undefined
    cache.set(key, match)
    return match
  }
  return async (row: ImportRow) => {
    const ids: Record<string, string> = {}
    const v = row.values
    for (const [field, kind, target] of [
      ['portOfLoading', 'ports', 'loadingPortId'], ['portOfDischarge', 'ports', 'dischargePortId'],
      ['customerName', 'customers', 'customerId'], ['carrierForwarder', 'suppliers', 'carrierId'],
      ['responsibleName', 'employees', 'responsibleEmployeeId'],
    ] as const) {
      if (!v[field]) {
        if (kind === 'employees') {
          ids.responsibleEmployeeId = user.employeeId
          v.responsibleName = user.employeeName
        }
        continue
      }
      if (kind === 'customers' && !user.can('masterdata:customer:read')) continue
      if (kind === 'suppliers' && !user.can('masterdata:supplier:read')) {
        row.errors.push(msg('carrierAccess'))
        continue
      }
      const match = await find(kind, v[field])
      if (!match) {
        row.errors.push(msg('unmatched', { field: heading(field, locale) }))
        continue
      }
      ids[target] = match.id
      v[field] = match.name || (locale === 'zh' ? match.nameZh : match.nameEn) || match.nameEn || match.nameZh || v[field]
    }
    return ids
  }
}
