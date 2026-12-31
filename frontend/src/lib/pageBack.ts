import type { HistoryState } from 'vue-router'

export function hasPreviousPage(current: string, state: HistoryState): boolean {
  const previous = state.back
  if (state.loginEntry || typeof previous !== 'string' || !previous.startsWith('/') || previous.startsWith('//')) {
    return false
  }
  const path = previous.split(/[?#]/, 1)[0]
  if (['/', '/login', '/activate', '/reset'].includes(path)) return false
  if (path === '/todos' && current.split(/[?#]/, 1)[0] === '/todos') return false
  return previous !== current
}
