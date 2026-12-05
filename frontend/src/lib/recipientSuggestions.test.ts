import { describe, expect, it } from 'vitest'
import { mergeRecipientSuggestions } from './recipientSuggestions'

describe('mergeRecipientSuggestions', () => {
  it('uses the authorized address book for the same email and keeps the last contact time', () => {
    const book = [{ email: 'Alice@example.test', name: 'Alice Chen', customerName: 'Harbor Metals', contactId: '47' }]
    const history = [{ email: 'alice@EXAMPLE.TEST', name: 'Sales Desk', lastContactAt: 15 }]
    expect(mergeRecipientSuggestions(book, history, 'ali')).toEqual([{ ...book[0], lastContactAt: 15 }])
  })

  it('orders by match first and recent correspondence second', () => {
    const rows = mergeRecipientSuggestions([], [
      { email: 'p@example.test', name: 'Ana', lastContactAt: 100 },
      { email: 's@example.test', name: 'Joana', lastContactAt: 90 },
      { email: 'z@example.test', name: 'Ana-Maria', lastContactAt: 30 },
      { email: 'm@example.test', name: 'Anabel', lastContactAt: 70 },
    ], ' ANA ')
    expect(rows.map((r) => r.name)).toEqual(['Ana', 'Anabel', 'Ana-Maria', 'Joana'])
  })

  it('retains 12 candidates total across both sources', () => {
    const book = Array.from({ length: 12 }, (_, i) => ({ email: `a${i}@example.test`, name: 'Ana' }))
    const history = [{ email: 'ana@example.test', name: 'Ana', lastContactAt: 20 }]
    const rows = mergeRecipientSuggestions(book, history, 'ana')
    expect(rows).toHaveLength(12)
    expect(rows[0]).toMatchObject(history[0])
  })

  it('keeps an exact historical name match after displaying the official name', () => {
    const book = [{ email: 'info@example.test', name: 'Anabel' }]
    const history = [{ email: 'desk@example.test', name: 'Purchasing Desk', matchRank: 0 }]
    expect(mergeRecipientSuggestions(book, history, 'ana')[0]).toMatchObject(history[0])
  })
})
