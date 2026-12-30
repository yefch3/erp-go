// 邮件服务商在界面上的两样文字，三种语言各一份：
//   names  下拉框里显示的名字
//   hints  选中之后那句「授权码去哪儿开」
//
// 键就是服务商代号，和 lib/mailProviders.ts 那份清单一一对应——对不上
// mailProviders.test.ts 会红（清单里有而这里缺，界面上会原样显示键名）。
//
// 从前这两样都直接写在清单里，只有中文：英文和西语界面下，下拉框里是
// 「腾讯企业邮」「新浪邮箱」，底下的提示也是一行中文（#801）。线上的绑定
// 记录里看得见后果：有同事在 126、263、Gmail 之间来回试，哪个都读不懂。
//
// hints 里的菜单路径（「设置 → 客户端设置」）是照各家网页版的中文界面写的；
// 英文和西语里是意译，对方的英文界面未必一字不差，所以句子里同时说了要找
// 的是什么（开启 IMAP、生成授权码），不只报菜单名。Gmail 那条干脆不报菜单
// 名——Google 账号页的栏目改过名字——直接给生成页的网址。
//
// 文案里别用 @ { } | 这几个字符：vue-i18n 会把它们当语法解析。

export const mailProvidersZh = {
  names: {
    p263: '263 企业邮',
    tencent: '腾讯企业邮',
    ali: '阿里企业邮',
    netease: '网易企业邮',
    gmail: 'Gmail',
    qq: 'QQ 邮箱',
    netease163: '163 邮箱',
    netease126: '126 邮箱',
    sina: '新浪邮箱',
  },
  hints: {
    p263: '在 263 邮箱网页版「设置 → 客户端设置」里开启 IMAP，密码就是邮箱密码',
    tencent: '在企业邮网页版「设置 → 收发信设置」里开启 IMAP，并生成一个客户端专用密码',
    ali: '在阿里邮箱「设置 → 账户与安全」里开启 IMAP，用邮箱密码登录',
    netease: '在企业邮网页版「设置 → 客户端设置」里开启 IMAP，并生成客户端授权码',
    // 「用 Google 登录」那颗按钮背后的 Google 应用只对登记过的账号开放，
    // 所以这里讲的是人人都走得通的那条路，不再把人引向那颗按钮。
    gmail:
      'Google 账号的登录密码在这里登不上，要填「应用专用密码」：先给 Google 账号打开两步验证，再到 myaccount.google.com/apppasswords 生成一个（16 位字母），填到下面。以后改了 Google 密码，要重新生成一次。',
    qq: '在 QQ 邮箱「设置 → 账户」里开启 IMAP，会给你一串授权码；填授权码，不是 QQ 密码',
    netease163: '在 163 邮箱「设置 → POP3/SMTP/IMAP」里开启 IMAP，会给你一串授权码；填授权码，不是登录密码',
    netease126: '在 126 邮箱「设置 → POP3/SMTP/IMAP」里开启 IMAP，会给你一串授权码；填授权码，不是登录密码',
    sina: '在新浪邮箱「设置 → 客户端 POP/IMAP/SMTP」里开启 IMAP，并生成独立密码',
  },
}

export const mailProvidersEn = {
  names: {
    p263: '263 Enterprise Mail',
    tencent: 'Tencent Exmail',
    ali: 'Alibaba Mail (enterprise)',
    netease: 'NetEase Enterprise Mail',
    gmail: 'Gmail',
    qq: 'QQ Mail',
    netease163: '163 Mail (NetEase)',
    netease126: '126 Mail (NetEase)',
    sina: 'Sina Mail',
  },
  hints: {
    p263: 'In 263 webmail, open Settings → Client settings and turn on IMAP. The password is your mailbox password.',
    tencent: 'In Tencent Exmail webmail, open Settings → Sending and receiving, turn on IMAP, and generate a client-only password.',
    ali: 'In Alibaba Mail, open Settings → Account and security and turn on IMAP. Sign in with your mailbox password.',
    netease: 'In NetEase enterprise webmail, open Settings → Client settings, turn on IMAP, and generate a client authorisation code.',
    gmail:
      'Your Google sign-in password does not work here; an app password is needed. First turn on 2-Step Verification for your Google Account, then create an app password (16 letters) at myaccount.google.com/apppasswords and enter it below. After changing your Google password, create a new one.',
    qq: 'In QQ Mail, open Settings → Account and turn on IMAP; it gives you an authorisation code. Enter that code, not your QQ password.',
    netease163: 'In 163 Mail, open Settings → POP3/SMTP/IMAP and turn on IMAP; it gives you an authorisation code. Enter that code, not your sign-in password.',
    netease126: 'In 126 Mail, open Settings → POP3/SMTP/IMAP and turn on IMAP; it gives you an authorisation code. Enter that code, not your sign-in password.',
    sina: 'In Sina Mail, open Settings → Client POP/IMAP/SMTP, turn on IMAP, and generate a separate client password.',
  },
}

export const mailProvidersEs = {
  names: {
    p263: 'Correo empresarial 263',
    tencent: 'Tencent Exmail',
    ali: 'Alibaba Mail (empresas)',
    netease: 'Correo empresarial NetEase',
    gmail: 'Gmail',
    qq: 'QQ Mail',
    netease163: '163 Mail (NetEase)',
    netease126: '126 Mail (NetEase)',
    sina: 'Sina Mail',
  },
  hints: {
    p263: 'En el correo web de 263, abra Configuración → Configuración de clientes y active IMAP. La contraseña es la del buzón.',
    tencent: 'En el correo web de Tencent Exmail, abra Configuración → Envío y recepción, active IMAP y genere una contraseña exclusiva para clientes de correo.',
    ali: 'En Alibaba Mail, abra Configuración → Cuenta y seguridad y active IMAP. Entre con la contraseña del buzón.',
    netease: 'En el correo web empresarial de NetEase, abra Configuración → Configuración de clientes, active IMAP y genere un código de autorización para clientes.',
    gmail:
      'La contraseña con la que entra en Google no sirve aquí; hace falta una contraseña de aplicación. Primero active la verificación en dos pasos de su cuenta de Google; después cree una contraseña de aplicación (16 letras) en myaccount.google.com/apppasswords e introdúzcala abajo. Si cambia su contraseña de Google, cree una nueva.',
    qq: 'En QQ Mail, abra Configuración → Cuenta y active IMAP; le dará un código de autorización. Introduzca ese código, no su contraseña de QQ.',
    netease163: 'En 163 Mail, abra Configuración → POP3/SMTP/IMAP y active IMAP; le dará un código de autorización. Introduzca ese código, no su contraseña de acceso.',
    netease126: 'En 126 Mail, abra Configuración → POP3/SMTP/IMAP y active IMAP; le dará un código de autorización. Introduzca ese código, no su contraseña de acceso.',
    sina: 'En Sina Mail, abra Configuración → Cliente POP/IMAP/SMTP, active IMAP y genere una contraseña independiente.',
  },
}
