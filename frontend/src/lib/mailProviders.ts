// 邮件服务商清单：员工加邮箱时挑一个，服务器不用他填。
//
// **这份清单只管显示。** 真正连哪台服务器由服务端按 code 查它自己那张表
// （services/mail/internal/app/mailproviders.go）决定——主机名如果由前端发
// 上去，任何登录了的员工都能让邮件服务带着凭据去连任意 host:port。所以这里
// 的 code 必须和服务端那张表一字不差；对不上时服务端会当场报「认不出这个
// 邮件服务商」，而不是猜一个连上去。
//
// 之所以从 MailHostDialog.vue 搬出来：那个对话框是**管理员**配「一家公司
// 一套」服务器的地方，只有 iam:role:write 看得见。现在每个员工都要能给
// 自己加信箱，而且可能是别家服务商的（263 的公司里绑 Gmail），预设必须
// 出现在员工的表单上。
//
// 放在 lib/ 而不是留在 .vue 里，是因为 .vue 组件在这个仓库里没有任何单元
// 测试手段（没装 @vue/test-utils），留在里面就是零覆盖。
export interface MailProvider {
  /** 和服务端 mailproviders.go 共用的代号。名字和提示语按它去词条表里取。 */
  code: string
  /** 认得出来的地址后缀，只用来在员工输入地址后自动选中。 */
  domains?: readonly string[]
}

export const MAIL_PROVIDERS: readonly MailProvider[] = [
  { code: 'p263' },
  { code: 'tencent' },
  { code: 'ali' },
  { code: 'netease' },
  { code: 'gmail', domains: ['gmail.com', 'googlemail.com'] },
  { code: 'qq', domains: ['qq.com', 'vip.qq.com', 'foxmail.com'] },
  { code: 'netease163', domains: ['163.com'] },
  { code: 'netease126', domains: ['126.com'] },
  { code: 'sina', domains: ['sina.com', 'sina.cn'] },
] as const

/** 「都不是上面这些」：服务器由员工自己填。和服务端的 ProviderCodeOther 对应。 */
export const PROVIDER_OTHER = 'other'

/** Gmail 的代号。提交前整理授权码时要单独认它，见 secretForSubmit。 */
const PROVIDER_GMAIL = 'gmail'

/**
 * 按地址后缀猜服务商，猜不出来返回 null。
 *
 * 只对个人邮箱有用。企业邮用各家公司自己的域名，从 me@sunrise.com 看不出
 * 它托管在腾讯还是 263——那种情况留空，服务端会落回这家公司自己配的那套。
 */
export function providerForAddress(email: string): MailProvider | null {
  const at = email.lastIndexOf('@')
  if (at < 0) return null
  const domain = email.slice(at + 1).trim().toLowerCase()
  if (!domain) return null
  return MAIL_PROVIDERS.find((p) => p.domains?.includes(domain)) ?? null
}

/** 按代号取，认不得返回 null。 */
export function providerByCode(code: string): MailProvider | null {
  const want = code.trim().toLowerCase()
  return MAIL_PROVIDERS.find((p) => p.code === want) ?? null
}

/**
 * 这家在下拉框里显示的名字，在词条表里的键。
 *
 * 只拿清单里有的代号来取（遍历 MAIL_PROVIDERS，或者先过一遍 providerByCode）：
 * 认不得的代号没有词条，vue-i18n 会把键名原样显示出来。下面的
 * providerHintKey 同理。
 */
export function providerNameKey(code: string): string {
  return `mailProviders.names.${code}`
}

/**
 * 这家的「授权码去哪儿开」在词条表里的键。
 *
 * 这句话是这份清单最有用的部分——员工卡住的地方从来不是填哪个服务器，是
 * 授权码在哪儿开。
 */
export function providerHintKey(code: string): string {
  return `mailProviders.hints.${code}`
}

/**
 * 提交前整理一下授权码。**只有 Gmail 动**：把里面的空白全部去掉。
 *
 * Gmail 这条路只认「应用专用密码」，而 Google 显示它的时候是四个字母一组、
 * 中间带空格的。人照着页面复制，贴进来就带着空格（从网页上复制下来的还常常
 * 是不换行空格）。密码本身是那 16 个字母，空格只是排版——带着它登不登得上，
 * Google 的文档没说，而输错 5 次这个人要等 15 分钟才能再试。去掉就不用赌。
 *
 * **管得到的是两种情况**，对应服务端 resolveHosts 的第一条和第三条路：挑了
 * Gmail，听他的；没挑服务商，而地址后缀是 Gmail 的。这两种情况下服务端连的
 * 一定是 Google 的服务器，所以不会有「去过空格的密码发给了别家」这回事。
 *
 * **管不到的也是两种**，前端根本看不出来连的是 Google：选了「其他」、自己填
 * 了 Google 的服务器；没挑服务商、地址是公司自己的域名，而这家公司配的那套
 * 服务器恰好是 Google 的。这两种不动，和从前一样把空格原样发出去——不比从前
 * 差，只是没沾上这个好处。要一个不漏，得挪到服务端，等它定下来连的是哪台
 * 服务器之后再去。
 *
 * 别家一个字都不动：那里的空格可能就是密码的一部分。
 */
export function secretForSubmit(providerCode: string, email: string, secret: string): string {
  const code = providerCode.trim().toLowerCase() || providerForAddress(email)?.code || ''
  return code === PROVIDER_GMAIL ? secret.replace(/\s+/g, '') : secret
}

// 名字和提示语都不写在这里，走词条（locales/mailProviders.ts），三种语言各一份。
//
// 从前是写死在这份清单里的中文。当时的理由有两条，现在都不成立了：
//
// 一、拼出来的键没人看着。原来的写法是 t(`mailbox.presetNames.${p.key}`)，
// 而 locales.test.ts 只扫字面量形式的调用，模板字符串拼出来的键扫不到——加
// 一家服务商却漏了词条，测试全绿，界面上直接显示
// `mailbox.presetNames.outlook` 这串键名。这个仓库真出过这种事故。现在这个洞
// 由 mailProviders.test.ts 堵：按这份清单逐家、逐语言去取，漏一条就红，多
// 一条也红。
//
// 二、「服务商名本来也不翻译」。不对：「腾讯企业邮」「新浪邮箱」对不识中文的
// 同事就是一排认不出的字，底下那句提示更是（#801）。线上的绑定记录里看得
// 见：有人在 126、263、Gmail 之间来回试。
