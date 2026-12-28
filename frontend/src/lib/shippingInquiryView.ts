export interface ShippingNegotiation {
  draftHandoffId:string; id:string; status:string; assigneeId:string; assigneeName:string; instruction:string
  amount:string; laycanStart:string; laycanEnd:string; carrierId:string; carrierName:string; remark:string
  original:{contractItemId:string; id:string; forwarderName:string; currency:string; freightAmount:string; laycanStart:string; laycanEnd:string; actualCarrierName:string; serviceOption:string; remark:string}
}

export function inquiryStatusKey(status: string) {
  if (status === 'WAITING_REQUOTE') return 'shipping.inquiryAwaiting'
  if (status === 'RETURNED') return 'shipping.inquiryReturned'
  return `shipping.handoffStatuses.${status}`
}

export function cargoQuantityTotals(items: readonly { quantity: string; uomCode: string }[]) {
  const groups = new Map<string, number>()
  for (const item of items) {
    const qty = Number(item.quantity)
    if (!item.quantity.trim() || !Number.isFinite(qty) || qty < 0) continue
    const unit = item.uomCode || '—'
    groups.set(unit, (groups.get(unit) || 0) + qty)
  }
  return [...groups].map(([unit, quantity]) => ({ unit, quantity }))
}

export function presaleReferenceCount(json?: string) {
  try {
    const value = JSON.parse(json || 'null')
    if (Array.isArray(value)) return value.filter(item => item && typeof item === 'object' && !Array.isArray(item)).length
    return value && typeof value === 'object' ? 1 : 0
  } catch { return 0 }
}

// Existing quotes may contain both fields. Show both in one editor without
// migrating or overwriting either stored field merely by opening the editor.
export function quoteNoteText(serviceOption?: string, remark?: string) {
  const description = (serviceOption || '').trim()
  const note = (remark || '').trim()
  return description && note && description !== note ? `${description}\n${note}` : description || note
}

export function quoteFieldErrors(form: {
  finalForwarderId: number
  finalCurrency: string
  finalFreightAmount: string
  laycan: readonly string[] | null
}) {
  const amount = form.finalFreightAmount.trim()
  const [start, end] = form.laycan || []
  const validDate = (value: string) => {
    if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false
    const date = new Date(value + 'T00:00:00Z')
    return Number.isFinite(date.getTime()) && date.toISOString().slice(0, 10) === value
  }
  return {
    forwarder: form.finalForwarderId > 0 ? '' : 'shipping.quoteForwarderRequired',
    currency: /^[A-Z]{3}$/.test(form.finalCurrency) ? '' : 'shipping.quoteCurrencyRequired',
    amount: /^(?:\d+(?:\.\d{1,2})?|\.\d{1,2})$/.test(amount) && Number(amount) > 0 &&
      amount.split('.')[0].replace(/^0+/, '').length <= 16 ? '' : 'shipping.quoteAmountInvalid',
    laycan: !start || !end ? 'shipping.quoteLaycanRequired' :
      !validDate(start) || !validDate(end) || end < start ? 'shipping.quoteLaycanRange' : '',
  }
}

export function quoteProgressKey(open: boolean, compare: boolean, count: number) {
  if (!open) return 'shipping.quoteClosed'
  if (compare) return 'shipping.quoteCountToSelect'
  return count > 0 ? 'shipping.alreadyQuoted' : 'shipping.waitingMyQuote'
}

export function isActiveNegotiation(status?: string) {
  return status === 'ASSIGNED' || status === 'COMPLETED'
}

type DraftNegotiation = { id: string; original: { id: string } }

// Each draft request must carry the quote selected for that particular task.
export async function generateNegotiationDrafts(
  tasks: readonly DraftNegotiation[],
  generate: (params: { task_id: string; option_id: string }) => Promise<unknown>,
) {
  const failures: string[] = []
  for (const task of tasks) {
    try {
      await generate({ task_id: task.id, option_id: task.original.id })
    } catch {
      failures.push(task.id)
    }
  }
  return failures
}

// Batch quotes and obsolete specs are read-only, even for a single cargo line.
export function groupFreightQuotes<T extends { contractItemId?: string }>(
  cargo: readonly { contractItemId: string }[], quotes: readonly T[],
) {
  const byItem = new Map<string, T[]>()
  const unmatched: T[] = []
  for (const item of cargo) {
    const id = String(item.contractItemId || '0')
    if (id !== '0') byItem.set(id, [])
  }
  for (const quote of quotes) {
    const offers = byItem.get(String(quote.contractItemId || '0'))
    if (offers) offers.push(quote)
    else unmatched.push(quote)
  }
  return { byItem, unmatched }
}
