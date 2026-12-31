import { describe, expect, it } from 'vitest'
import { hasPreviousPage } from './pageBack'

describe('ERP back navigation', () => {
  it('ignores missing history, authentication pages and redirects back to todos', () => {
    for (const back of [null, '/', '/login?redirect=/todos', '/activate', '/reset', '/todos', '//example.org']) {
      expect(hasPreviousPage('/todos', { back })).toBe(false)
    }
  })

  it('ignores the previous session on the login landing entry', () => {
    expect(hasPreviousPage('/todos', { back: '/sales/inquiries', loginEntry: true })).toBe(false)
  })

  it('allows returning to and from a business page', () => {
    expect(hasPreviousPage('/todos', { back: '/sales/inquiries?keyword=steel' })).toBe(true)
    expect(hasPreviousPage('/sales/inquiries', { back: '/todos' })).toBe(true)
  })
})
