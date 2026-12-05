import type { AddressedPerson } from './replyContacts'

export interface RecipientSuggestion extends Omit<AddressedPerson, 'customerName'> {
  customerName?: string
  lastContactAt?: number
  matchRank?: number
}

export const recipientEmailKey = (email: string) => email.trim().toLowerCase()

function matchRank(contact: RecipientSuggestion, query: string): number {
  const fields = [contact.name, contact.email, contact.customerName ?? '']
    .map((value) => value.trim().toLowerCase())
  if (fields.includes(query)) return 0
  const visibleRank = fields.some((value) => value.startsWith(query)) ? 1 : 2
  return Math.min(visibleRank, contact.matchRank ?? 2)
}

export function mergeRecipientSuggestions(
  book: RecipientSuggestion[],
  history: RecipientSuggestion[],
  keyword: string,
): RecipientSuggestion[] {
  const byEmail = new Map(history.map((contact) => [recipientEmailKey(contact.email), contact]))
  for (const contact of book) {
    const email = recipientEmailKey(contact.email)
    const previous = byEmail.get(email)
    byEmail.set(email, {
      ...previous,
      ...contact,
      name: contact.name || previous?.name || '',
      customerName: contact.customerName || previous?.customerName || '',
    })
  }
  const query = keyword.trim().toLowerCase()
  return [...byEmail.values()]
    .sort((a, b) => matchRank(a, query) - matchRank(b, query)
      || (b.lastContactAt ?? 0) - (a.lastContactAt ?? 0))
    .slice(0, 12)
}
