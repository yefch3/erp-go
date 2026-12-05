// 邮箱解锁令牌：**一个信箱一把**。
//
// 从前是一个人一把，存在 localStorage.mailUnlock 里。那时一个人只有一个箱，
// 所以「退出邮箱」这个按钮只可能是全退——手上就那一把，撤了就什么都没了。
//
// 现在验证成功时服务端会把这个人**每个箱**的令牌都发下来，浏览器全存着：
//
//   · 切换箱 = 换一把令牌，不用重新输密码
//   · 退出 = 只撤当前这一把，别的箱照开
//
// mailUnlock 这个键**保留**，它始终是「此刻要发出去的那一把」——请求拦截器
// （api.ts）读的就是它，一行都不用改。新增的 mailUnlockTokens 是那张
// 信箱→令牌的表。

/** 服务端验证成功后回来的一条。 */
export interface MintedToken {
  accountId: number
  email: string
  token: string
}

const CURRENT = 'mailUnlock'
const MAP = 'mailUnlockTokens'
// 这批令牌是谁验出来的（员工 id）。见 keepTokensFor。
const OWNER = 'mailUnlockOwner'

/**
 * 令牌**不跟着 ERP 登录态走**。
 *
 * 从前 ERP 登录一过期（5 天没用），浏览器就把邮箱令牌一起清掉，重新登录
 * ERP 之后还得再输一次授权码。可服务端那把令牌还活着（用着就续，见网关
 * UnlockStore），清掉的只是浏览器这一半——于是「验证一次长期有效」名不
 * 副实，总经理那边反映的「过一阵就要重输授权码」就是这么来的。
 *
 * 现在 ERP 登录过期不碰它们，换人才清：重新登录的是同一个人，原样留着；
 * 换了一个人，登录成功那一刻清掉。服务端本来就只认「令牌 + 这个人」，
 * 别人的令牌在新的人手里打不开任何信箱——清掉是为了不让上一个人的令牌
 * 留在下一个人的浏览器里。
 */
function stampOwner() {
  const who = localStorage.getItem('employeeId') ?? ''
  if (who) localStorage.setItem(OWNER, who)
}

/**
 * ERP 登录成功之后调用：手上的令牌是这个人验的就留着，不是就清掉。
 *
 * 不知道是谁的（这次改版前存下的，没有记名）也清：登录这一刻分不清它是
 * 同一个人的还是上一个人的，宁可让这个人再输一次。正在用着的人不受影响，
 * 见 claimUnstampedTokens。
 */
export function keepTokensFor(employeeId: string) {
  const who = String(employeeId ?? '')
  if (who && localStorage.getItem(OWNER) === who) return
  clearAll()
  if (who) localStorage.setItem(OWNER, who)
  else localStorage.removeItem(OWNER)
}

/**
 * 服务端确认了此刻登录的是谁之后调用（/me/profile）：没记名的令牌记到
 * 这个人名下。
 *
 * 改版那天正开着 ERP 的人手里的令牌都没记名。不补这一步，他们下次 ERP
 * 登录过期时会被 keepTokensFor 当成来历不明清掉，再输最后一次授权码。
 * 会话还活着时令牌就在这个人的浏览器里用着，记到他名下是最好的判断；
 * 万一记错，服务端照样按「令牌 + 这个人」核，打不开别人的信箱。
 *
 * 已经记了名的不动——那是验证时记下的，比这里的推断可靠。
 */
export function claimUnstampedTokens(employeeId: string) {
  const who = String(employeeId ?? '')
  if (!who || localStorage.getItem(OWNER)) return
  if (!currentToken() && !Object.keys(readMap()).length) return
  localStorage.setItem(OWNER, who)
}

function readMap(): Record<string, string> {
  try {
    const raw = localStorage.getItem(MAP)
    if (!raw) return {}
    const v = JSON.parse(raw) as unknown
    // 存进去的是我们自己写的东西，但它在 localStorage 里，谁都能改。
    // 解出来不是个对象就当没有——比让后面每一处都防一遍强。
    return v && typeof v === 'object' && !Array.isArray(v) ? (v as Record<string, string>) : {}
  } catch {
    return {}
  }
}

function writeMap(m: Record<string, string>) {
  localStorage.setItem(MAP, JSON.stringify(m))
}

/**
 * 记下服务端刚发下来的那一批令牌。
 *
 * 是**合并**不是覆盖：一个人可能在两个箱之间反复验证，后一次验证只会回
 * 当时还绑着的那些箱，覆盖会把前一次拿到的抹掉。
 */
export function saveTokens(list: MintedToken[]) {
  if (!list?.length) return
  const m = readMap()
  for (const t of list) {
    if (t?.accountId && t.token) m[String(t.accountId)] = t.token
  }
  writeMap(m)
  stampOwner()
}

/**
 * /api/mailbox/verify 回来的东西。字段名要和网关那边一字不差——
 * 见 services/gateway/internal/httpapi/mailunlock.go 里 writeUnlockJSON 的
 * 那张 map，以及 minted 结构体上的 json 标签。verifyResponse.test.ts
 * 拿 Go 源码对着这份类型逐个核，改名字会红。
 */
export interface VerifyResponse {
  /** 刚验的那个箱那一把。一个箱都没绑的人拿到的是「不限信箱」的通行证。 */
  token: string
  /** 这个人**每个箱**各一把。切换靠它，没有它切换就等于重新登录。 */
  tokens?: MintedToken[]
  /** 真正绑上/验过的是哪一个。 */
  accountId?: number | string
  email?: string
}

/**
 * 收下一次验证的结果。
 *
 * **必须走这一个函数。** 从前三个调用点各写各的：门那两处存了 tokens，
 * 而「填授权码」那一处（正式员工唯一走的那条）把 tokens 整个丢了——于是
 * mailUnlockTokens 那张表一直是空的，切换信箱时 useMailbox 一律返回 false，
 * 表现是「刚登录成功的第二个箱，一点就弹回登录页」。
 *
 * 一件事写在三个地方，坏掉的总是没人看的那一个。
 *
 * 返回刚验的那个箱 id，0 表示服务端没说（复验、或者一个箱都没绑）。
 */
export function adoptVerification(d: VerifyResponse): number {
  saveTokens(d.tokens ?? [])
  const acct = Number(d.accountId ?? 0)
  // 指向刚验的那个箱。它不在表里（旧后端还没发 tokens）就退回单数那一把，
  // 那正是换版本之前的行为。
  if (!(acct && useMailbox(acct)) && d.token) {
    localStorage.setItem(CURRENT, d.token)
    stampOwner()
  }
  return acct
}

/**
 * 打开邮箱页时，左侧该高亮哪个箱。
 *
 * 三个来源，优先级从高到低：
 *
 *  1. 地址栏里的 acct —— 后退/前进/别人分享的链接。它和令牌不一致时，
 *     切换那个 watch 会去换令牌，所以让它赢是对的。
 *  2. **此刻这把令牌开的那个箱**（/mailbox/lock-status 的 accountId）。
 *     这是数据实际来自哪个箱：网关只认令牌，不认参数。
 *  3. 默认箱。
 *
 * 第 2 条从前整个没读。表现是：从菜单点进 邮箱（地址栏没有 acct），高亮
 * 落到默认箱 A，而请求带的是上次留下的 B 的令牌——**左边高亮 A，右边列的
 * 是 B 的信**。接着在那儿点回复更糟：写信框的发件人跟着高亮走，于是「读 B
 * 收到的信、从 A 发出去」，正是按箱发信要消掉的那件事。
 *
 * 全是 0 就回 0，交给调用方去落默认箱。
 */
export function initialMailbox(from: {
  url?: number
  token?: number
  fallback?: number
}): number {
  return Number(from.url) || Number(from.token) || Number(from.fallback) || 0
}

/**
 * 切到这个信箱：把它那把令牌设成「此刻要发的那一把」。
 *
 * 返回 false 表示手上没有这个箱的令牌——刚退出过它，或者它是验证之后才
 * 绑上的。调用方据此把登录门重新摆出来。
 */
export function useMailbox(accountId: number): boolean {
  const tok = tokenForMailbox(accountId)
  if (!tok) return false
  localStorage.setItem(CURRENT, tok)
  return true
}

/** Read a mailbox proof for one request without switching the active mailbox. */
export function tokenForMailbox(accountId: number): string {
  const token = readMap()[String(accountId)]
  return typeof token === 'string' ? token : ''
}

/** 此刻要发出去的那一把。没有就是空串。 */
export function currentToken(): string {
  return localStorage.getItem(CURRENT) ?? ''
}

/**
 * 忘掉一个信箱的令牌——退出它之后调用。
 *
 * 顺带把 mailUnlock 换成剩下的任意一把：退出当前箱之后页面会切到别的箱，
 * 那时请求得带着能用的令牌。一把都不剩就清空，登录门自己会出来。
 */
export function forgetMailbox(accountId: number) {
  const m = readMap()
  const gone = m[String(accountId)]
  delete m[String(accountId)]
  writeMap(m)
  if (gone && currentToken() === gone) {
    const rest = Object.values(m)
    if (rest.length) localStorage.setItem(CURRENT, rest[0])
    else localStorage.removeItem(CURRENT)
  }
}

/**
 * 手上还开着的那些信箱。
 *
 * 写信框的发件人下拉用它筛：退出了 163 之后，163 不该还留在下拉里。留着的
 * 话「一个一个退出」只退了一半——读不到它的信，却还能以它的地址给客户写信。
 *
 * 服务端只能验「请求带的这把令牌开的是不是这个箱」，一个请求只带一把，所以
 * 这条口径落在浏览器这边。它挡的是日常路径，不是攻击者。
 */
export function unlockedMailboxes(): number[] {
  return Object.keys(readMap())
    .map(Number)
    .filter((n) => Number.isFinite(n) && n > 0)
}

/**
 * 搜索要跨的那些信箱，写成一个请求头的样子（X-Mail-Unlock-All）。
 *
 * 搜索问的是「那封信在哪儿」，所以范围是手上开着的**全部**箱，不是当前
 * 这一个。服务端不保存「这个人有哪些令牌」的索引（键里含令牌本身，反查
 * 不到），只能由持有者报上来——和「全部退出」同一个道理。
 *
 * 报上去的每一把服务端都会回 Redis 核对，所以这不是一句可以随便说的话：
 * 核不过的直接丢掉。退出过的箱，令牌在服务端已经死了，也就搜不到了。
 *
 * 上限和服务端的 maxUnlockTokensPerRequest 对齐。多报的会被那边截掉，
 * 这里先截是为了不去发一个几 KB 的请求头。
 */
const MAX_SEARCH_TOKENS = 32

export function searchScopeHeader(): string {
  return allTokens().slice(0, MAX_SEARCH_TOKENS).join(',')
}

/** 手上所有令牌，「全部退出」要把它们一起报给服务端撤掉。 */
export function allTokens(): string[] {
  const m = readMap()
  const cur = currentToken()
  const out = Object.values(m)
  // 当前那把可能是旧版本留下的、不在表里——一起报上去，不然它会活到过期。
  if (cur && !out.includes(cur)) out.push(cur)
  return out
}

/** 全清。「全部退出」和换人登录（keepTokensFor）用。 */
export function clearAll() {
  localStorage.removeItem(CURRENT)
  localStorage.removeItem(MAP)
}

/**
 * 信箱清单到了之后，当前该站在哪个箱上。
 *
 * 已选的箱在清单里就不动；没选过、或者选的箱**不是这个人的**，落到默认箱
 * （服务端按「默认排最前」返回，所以取第一个）。第二种情况是真会发生的：
 * 令牌里记的箱号来自服务端，8 月 31 日改版前的旧令牌现在会被读成 1 号箱，
 * 而 1 号箱多半不是他的——不落回去的话，他会卡在一个既不属于自己、也不在
 * 左栏里的空视图上，只能手动退出重进。
 *
 * 清单为空回 0。
 */
export function settleMailbox(current: number, boxes: { id: number }[]): number {
  if (!boxes.length) return 0
  return boxes.some((b) => b.id === current) ? current : boxes[0].id
}
