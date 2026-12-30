import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import zhMessages from '../locales/zh'
import enMessages from '../locales/en'
import esMessages from '../locales/es'
import {
  MAIL_PROVIDERS,
  PROVIDER_OTHER,
  providerByCode,
  providerForAddress,
  providerHintKey,
  providerNameKey,
  secretForSubmit,
} from './mailProviders'

const LOCALES = { zh: zhMessages, en: enMessages, es: esMessages } as const
type Lang = keyof typeof LOCALES
const LANGS = ['zh', 'en', 'es'] as const
/**
 * 中日韩文字，连同中文的标点（、。「」）和全角符号（，（）：）。英文和西语的
 * 词条里出现它，就是「先贴中文占个位」没换掉——或者字换了、标点忘了换。
 */
const CJK = /[\u3000-\u303f\u3400-\u9fff\uff00-\uffef]/

/** 按点号路径取一条词条；路上任何一层不存在就是 undefined。 */
function message(messages: unknown, key: string): unknown {
  return key.split('.').reduce<unknown>(
    (node, part) =>
      node && typeof node === 'object' ? (node as Record<string, unknown>)[part] : undefined,
    messages,
  )
}

function textIn(lang: Lang, key: string): string {
  const text = message(LOCALES[lang], key)
  return typeof text === 'string' ? text : ''
}
const nameIn = (lang: Lang, code: string): string => textIn(lang, providerNameKey(code))
const hintIn = (lang: Lang, code: string): string => textIn(lang, providerHintKey(code))

describe('mailProviders', () => {
  it('按地址后缀认得出个人邮箱', () => {
    expect(providerForAddress('me@gmail.com')?.code).toBe('gmail')
    expect(providerForAddress('me@163.com')?.code).toBe('netease163')
    expect(providerForAddress('me@QQ.com')?.code).toBe('qq')
    expect(providerForAddress('me@foxmail.com')?.code).toBe('qq')
    // 微软已经关掉了个人邮箱的密码登录（IMAP 服务器声明 LOGINDISABLED），
    // 绑不上的东西不该出现在下拉里。没有预设 = 走「其他」手填，那条路对
    // Outlook 同样绑不上，但至少不是一个骗人的选项。
    expect(providerForAddress('me@hotmail.com')).toBeNull()
  })

  it('认不出企业邮的域名，这是对的', () => {
    // sunrise.com 可能托管在 263、腾讯、阿里任何一家。猜错的代价是拿着
    // 凭据去登了另一家的服务器，而那个失败长得和「授权码错了」一样。
    expect(providerForAddress('me@sunrise.com')).toBeNull()
    expect(providerForAddress('nonsense')).toBeNull()
    expect(providerForAddress('me@')).toBeNull()
  })

  it('认不得的代号返回 null，不猜一个', () => {
    expect(providerByCode('does-not-exist')).toBeNull()
    expect(providerByCode('GMAIL')?.code).toBe('gmail')
  })

  it('每一家在三种语言里都有名字，也都有「去哪儿拿授权码」', () => {
    // 提示语是这份清单最有用的部分：员工卡住的地方从来不是「填哪个服务器」，
    // 是「授权码在哪儿开」。
    //
    // 三种语言都查：名字和提示从前是写死在清单里的中文，英文和西语界面下照样
    // 显示中文（#801：南美同事看到的就是一排读不懂的字）。这两样的键是按代号
    // 拼出来的，locales.test.ts 那条「页面用到的键都得有」只扫字面量、扫不到
    // 它们——所以这里按清单逐家去取，漏一条界面上就会原样显示键名。
    for (const p of MAIL_PROVIDERS) {
      for (const lang of LANGS) {
        expect(nameIn(lang, p.code), `${p.code} 的 ${lang} 名字`).not.toBe('')
        expect(hintIn(lang, p.code).length, `${p.code} 的 ${lang} 提示`).toBeGreaterThan(10)
      }
    }
  })

  it('英文和西语的名字、提示里不夹中文', () => {
    // 「先把中文贴进去占个位」是这类词条最常见的结局，而键齐不齐的检查看不出来。
    for (const p of MAIL_PROVIDERS) {
      for (const lang of ['en', 'es'] as const) {
        expect(nameIn(lang, p.code), `${p.code} 的 ${lang} 名字`).not.toMatch(CJK)
        expect(hintIn(lang, p.code), `${p.code} 的 ${lang} 提示`).not.toMatch(CJK)
      }
    }
  })

  it('同一种语言里没有两家重名', () => {
    // 下拉框里两行一模一样的字，人只能靠猜。
    for (const lang of LANGS) {
      const names = MAIL_PROVIDERS.map((p) => nameIn(lang, p.code))
      expect(new Set(names).size, `${lang}：${names.join(' / ')}`).toBe(names.length)
    }
  })

  it('词条和清单一一对应，没有多出来的', () => {
    // 反过来也查：删掉一家服务商而词条还留着，三份语言文件里就各躺着两条
    // 没人用的字。
    const codes = MAIL_PROVIDERS.map((p) => p.code).sort()
    for (const lang of LANGS) {
      for (const group of ['names', 'hints'] as const) {
        const entries = message(LOCALES[lang], `mailProviders.${group}`) as Record<string, unknown>
        expect(Object.keys(entries ?? {}).sort(), `${lang} 的 mailProviders.${group}`).toEqual(codes)
      }
    }
  })

  it('Gmail 的提示讲应用专用密码，不把人引向 Google 按钮', () => {
    // 「用 Google 登录」背后的 Google 应用只对登记过的账号开放，其余账号会被
    // Google 自己的页面挡下（#801）。对绝大多数人，能走通的是这个表单 + 应用
    // 专用密码；提示再写「推荐直接用 Google 登录」就是把人往墙上送。
    expect(hintIn('zh', 'gmail')).toContain('应用专用密码')
    expect(hintIn('zh', 'gmail')).not.toContain('用 Google 登录')
    expect(hintIn('en', 'gmail').toLowerCase()).toContain('app password')
    expect(hintIn('en', 'gmail')).not.toContain('Sign in with Google')
    expect(hintIn('es', 'gmail').toLowerCase()).toContain('contraseña de aplicación')
    expect(hintIn('es', 'gmail')).not.toContain('Iniciar sesión con Google')
    // 生成页的网址三种语言都给：Google 账号页里那个入口不好找，栏目名还改过。
    for (const lang of LANGS) {
      expect(hintIn(lang, 'gmail'), lang).toContain('myaccount.google.com/apppasswords')
    }
  })

  it('词条里没有 vue-i18n 会当成语法的字符', () => {
    // @ 是链接词条、{ } 是插值、| 是复数分支。提示里写一个邮箱地址当例子，
    // 界面上那一句就整条渲染失败。
    for (const p of MAIL_PROVIDERS) {
      for (const lang of LANGS) {
        expect(nameIn(lang, p.code) + hintIn(lang, p.code), `${p.code} / ${lang}`).not.toMatch(/[@{}|]/)
      }
    }
  })

  describe('secretForSubmit：提交前整理授权码', () => {
    // Google 显示应用专用密码时是四个字母一组、中间带空格的；人照着页面复制，
    // 贴进来就带着空格。密码本身是那 16 个字母——空格只是排版。
    it('Gmail：去掉里面所有的空白', () => {
      expect(secretForSubmit('gmail', 'me@gmail.com', 'abcd efgh ijkl mnop')).toBe('abcdefghijklmnop')
      // 从网页上复制下来的常常不是普通空格，而是不换行空格；首尾也可能带换行。
      expect(secretForSubmit('gmail', 'me@gmail.com', ' abcd\u00a0efgh\tijkl mnop\n')).toBe('abcdefghijklmnop')
    })

    it('没选服务商、但地址认得出是 Gmail：同样去掉', () => {
      // 服务端在这种情况下也是按地址后缀连 Gmail 的服务器（resolveHosts 第三条路）。
      expect(secretForSubmit('', 'me@gmail.com', 'abcd efgh ijkl mnop')).toBe('abcdefghijklmnop')
      expect(secretForSubmit('', 'Me@GoogleMail.com', 'abcd efgh')).toBe('abcdefgh')
    })

    it('公司自己的域名托管在 Google 上，手动选了 Gmail：同样去掉', () => {
      expect(secretForSubmit('gmail', 'me@sunrise.com', 'abcd efgh ijkl mnop')).toBe('abcdefghijklmnop')
    })

    it('别家一个字都不动——密码里的空格是密码的一部分', () => {
      expect(secretForSubmit('p263', 'me@sunrise.com', 'my pass word')).toBe('my pass word')
      expect(secretForSubmit('', 'me@sunrise.com', ' my pass word ')).toBe(' my pass word ')
      expect(secretForSubmit(PROVIDER_OTHER, 'me@sunrise.com', 'a b')).toBe('a b')
      // 人明确挑了别家，就算地址是 gmail.com 也听他的：连的不是 Google 的服务器。
      expect(secretForSubmit('qq', 'me@gmail.com', 'a b')).toBe('a b')
    })
  })

  describe('登录卡上跟着改的两句话', () => {
    // 这两句的键是字面量，「三种语言都有」已经由 locales.test.ts 看着；这里
    // 查的是那边不查的：译文里夹没夹中文、有没有会被当成语法的字符。
    const GATE_KEYS = ['mailGate.explain', 'mailGate.googleRegisteredOnly'] as const

    it('英文和西语不夹中文，三种语言都没有 vue-i18n 会当成语法的字符', () => {
      for (const key of GATE_KEYS) {
        for (const lang of LANGS) {
          const text = textIn(lang, key)
          expect(text.length, `${key} / ${lang}`).toBeGreaterThan(10)
          expect(text, `${key} / ${lang}`).not.toMatch(/[@{}|]/)
          if (lang !== 'zh') expect(text, `${key} / ${lang}`).not.toMatch(CJK)
        }
      }
    })

    it('Google 按钮下面那句不把登记说成「管理员」的事', () => {
      // 那份名单在平台自己的 Google 项目里（整个部署共用一个 Google 应用），
      // 客户公司的管理员加不了人。写成「管理员登记过的账号」，员工会去找自己
      // 公司的管理员，而对方什么也做不了。
      const key = 'mailGate.googleRegisteredOnly'
      expect(textIn('zh', key)).not.toContain('管理员')
      expect(textIn('en', key).toLowerCase()).not.toContain('administrator')
      expect(textIn('es', key).toLowerCase()).not.toContain('administrador')
    })
  })

  describe('MailboxCredentialsForm.vue 真的用上了这里的东西', () => {
    // .vue 在这个仓库里挂不起来测（没装 @vue/test-utils），所以读源码——和
    // 下面对服务端那张表的断言同一个路子。上面那些测试只证明函数是对的，
    // 证明不了表单调了它。
    const form = readFileSync(
      resolve(__dirname, '../components/MailboxCredentialsForm.vue'),
      'utf8',
    )

    it('发出去的是 secretForSubmit 整理过的授权码，不是输入框里的原文', () => {
      // 断言写成布尔值：直接 expect(form).toContain(...) 的话，红的时候会把
      // 整个组件源码吐到终端里。
      expect(
        form.includes('const code = secretForSubmit(provider.value, addr, secret.value)'),
        '提交前没有过 secretForSubmit',
      ).toBe(true)
      expect(/\bsecret: code,/.test(form), '请求体里的 secret 不是整理过的那个').toBe(true)
      expect(/\bsecret: secret\.value\b/.test(form), '请求体里发的是输入框原文').toBe(false)
    })

    it('地址是预填好的，也会先猜一次服务商', () => {
      // 首次登录时父组件直接把 ERP 登录邮箱传进来，人不用碰地址框。只在失焦
      // 和「地址后来变了」时才猜的话，预填着 gmail.com 的人看到的是空着的
      // 服务商、没有提示——而「Gmail 要填应用专用密码」正是他最需要的那句。
      // 顶格的一行 guessProvider() = 组件一建起来就调一次。
      expect(/^guessProvider\(\)$/m.test(form), '组件建起来时没有先猜一次服务商').toBe(true)
    })
  })

  // 代号必须和服务端那张表一字不差：真正连哪台服务器由服务端按 code 查表
  // 决定，对不上时服务端报「认不出这个邮件服务商」，员工在界面上挑了一家
  // 却绑不上，而前端这边什么都不知道。
  //
  // 读 Go 源码做断言，和网关那几条钉子测试同一个路子：这件事没有一个运行
  // 时的地方能一眼看出来，而两边各改一半不会让任何别的测试变红。
  it('代号和服务端那张表对得上', () => {
    const go = readFileSync(
      resolve(__dirname, '../../../services/mail/internal/app/mailproviders.go'),
      'utf8',
    )
    const serverCodes = new Set<string>()
    for (const m of go.matchAll(/^\t\tCode:\s*"([a-z0-9]+)"/gm)) serverCodes.add(m[1])
    for (const m of go.matchAll(/^\t\tCode:\s+"([a-z0-9]+)"/gm)) serverCodes.add(m[1])
    expect(serverCodes.size, '没能从 mailproviders.go 里读出代号，正则该跟着改')
      .toBeGreaterThan(5)

    for (const p of MAIL_PROVIDERS) {
      expect(serverCodes.has(p.code), `服务端不认得 ${p.code}——员工挑了会绑不上`)
        .toBe(true)
    }
    // 反过来也查：服务端有而前端没有的，员工根本挑不到。
    for (const code of serverCodes) {
      expect(
        MAIL_PROVIDERS.some((p) => p.code === code),
        `服务端有 ${code} 而清单里没有——员工挑不到这一家`,
      ).toBe(true)
    }
    expect(go.includes(`ProviderCodeOther = "${PROVIDER_OTHER}"`)).toBe(true)
  })
})
