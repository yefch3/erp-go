import { importText } from './importText'
import { parseTableFile, type DirectWorkbook } from './attachmentExcel'

export async function parseCustomerImportWorkbook(name: string, data: ArrayBuffer): Promise<DirectWorkbook> {
  if (data.byteLength > 20 * 1024 * 1024) throw new Error(importText('fileSize'))
  if (!name.toLowerCase().endsWith('.xls')) return parseTableFile(name, data, { maxRows: 5000 })
  const XLSX = await import('xlsx')
  const workbook = XLSX.read(data, { type: 'array', cellText: true, sheetRows: 5002 })
  if (workbook.SheetNames.length > 20) throw new Error(importText('sheetLimit'))
  return { sheets: workbook.SheetNames.map(name => {
    const sheet = workbook.Sheets[name]
    const range = XLSX.utils.decode_range(sheet['!fullref'] || sheet['!ref'] || 'A1')
    if (range.e.r > 5000) throw new Error(importText('longSheet', { name }))
    if (range.e.c >= 80) throw new Error(importText('columnLimit'))
    const values = XLSX.utils.sheet_to_json<string[]>(sheet, { header: 1, raw: false, defval: '', blankrows: true })
    const columns = (values.shift() ?? []).map(String)
    while (columns.length && !columns[columns.length - 1].trim() && values.every(row => !String(row[columns.length - 1] ?? '').trim())) columns.pop()
    const rows = values.map(row => columns.map((_, index) => String(row[index] ?? '')))
    while (rows.length && rows[rows.length - 1].every(value => !value.trim())) rows.pop()
    return { name, columns, rows, totalRows: rows.length }
  }) }
}
