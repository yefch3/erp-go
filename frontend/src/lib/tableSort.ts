import { useI18n } from 'vue-i18n'
import { ref, watch } from 'vue'

export type TableOrder = 'ascending' | 'descending' | null
type Change = { prop: string; order: TableOrder }
type SortKey = string | number | boolean | null | undefined
type Reader<T> = (row: T) => SortKey

const sequence = [
  'DRAFT', 'UNSUBMITTED', 'INQUIRING', 'HAS_QUOTES', 'PENDING_APPROVAL', 'APPROVED',
  'CONTRACT_UPLOADED', 'CONTRACT_VERIFIED', 'PAYMENT_REQUESTED', 'SCHEDULED',
  'SUBMITTED', 'PAID', 'COMPLETED', 'CLOSED', 'REJECTED', 'CANCELLED', 'WITHDRAWN',
  'ACTIVE', 'INACTIVE', 'DISABLED',
]

export function sortRows<T>(rows: T[], sort: Change, locale: string, readers: Record<string, Reader<T>> = {}): T[] {
  const { prop, order } = sort
  if (!order || !prop || rows.length < 2) return rows
  const collator = new Intl.Collator(locale === 'zh' ? 'zh-CN-u-co-pinyin' : locale, { numeric: true, sensitivity: 'base' })
  const numeric = /amount|price|quantity|qty|spot|futures|basis|size|bytes|runs|freight|rate|required$|subtotal|count|version|lineNo|sortOrder/i.test(prop)
  const date = /At$|Date$|^et[ad]$|^at[ad]$/.test(prop)
  const value = (row: T) => {
    const raw = readers[prop] ? readers[prop](row) : prop.split('.').reduce<unknown>((v, key) =>
      v && typeof v === 'object' ? Reflect.get(v, key) : undefined, row)
    const text = String(raw ?? '').trim()
    if (!text || text === '—') return null
    if (numeric && Number.isFinite(Number(text))) return Number(text)
    if (date && Number.isFinite(Date.parse(text))) return Date.parse(text)
    if (prop === 'status' && sequence.includes(text)) return sequence.indexOf(text)
    return text
  }
  return rows.map(row => ({ row, key: value(row) })).sort((a, b) => {
    if (a.key === null || b.key === null) return Number(a.key === null) - Number(b.key === null)
    const result = typeof a.key === 'number' && typeof b.key === 'number'
      ? a.key - b.key : collator.compare(String(a.key), String(b.key))
    return order === 'ascending' ? result : -result
  }).map(item => item.row)
}

export function useTableSort(onChange?: () => void) {
  const { locale } = useI18n({ useScope: 'global' })
  const current = ref<Change>({ prop: '', order: null })
  function change({ prop, order }: Change) {
    current.value = { prop, order }
    onChange?.()
  }
  function params(): Record<string, string> {
    const { prop, order } = current.value
    return order ? { sort_by: prop, sort_dir: order === 'ascending' ? 'asc' : 'desc', sort_locale: locale.value } : {}
  }
  function rows<T>(data: T[] | null | undefined, readers?: Record<string, Reader<T>>) {
    return sortRows(data ?? [], current.value, locale.value, readers)
  }
  function direction(prop: string) {
    return current.value.prop === prop ? current.value.order : null
  }
  function toggle(prop: string) {
    const order = direction(prop)
    change({ prop, order: !order ? 'ascending' : order === 'ascending' ? 'descending' : null })
  }
  function indicator(prop: string) {
    const order = direction(prop)
    return order === 'ascending' ? '▲' : order === 'descending' ? '▼' : '⇅'
  }
  if (onChange) watch(locale, () => { if (current.value.order) onChange() })
  return { change, params, rows, current, toggle, indicator, direction }
}

// Capture the order only on a header click. Updating a draft price must not
// move a focused input, or change which product receives the next pasted cell.
export function useEditableSort<T extends { id: string | number }>(
  source: () => T[], read: (row: T, field: string) => SortKey, resetPage?: () => void,
) {
  const sort = useTableSort(resetPage)
  const positions = ref(new Map<string | number, number>())
  function toggle(field: string) {
    sort.toggle(field)
    const ordered = sort.rows(source(), { [field]: row => read(row, field) })
    positions.value = new Map(ordered.map((row, index) => [row.id, index]))
  }
  function rows(input: T[]) {
    if (!sort.current.value.order) return input
    const rank = (row: T) => positions.value.get(row.id) ?? Infinity
    return [...input].sort((a, b) => rank(a) - rank(b))
  }
  function reset() {
    sort.current.value = { prop: '', order: null }
    positions.value.clear()
  }
  return { direction: sort.direction, indicator: sort.indicator, toggle, rows, reset }
}
