// 一次要等邮箱服务器真的做完的操作——挪信、建 / 改名 / 删文件夹——最后怎么样
// 了，页面该说哪句话。
//
// 抽出来单独测，是因为「没等到一个成功」有三种，长得很像，说错的代价却不
// 一样（issue #694）：
//
//   还在做 —— 页面等到了头，后台还在排队等这个信箱的那条连接；它排到了就会
//             做完，页面走没走都一样。说成「失败」，人就会再拖一次。
//   不行   —— 后端明确拒绝，带着原因（文件夹不空、服务器不让挪）。
//   不知道 —— 断网、代理出错：做没做不清楚，只能让人刷新看。
//
// 从前这三种在页面上是同一句英文：timeout of 15000ms exceeded。

/** 没等到成功时，是哪一种。 */
export type HostActionFailure =
  | { kind: 'pending' }
  | { kind: 'refused'; message: string }
  | { kind: 'unknown' }

/** 一次移动的结果。 */
export type MoveReport =
  | { kind: 'moved'; moved: number }
  | { kind: 'partial'; moved: number; failed: number; reason: string }
  | HostActionFailure

/** /inbound-mails/move 回的东西。int64 在 JSON 里是字符串，所以 moved 两种都收。 */
export interface MoveResponse {
  moved?: number | string
  failedIds?: string[]
  failureReason?: string
}

export function readMoveResponse(d: MoveResponse | null | undefined): MoveReport {
  const moved = Number(d?.moved ?? 0)
  const failed = d?.failedIds?.length ?? 0
  if (failed === 0) return { kind: 'moved', moved }
  return { kind: 'partial', moved, failed, reason: (d?.failureReason ?? '').trim() }
}

function field(o: unknown, key: string): unknown {
  return typeof o === 'object' && o !== null ? (o as Record<string, unknown>)[key] : undefined
}

/**
 * 请求没成时，认出是哪一种。
 *
 * 传进来的东西有三种样子，都是 api.ts 的拦截器 reject 出来的：
 *
 *   信封     —— 后端的 { success:false, code, message }。
 *   字符串   —— 代理（nginx）自己的错误页。拦截器把响应体当信封原样交出来，
 *               而错误页是一段 HTML，于是到这里是个字符串、状态码已经不在了，
 *               只能从 <title>504 Gateway Time-out</title> 里认。
 *   axios 的错误 —— 超时、断网。
 */
export function readHostActionError(err: unknown): HostActionFailure {
  if (typeof err === 'string') {
    // 认的是错误页的标题，不是随便哪里出现的「504」——别的错误页里带一个含
    // 504 的请求号，不该被读成「还在做」。
    return /504 Gateway Time-?out/i.test(err) ? { kind: 'pending' } : { kind: 'unknown' }
  }
  if (field(err, 'success') === false) {
    const message = field(err, 'message')
    return typeof message === 'string' && message.trim()
      ? { kind: 'refused', message: message.trim() }
      : { kind: 'unknown' }
  }
  const code = field(err, 'code')
  if (code === 'ECONNABORTED' || code === 'ETIMEDOUT') return { kind: 'pending' }
  if (field(field(err, 'response'), 'status') === 504) return { kind: 'pending' }
  return { kind: 'unknown' }
}

/**
 * 这一次要挪的几封里，哪些其实已经在挪了。
 *
 * 上一次的请求还没回来，人又把同一封拖了一次：那一封不用再发一遍（后端会
 * 排在上一次后面，白等一轮连接），剩下的照挪。
 */
export function stillMoving(
  ids: readonly string[],
  moving: readonly string[],
): { fresh: string[]; busy: string[] } {
  return {
    fresh: ids.filter((id) => !moving.includes(id)),
    busy: ids.filter((id) => moving.includes(id)),
  }
}

/**
 * 等到头之后回来看：哪些还该标着「移动中」。
 *
 * pending 是那一次没等到结果的几封。还列在眼前这份列表里的继续标着——信还
 * 在原处，摘掉标记等于请人再拖一次；已经不在了的（挪完了，或者人换了文件夹）
 * 摘掉。最后一次回来看时不管在不在都摘：不能让一行永远灰着。
 */
export function keepMoving(
  moving: readonly string[],
  pending: readonly string[],
  listed: readonly string[],
  last: boolean,
): string[] {
  return moving.filter((id) => !pending.includes(id) || (!last && listed.includes(id)))
}
