import { describe, it, expect } from 'vitest'
import * as x from 'xlsx'
import { scheduleWorkbook, fields, heading } from './scheduleImport'

const read = (rows: unknown[][], bookType: 'xls' | 'xlsx' = 'xlsx', date1904 = false) => {
  const book = x.utils.book_new()
  x.utils.book_append_sheet(book, x.utils.aoa_to_sheet(rows), 'Schedules')
  book.Workbook = { WBProps: { date1904 } }
  return scheduleWorkbook(x.write(book, { bookType, type: 'array' }), 'zh', key => key)
}
const header = ['起运港', '目的港', 'ETD', 'ETA']
const row = ['CNSHA', 'NLRTM', '2027/1/20', '2027年2月3日']

describe('shipping schedule import', () => {
  it.each(['xls', 'xlsx'] as const)('reads %s by heading and preserves row numbers', async format => {
    const rows = await read([['December'], ['ETA', 'POL', 'ETD', 'POD', 'B/L No'], [],
      ['20270203', 'Shanghai', 45292, 'Rotterdam', '00012']], format)
    expect(rows).toMatchObject([{ line: 4, values: { etd: '2024-01-01', eta: '2027-02-03', billOfLadingNo: '00012' }, errors: [] }])
  })
  it.each(['zh', 'en', 'es'])('can read the %s template', async locale => {
    const [result] = await read([fields.map(key => heading(key, locale)), row])
    expect(result.errors).toEqual([])
    expect(result.values.eta).toBe('2027-02-03')
  })
  it('supports Mac workbooks and rejects invalid dates, reversed dates, missing ports and repeated rows', async () => {
    const rows = await read([header, ['A', 'B', 1, 2], row, row, ['', 'B', 1, 2],
      ['A', 'B', 3, 2], ['A', 'B', '2027-02-29', 2], ['A', 'B', '01/02/2027', 2]], 'xlsx', true)
    expect(rows[0].values.etd).toBe('1904-01-02')
    expect(rows.map(r => r.errors)).toEqual([[], [], ['duplicate'], ['missing'], ['dateOrder'], ['invalid'], ['invalid']])
  })
  it('rejects missing or ambiguous headers and oversized imports without truncating', async () => {
    await expect(read([['POL', 'POD'], row])).rejects.toThrow('headers')
    await expect(read([[...header, 'POL'], row])).rejects.toThrow('duplicateColumn')
    await expect(read([header, ...Array(501).fill(row)])).rejects.toThrow('limit')
  })
})
