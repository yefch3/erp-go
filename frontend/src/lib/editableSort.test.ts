import { describe, expect, it, vi } from 'vitest'
import { useEditableSort } from './tableSort'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: 'zh' } }) }))

describe('sorting editable procurement grids', () => {
  it('keeps draft rows in place during editing, and sorts again on the next click', () => {
    const rows = [{ id: 1, price: '20' }, { id: 2, price: '3' }, { id: 3, price: '' }]
    const sort = useEditableSort(() => rows, row => row.price)
    const ids = () => sort.rows(rows).map(row => row.id)
    sort.toggle('price')
    expect(ids()).toEqual([2, 1, 3])
    sort.rows(rows)[0].price = '35'
    expect(rows[1].price).toBe('35')
    expect(ids()).toEqual([2, 1, 3])
    sort.toggle('price')
    expect(ids()).toEqual([2, 1, 3])
    sort.toggle('price')
    expect(ids()).toEqual([1, 2, 3])
  })

  it('honors filtered rows and clears sorting when the price date changes', () => {
    const rows = [{ id: 'A', basis: '1.25' }, { id: 'B', basis: '-2' }, { id: 'C', basis: '0' }]
    const sort = useEditableSort(() => rows, row => row.basis)
    sort.toggle('basis')
    expect(sort.rows(rows.filter(row => row.id !== 'B')).map(row => row.id)).toEqual(['C', 'A'])
    sort.reset()
    expect(sort.rows(rows)).toBe(rows)
    expect(sort.direction('basis')).toBeNull()
  })
})
