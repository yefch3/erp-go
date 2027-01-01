import { describe, expect, it } from 'vitest'
import { sortRows } from './tableSort'

describe('table sort', () => {
  it('sorts numeric amounts before slicing, keeps ties stable and blanks last', () => {
    const rows = ['10', '', '2.50', '-1', '2.5', null].map(amount => ({ amount }))
    const sorted = sortRows(rows, { prop: 'amount', order: 'ascending' }, 'en')
    expect(sorted.slice(0, 3).map(r => r.amount)).toEqual(['-1', '2.50', '2.5'])
    expect(sortRows(rows, { prop: 'amount', order: 'descending' }, 'es').map(r => r.amount))
      .toEqual(['10', '2.50', '2.5', '-1', '', null])
    expect(sortRows(rows, { prop: 'amount', order: null }, 'zh')).toBe(rows)
    expect(rows[0].amount).toBe('10')
  })

  it('orders codes naturally, dates chronologically and names by the displayed value', () => {
    const rows = [
      { code: 'CT-10', at: '2026-01-01T01:00:00Z', name: '张' },
      { code: 'CT-2', at: '2026-01-01T06:00:00+08:00', name: '安' },
    ]
    for (const prop of ['code', 'createdAt', 'display']) {
      expect(sortRows(rows, { prop, order: 'ascending' }, 'zh', {
        createdAt: row => row.at, display: row => row.name,
      })[0]).toBe(rows[1])
    }
  })
})
