import { describe, expect, it } from 'vitest'
import { groupFreightQuotes, generateNegotiationDrafts, isActiveNegotiation, cargoQuantityTotals, inquiryStatusKey, presaleReferenceCount, quoteNoteText, quoteFieldErrors, quoteProgressKey } from './shippingInquiryView'

describe('shipping inquiry presentation', () => {
  it('distinguishes the first execution inquiry from returned work', () => {
    expect(inquiryStatusKey('WAITING_REQUOTE')).toBe('shipping.inquiryAwaiting')
    expect(inquiryStatusKey('RETURNED')).toBe('shipping.inquiryReturned')
    expect(inquiryStatusKey('APPROVED')).toBe('shipping.handoffStatuses.APPROVED')
  })
  it('summarizes the current batch without combining different units', () => {
    expect(cargoQuantityTotals([
      { quantity: '4.0000', uomCode: 'MT' }, { quantity: '6', uomCode: 'MT' },
      { quantity: '20', uomCode: 'PCS' },
    ])).toEqual([{ unit: 'MT', quantity: 10 }, { unit: 'PCS', quantity: 20 }])
  })
  it('does not invent a quantity from missing or invalid data', () => {
    expect(cargoQuantityTotals([{ quantity: '', uomCode: 'MT' }, { quantity: 'bad', uomCode: 'MT' }])).toEqual([])
  })
  it('counts both current array snapshots and older object snapshots', () => {
    expect(presaleReferenceCount('[{"id":"1"},{"id":"2"}]')).toBe(2)
    expect(presaleReferenceCount('{"id":"1"}')).toBe(1)
  })
  it('does not claim malformed or empty snapshots contain a reference', () => {
    for (const value of [undefined, '', 'null', '[]', 'bad', '3', '"text"']) expect(presaleReferenceCount(value)).toBe(0)
  })
  it('preserves both the previous scheme description and remark in one note', () => {
    expect(quoteNoteText('Shanghai direct', 'Call before pickup')).toBe('Shanghai direct\nCall before pickup')
    expect(quoteNoteText('Same note', 'Same note')).toBe('Same note')
  })
  it('allows entirely blank notes and legacy single-field notes', () => {
    expect(quoteNoteText()).toBe('')
    expect(quoteNoteText('', 'Optional note')).toBe('Optional note')
    expect(quoteNoteText('Legacy description', '')).toBe('Legacy description')
  })
})

describe('candidate quote fields', () => {
  const complete = { finalForwarderId: 21, finalCurrency: 'USD', finalFreightAmount: '123', laycan: ['2026-12-04','2026-12-05'] }
  it('accepts a quote without carrier, notes, ETD, ETA or payment terms', () => {
    expect(Object.values(quoteFieldErrors(complete)).every(value => !value)).toBe(true)
  })
  it('identifies each missing field', () => {
    const errors = quoteFieldErrors({finalForwarderId:0,finalCurrency:'',finalFreightAmount:'',laycan:null})
    expect(Object.values(errors).every(Boolean)).toBe(true)
    expect(new Set(Object.values(errors)).size).toBe(4)
  })
  it('checks dates and stored amount precision', () => {
    for (const laycan of [['2026-02-30','2026-03-01'],['2026-12-05','2026-12-04']]) {
      expect(quoteFieldErrors({...complete,laycan}).laycan).toBe('shipping.quoteLaycanRange')
    }
    for (const finalFreightAmount of ['0','-1','0.001','abc','10000000000000000']) {
      expect(quoteFieldErrors({...complete,finalFreightAmount}).amount).toBeTruthy()
    }
  })
})

describe('execution quote progress', () => {
  it('distinguishes personal progress, comparison and closed batches', () => {
    expect(quoteProgressKey(true, false, 0)).toBe('shipping.waitingMyQuote')
    expect(quoteProgressKey(true, false, 1)).toBe('shipping.alreadyQuoted')
    expect(quoteProgressKey(true, true, 2)).toBe('shipping.quoteCountToSelect')
    expect(quoteProgressKey(false, false, 1)).toBe('shipping.quoteClosed')
  })
})

it('keeps a completed negotiation active until a draft is generated or the assignment is cancelled', () => {
  expect(['ASSIGNED', 'COMPLETED', 'CANCELLED', 'GENERATED', undefined].map(isActiveNegotiation))
    .toEqual([true, true, false, false, false])
})

it('generates each selected draft from its own quote and retries only failed tasks', async () => {
  const tasks = ['a', 'b', 'c'].map(id => ({ id, original: { id: 'quote-' + id } }))
  const requests: string[] = []
  const failed = await generateNegotiationDrafts(tasks, async ({ task_id, option_id }) => {
    requests.push(task_id + '/' + option_id)
    if (task_id === 'b') throw new Error('failed')
  })
  expect(requests).toEqual(['a/quote-a', 'b/quote-b', 'c/quote-c'])
  expect(failed).toEqual(['b'])
  await generateNegotiationDrafts(tasks.filter(task => failed.includes(task.id)), async ({ option_id }) => requests.push(option_id))
  expect(requests.slice(3)).toEqual(['quote-b'])
})

describe('execution freight quote visibility', () => {
  it('keeps every offer in order without assigning legacy or stale quotes to the only current spec', () => {
    const a = { id: '1', contractItemId: '11' }
    const b = { id: '2', contractItemId: '11' }
    const batch = { id: '3', contractItemId: '0' }
    const stale = { id: '4', contractItemId: '12' }
    const quotes = [a, batch, b, stale]
    const groups = groupFreightQuotes([{ contractItemId: '11' }], quotes)
    expect(groups.byItem.get('11')).toEqual([a, b])
    expect(groups.unmatched).toEqual([batch, stale])
    expect(quotes).toEqual([a, batch, b, stale])
  })

  it('keeps quotes available for detail when there is no matching cargo', () => {
    const quotes = [{ contractItemId: '11' }, { contractItemId: '0' }, {}]
    expect(groupFreightQuotes([], quotes).unmatched).toEqual(quotes)
    expect(groupFreightQuotes([{ contractItemId: '0' }], quotes).byItem.size).toBe(0)
  })
})
