import { describe, expect, it } from 'vitest'
import { keepMoving, readHostActionError, readMoveResponse, stillMoving } from './mailHostAction'

describe('readMoveResponse', () => {
  it('全挪成了', () => {
    expect(readMoveResponse({ moved: 3 })).toEqual({ kind: 'moved', moved: 3 })
  })

  it('封数是字符串也认（int64 在 JSON 里是字符串）', () => {
    expect(readMoveResponse({ moved: '2', failedIds: [] })).toEqual({ kind: 'moved', moved: 2 })
  })

  it('有没挪成的：带上后端说的原因', () => {
    expect(
      readMoveResponse({ moved: 1, failedIds: ['7', '8'], failureReason: '邮箱服务器拒绝移动：quota exceeded' }),
    ).toEqual({ kind: 'partial', moved: 1, failed: 2, reason: '邮箱服务器拒绝移动：quota exceeded' })
  })

  it('老版本的后端不带原因：原因是空串，不是 undefined', () => {
    expect(readMoveResponse({ moved: 0, failedIds: ['7'] })).toEqual({
      kind: 'partial',
      moved: 0,
      failed: 1,
      reason: '',
    })
  })

  it('什么都没回也不炸', () => {
    expect(readMoveResponse(undefined)).toEqual({ kind: 'moved', moved: 0 })
  })
})

describe('readHostActionError', () => {
  // 页面只等这么久；到点放手时后台多半还在排队等邮箱服务器的连接，而它排到了
  // 就会做完。所以这不是「失败」——说成失败，人就会再拖一次。
  it('页面自己等到了头：还在做', () => {
    expect(readHostActionError({ code: 'ECONNABORTED', message: 'timeout of 55000ms exceeded' })).toEqual({
      kind: 'pending',
    })
    expect(readHostActionError({ code: 'ETIMEDOUT', message: 'timeout of 55000ms exceeded' })).toEqual({
      kind: 'pending',
    })
  })

  it('代理先等不及了（504）：也是还在做', () => {
    expect(readHostActionError({ message: 'Request failed with status code 504', response: { status: 504 } })).toEqual({
      kind: 'pending',
    })
  })

  // nginx 自己的错误页是一段 HTML。拦截器只认「响应体」不认它是不是信封，于是
  // 传到页面手里的是这段字符串本身，状态码已经不在了。
  it('代理的 504 错误页以字符串的样子到来', () => {
    const page = '<html>\r\n<head><title>504 Gateway Time-out</title></head>\r\n<body>…</body></html>'
    expect(readHostActionError(page)).toEqual({ kind: 'pending' })
  })

  it('后端明确说了不行：原因原样带出来', () => {
    expect(
      readHostActionError({ success: false, code: 'MAIL_FOLDER_NOT_EMPTY', message: '文件夹里还有 3 封信，先把它们移走再删' }),
    ).toEqual({ kind: 'refused', message: '文件夹里还有 3 封信，先把它们移走再删' })
  })

  it('后端说了不行但没给原因：算不知道，不编一句', () => {
    expect(readHostActionError({ success: false, code: 'INTERNAL' })).toEqual({ kind: 'unknown' })
  })

  it('别的代理错误页、断网、莫名其妙的东西：不知道做没做', () => {
    expect(readHostActionError('<html><head><title>502 Bad Gateway</title></head></html>')).toEqual({
      kind: 'unknown',
    })
    // 502 的错误页里带着一个含 504 的请求号：不能被读成「还在做」。
    expect(readHostActionError('<html><title>502 Bad Gateway</title><!-- req 7f504a --> ref 1504</html>')).toEqual({
      kind: 'unknown',
    })
    // 空响应体：状态码丢了，认不出，宁可说不知道。
    expect(readHostActionError('')).toEqual({ kind: 'unknown' })
    expect(readHostActionError({ code: 'ERR_NETWORK', message: 'Network Error' })).toEqual({ kind: 'unknown' })
    expect(readHostActionError(undefined)).toEqual({ kind: 'unknown' })
    expect(readHostActionError(null)).toEqual({ kind: 'unknown' })
  })
})

describe('stillMoving', () => {
  it('把正在挪的那几封从这一次里剔掉，剩下的照挪', () => {
    expect(stillMoving(['1', '2', '3'], ['2'])).toEqual({ fresh: ['1', '3'], busy: ['2'] })
  })

  it('全都在挪：这一次没有可挪的', () => {
    expect(stillMoving(['1', '2'], ['2', '1', '9'])).toEqual({ fresh: [], busy: ['1', '2'] })
  })

  it('没有在挪的：原样', () => {
    expect(stillMoving(['1'], [])).toEqual({ fresh: ['1'], busy: [] })
  })
})

describe('keepMoving', () => {
  // 等到了头、后台还在挪：信还在原处，标记不能摘——摘了就是请人再拖一次。
  it('还列在眼前的继续标着', () => {
    expect(keepMoving(['1', '2'], ['1', '2'], ['1', '2', '3'], false)).toEqual(['1', '2'])
  })

  it('挪完了、已经不在列表里的摘掉', () => {
    expect(keepMoving(['1', '2'], ['1', '2'], ['2', '3'], false)).toEqual(['2'])
  })

  it('别的请求还在挪的那几封不归这一次管', () => {
    expect(keepMoving(['1', '9'], ['1'], [], false)).toEqual(['9'])
  })

  it('最后一次回来看：不管在不在都摘，不能让一行永远灰着', () => {
    expect(keepMoving(['1', '2', '9'], ['1', '2'], ['1', '2'], true)).toEqual(['9'])
  })
})
