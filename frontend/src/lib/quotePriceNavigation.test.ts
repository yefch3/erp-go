import { describe, expect, it, vi } from 'vitest'
import { advanceQuotePrice, nextPriceRow } from './quotePriceNavigation'

describe('procurement quote Enter navigation', () => {
  it('uses display order, skips filtered rows and never wraps', () => {
    const rows = [{ id: '9' }, { id: '2' }, { id: '5' }]
    expect(nextPriceRow(rows, '9')).toBe('2')
    expect(nextPriceRow(rows, '5')).toBeUndefined()
    expect(nextPriceRow(rows, '3')).toBeUndefined()
  })

  it('leaves IME confirmation alone and prevents repeat or end-of-list submission', async () => {
    const preventDefault = vi.fn()
    const event = { isComposing: false, keyCode: 13, repeat: false, preventDefault }
    const next = vi.fn(() => undefined)
    await advanceQuotePrice({ ...event, isComposing: true }, next)
    await advanceQuotePrice({ ...event, keyCode: 229 }, next)
    expect(preventDefault).not.toHaveBeenCalled()
    await advanceQuotePrice({ ...event, repeat: true }, next)
    expect(next).not.toHaveBeenCalled()
    await advanceQuotePrice(event, next)
    expect(next).toHaveBeenCalledOnce()
    expect(preventDefault).toHaveBeenCalledTimes(2)
  })
})
