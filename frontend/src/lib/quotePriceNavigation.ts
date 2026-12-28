import { nextTick } from 'vue'

// Find the next specification in display order, before blur can reapply the price filter.
export function nextPriceRow(rows: readonly { id: string }[], current: string) {
  const index = rows.findIndex(row => row.id === current)
  return index < 0 ? undefined : rows[index + 1]?.id
}

export async function advanceQuotePrice(
  event: Pick<KeyboardEvent, 'isComposing' | 'keyCode' | 'repeat' | 'preventDefault'>,
  nextInputId: () => string | undefined,
) {
  if (event.isComposing || event.keyCode === 229) return
  event.preventDefault()
  if (event.repeat) return
  const id = nextInputId()
  if (!id) return
  await nextTick()
  const input = document.getElementById(id)
  if (!(input instanceof HTMLInputElement) || input.disabled || input.readOnly) return
  input.focus({ preventScroll: true })
  input.select()
  input.scrollIntoView({ block: 'nearest', inline: 'nearest' })
}
