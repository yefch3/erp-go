import type { WorkBook } from 'xlsx'

// First three names double as the localized template headers.
export const columns = {
  portOfLoading: ['起运港', 'Port of loading', 'Puerto de carga', '装货港', '出发港', '装运港', 'POL', 'Loading port', '起运港代码'],
  portOfDischarge: ['目的港', 'Port of discharge', 'Puerto de descarga', '卸货港', '到达港', 'POD', 'Discharge port', '目的港代码'],
  etd: ['预计离港（ETD）', 'ETD', 'Salida estimada', '预计离港', '预计离港日期', '预计开船日期', '预计开船', '预计离港时间', '预计离港日期ETD', 'Estimated departure'],
  eta: ['预计到港（ETA）', 'ETA', 'Llegada estimada', '预计到港', '预计到港日期', '预计抵港', '预计到港时间', '预计到港日期ETA', 'Estimated arrival'],
  vesselName: ['船名', 'Vessel', 'Buque', 'Vessel name'],
  voyageNo: ['航次', 'Voyage', 'Viaje', '航次号', 'Voyage No'],
  contractNo: ['外销合同号', 'Contract No', 'Nº de contrato', '合同号', '外销合同编号', '合同编号', 'Sales contract No'],
  customerName: ['客户', 'Customer', 'Cliente', '客户名称', '客户代码', 'Customer name'],
  carrierForwarder: ['船公司/货代', 'Carrier/Forwarder', 'Naviera/Transitario', '船公司', '货代', '承运方', 'Carrier', 'Forwarder'],
  responsibleName: ['负责人', 'Responsible', 'Responsable', '负责人姓名', '工号', 'Owner'],
  bookingNo: ['订舱号', 'Booking No', 'Nº de reserva', '订舱单号', 'Booking'],
  billOfLadingNo: ['提单号', 'B/L No', 'Nº de conocimiento', 'Bill of lading No', 'B/L'],
  warehouseEntryDate: ['进仓日期', 'Warehouse entry date', 'Fecha de entrada en almacén', '进仓日'],
  customsDeclarationDate: ['报关日期', 'Customs declaration date', 'Fecha de declaración aduanera', '报关日'],
  remark: ['备注', 'Remarks', 'Observaciones', 'Remark', 'Notes'],
}
export type Field = keyof typeof columns
export const fields = Object.keys(columns) as Field[]
export const required = ['portOfLoading', 'portOfDischarge', 'etd', 'eta'] as const
export function heading(key: Field, locale: string) {
  return columns[key][locale.startsWith('zh') ? 0 : locale.startsWith('es') ? 2 : 1]
}
const normalize = (s: string) => s.toLowerCase().replace(/[\s./_（）()*＊-]/g, '')
const aliases = new Map(fields.flatMap(key => columns[key].map(label => [normalize(label), key] as const)))
const dates = new Set<Field>(['etd', 'eta', 'warehouseEntryDate', 'customsDeclarationDate'])
export type ScheduleValues = Record<Field, string>
export type ImportRow = {
  line: number
  values: ScheduleValues
  errors: string[]
}
type Message = (key: string, params?: Record<string, string | number>) => string

function isoDate(value: unknown, date1904: boolean) {
  if (typeof value === 'number' && value >= (date1904 ? 0 : 1) && value < (date1904 ? 2957004 : 2958466)) {
    // Excel includes a fictitious 1900-02-29. Do not shift later days by one.
    const day = Math.floor(value)
    if (!date1904 && day === 60) return ''
    const epoch = date1904 ? Date.UTC(1904, 0, 1) : Date.UTC(1899, 11, day < 60 ? 31 : 30)
    return new Date(epoch + day * 86400000).toISOString().slice(0, 10)
  }
  const input = String(value).trim().replace(/^(\d{4})(\d{2})(\d{2})$/, '$1-$2-$3')
  const m = input.match(/^(\d{4})[-/.年](\d{1,2})[-/.月](\d{1,2})日?(?:[ T]\d{1,2}:\d{2}(?::\d{2})?)?$/)
  if (!m) return ''
  const text = [m[1], m[2].padStart(2, '0'), m[3].padStart(2, '0')].join('-')
  const date = new Date(text + 'T00:00:00Z')
  return Number.isFinite(date.valueOf()) && date.toISOString().startsWith(text) ? text : ''
}

export async function scheduleWorkbook(data: ArrayBuffer, locale: string, msg: Message) {
  const x = await import('xlsx')
  let book: WorkBook
  try {
    book = x.read(data, { type: 'array', sheets: 0, sheetRows: 511, cellFormula: true })
  } catch { throw new Error(msg('badFile')) }
  const sheet = book.Sheets[book.SheetNames[0]]
  if (!sheet?.['!ref']) throw new Error(msg('badFile'))
  const range = x.utils.decode_range(sheet['!fullref'] || sheet['!ref'])
  if (range.e.c >= 80 || range.e.r >= 510) throw new Error(msg('limit'))
  const cell = (r: number, c: number) => sheet[x.utils.encode_cell({r, c})]
  const mapped = new Map<Field, number>()
  let header = 0
  for (; header <= Math.min(9, range.e.r); header++) {
    mapped.clear()
    let duplicate: Field | undefined
    for (let c = 0; c <= range.e.c; c++) {
      const key = aliases.get(normalize(String(cell(header, c)?.v ?? '')))
      if (!key) continue
      if (mapped.has(key)) duplicate = key
      mapped.set(key, c)
    }
    if (required.every(key => mapped.has(key))) {
      if (duplicate) throw new Error(msg('duplicateColumn', { field: heading(duplicate, locale) }))
      break
    }
  }
  if (!required.every(key => mapped.has(key))) throw new Error(msg('headers'))
  const rows: ImportRow[] = []
  const seen = new Map<string, number>()
  for (let r = header + 1; r <= range.e.r; r++) {
    const values = Object.fromEntries(fields.map(key => [key, ''])) as ScheduleValues
    const errors: string[] = []
    for (const [key, c] of mapped) {
      const entry = cell(r, c)
      if (!entry) continue
      const value = x.utils.format_cell(entry).trim()
      values[key] = value
      if (entry.t === 'e' || (entry.f && entry.v == null)) errors.push(msg('invalid', { field: heading(key, locale) }))
      else if (dates.has(key) && value) {
        const date = isoDate(entry.v, !!book.Workbook?.WBProps?.date1904)
        if (date) values[key] = date
        else errors.push(msg('invalid', { field: heading(key, locale) }))
      }
    }
    if (!errors.length && !Object.values(values).some(Boolean)) continue
    for (const key of required) if (!values[key]) errors.push(msg('missing', { field: heading(key, locale) }))
    if (!errors.length && values.eta < values.etd) errors.push(msg('dateOrder'))
    if (!errors.length) {
      const identity = JSON.stringify(values).toLowerCase()
      const previous = seen.get(identity)
      if (previous) errors.push(msg('duplicate', { line: previous }))
      else seen.set(identity, r + 1)
    }
    rows.push({ line: r + 1, values, errors })
  }
  if (!rows.length) throw new Error(msg('badFile'))
  if (rows.length > 500) throw new Error(msg('limit'))
  return rows
}
