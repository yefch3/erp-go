import { importText } from './importText'
export const historicalLineHeaders = ['产品编码（选填）', '产品名称', '规格', '本次下单数量', '单位', '单价']
export type ImportedHistoricalLine = { productCode: string; productName: string; spec: string; qty: string; uom: string; unitPrice: string }
export function parseHistoricalLines(rows: unknown[][]) {
  if (!rows.length || historicalLineHeaders.some((h, i) => String(rows[0][i] ?? '').trim() !== h)) throw new Error(importText('headers'))
  const lines: ImportedHistoricalLine[] = [], errors: string[] = []
  for (let i = 1; i < rows.length; i++) {
    const cells = historicalLineHeaders.map((_, c) => String(rows[i][c] ?? '').trim())
    if (cells.every(c => !c)) continue
    const [productCode, productName, spec, qty, uom, unitPrice] = cells
    const problems: string[] = []
    if (!productName) problems.push(importText('missingName'))
    if (!uom) problems.push(importText('missingUnit'))
    if (!/^\d+(\.\d{1,4})?$/.test(qty) || Number(qty) <= 0 || Number(qty) >= 1e14) problems.push(importText('quantityPrecision'))
    if (unitPrice && (!/^\d+(\.\d{1,4})?$/.test(unitPrice) || Number(unitPrice) >= 1e14)) problems.push(importText('pricePrecision'))
    if (productName.length > 200 || spec.length > 300 || uom.length > 32) problems.push(importText('length'))
    if (problems.length) errors.push(importText('row', { index: i + 1, details: problems.join(importText('separator')) }))
    else lines.push({ productCode, productName, spec, qty, uom, unitPrice })
  }
  return { lines, errors }
}
