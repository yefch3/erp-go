<!-- 左栏：每个信箱一棵可折叠的小树，文件夹长在它下面。

     照 Foxmail / Outlook 那个样子做的，而它之所以是那个样子，是因为**文件夹
     本来就属于某一个信箱**：「已发送」问的是"从这个地址发出去的"，「收件箱」
     问的是"寄到这个地址的"。从前左栏把文件夹摆在最上面、信箱摆在下面，等于
     让人先选动词再选主语——三个箱之后就答不上来"我现在看的已发送是谁的"。

     两个例外没有挂进树里，见 lib/mailFolders：待处理按人取、拒收名单按公司
     取，挂在某个箱底下就是在说一件不成立的事。 -->
<template>
  <nav class="rail-tree" :aria-label="t('mailGate.emailLabel')">
    <!-- 一个箱都没绑：树没有主语，文件夹平铺，人照样看得见这一页有什么。
         锁着时连这个也不画——那些路由全要解锁令牌，画出来点了也只是没反应。 -->
    <template v-if="!boxes.length && !locked">
      <button
        v-for="f in folders"
        :key="f.key"
        type="button"
        class="folder"
        :class="{ on: folder === f.key }"
        @click="emit('select', 0, f.key)"
      >
        <el-icon class="ficon"><component :is="f.icon" /></el-icon>
        <span class="fname">{{ t(`emails.folders.${f.key}`) }}</span>
        <!-- 这一支也要有数字。改版时漏掉过：从前那份平铺的清单每个人都看得到
             角标，而这条支路只画了图标和名字——一个箱都没绑、直接用通行证
             进来的人（MailboxGate 的 skipUnbound）于是看不见自己有几封草稿。 -->
        <span v-if="countOf(f.key) > 0" class="cnt">
          {{ countOf(f.key) > 99 ? '99+' : countOf(f.key) }}
        </span>
      </button>
    </template>

    <div v-for="b in boxes" :key="b.id" class="mbox-group">
      <!-- 一行三个动作：展开/收起、解绑、设为默认。所以是并排的按钮，不是
           一个按钮里套另一个——嵌套的可点击元素在 HTML 里是非法的，浏览器会
           把内层拆出去，而键盘和读屏软件对拆完的结果各有各的理解。 -->
      <div class="mbox-row" :class="{ on: modelValue === b.id }">
        <!-- **整行都能开合**，不是只有那颗三角。
             一颗 12px 的三角是个太小的靶子，而「点这一行」是人看到一棵树时
             的第一反应；把开合塞进箭头里，等于让人先瞄准再点。

             那切换信箱靠什么？靠点下面某个文件夹——那一下同时回答了「哪个箱」
             和「看什么」，比单点箱名多说了一半。右边那两颗（解绑、设为默认）
             是并排的兄弟按钮，不是套在里面的：嵌套的可点击元素在 HTML 里非法，
             浏览器会把内层拆出去，而键盘和读屏软件对拆完的结果各有各的理解。 -->
        <button
          class="mbox"
          type="button"
          :title="b.email"
          :aria-expanded="isOpen(b.id)"
          :aria-current="modelValue === b.id ? 'true' : undefined"
          @click="toggle(b.id)"
        >
          <el-icon class="caret" :class="{ open: isOpen(b.id) }"><CaretRight /></el-icon>
          <span
            class="mbox-dot"
            :class="{ bad: b.needsReauth, warn: !!b.lastError && !b.needsReauth, off: isLocked(b.id) }"
            :title="b.lastError || undefined"
          />
          <span class="mbox-name">{{ b.email }}</span>
          <!-- 未读角标。**当前这个箱不显示**：你正看着它，下面收件箱那一行
               已经把数字写出来了，再挂一个只是重复。它的用处是「另一个箱里
               有东西」——那才是需要一眼看见的。 -->
          <span v-if="b.unread > 0 && modelValue !== b.id" class="mbox-unread">
            {{ b.unread > 99 ? '99+' : b.unread }}
          </span>
          <!-- 已解绑：还在树里，因为历史邮件的入口就是这一行。标出来是为了
               人点进去看到「不能写信」时知道为什么。 -->
          <span v-if="b.unboundAt" class="mbox-tag mbox-off">{{ t('mailGate.unbound') }}</span>
          <!-- 主邮箱的标记压过「默认」：它分配下来就是默认的，再挂一个是重复；
               而「这是公司的、由管理员管」才是人需要知道的那一句。 -->
          <span
            v-else-if="b.kind === 'COMPANY'"
            class="mbox-tag mbox-company"
            :title="t('mailGate.companyMailboxHint')"
          >{{ t('mailGate.companyMailbox') }}</span>
          <span v-else-if="b.isDefault" class="mbox-tag">{{ t('mailGate.isDefault') }}</span>
        </button>
        <!-- 两个动作各占一格，**没有那个动作时留空格而不是不占位**。
             不留的话每行尾部宽度不一样（默认那行没有「设为默认」），名字那
             一列跟着长短不一，一排信箱看上去是歪的。

             空格用 span 不用透明按钮：opacity:0 的按钮照样可点，在触屏上就是
             一颗看不见的按钮盖在那儿。 -->
        <span class="mbox-actions">
          <!-- 解绑。**说清楚它不删邮件**——不说的话，一个只是想换邮箱的人会
               因为怕丢记录而不敢点，然后一直留着一个不用的箱。 -->
          <!-- 主邮箱没有这颗：它是公司的，收回由管理员做（服务端也拒，这里
               只是别让人点一个必然报错的按钮）。 -->
          <el-popconfirm
            v-if="!b.unboundAt && b.kind !== 'COMPANY'"
            :title="t('mailGate.unbindConfirm', { email: b.email })"
            width="280"
            @confirm="unbind(b)"
          >
            <template #reference>
              <el-button
                link
                class="mbox-act"
                :aria-label="t('mailGate.unbind')"
                :title="t('mailGate.unbind')"
              >
                <el-icon><SwitchButton /></el-icon>
              </el-button>
            </template>
          </el-popconfirm>
          <span v-else class="mbox-act" />

          <!-- 设为默认只在非默认的那几行上出现，而且要点两次才生效：它改的是
               「以后写信从哪个地址发出去」，而客户看到的发件人跟着变。

               是 el-button 而不是一个透明的 span：span 用键盘 tab 不到。 -->
          <el-popconfirm
            v-if="!b.isDefault && !b.unboundAt"
            :title="t('mailGate.setDefault')"
            @confirm="setDefault(b)"
          >
            <template #reference>
              <el-button
                link
                class="mbox-act"
                :aria-label="t('mailGate.setDefault')"
                :title="t('mailGate.setDefault')"
              >
                <el-icon><Star /></el-icon>
              </el-button>
            </template>
          </el-popconfirm>
          <span v-else class="mbox-act" />
        </span>
      </div>

      <div v-if="isOpen(b.id)" class="mbox-folders">
        <!-- 还没登录这个箱：**不列那八个文件夹**。列了也点不进去，而一排
             点不动的文件夹看着就是坏了。给一行说清楚该做什么的。 -->
        <button
          v-if="isLocked(b.id)"
          type="button"
          class="folder sub locked"
          @click="emit('update:modelValue', b.id)"
        >
<span class="fold-caret" aria-hidden="true" />
          <span class="ficon">🔒</span>
          <span class="fname">{{ t('mailGate.signInToRead') }}</span>
        </button>
        <!-- 同一级别：固定视图和自建文件夹一个列表，顺序和取舍在 lib/mailFolders
             的 mailboxRail 里。固定视图用文案，自建的用服务器上的名字；能改名
             删除的只有自建的。 -->
        <template v-for="item in railFor(b.id)" v-else :key="item.key">
          <!-- 哪几格接得住由 dropTargetFor 说了算（收件箱、垃圾邮件、回收站、
               归档接，已发送/草稿箱/星标不接，各自的理由写在那儿）。这里
               一律挂上监听，接不接由它回 null 决定——把判断散到模板里，
               下次加一格就又要在两处改。 -->
          <button
            v-if="!item.name"
            type="button"
            class="folder sub"
            :class="{
              on: modelValue === b.id && folder === item.key,
              droppable: canDrop(b.id, item),
              over: over === `${b.id}:${item.key}`,
            }"
            :title="item.hostName"
            @click="emit('select', b.id, item.key)"
            @dragover="onDragOver(b.id, item, $event)"
            @dragleave="onDragLeave(b.id, item)"
            @drop="onDrop(b.id, item, $event)"
          >
            <!-- 三角那一格的空位。固定视图没有层级，但**要占同样的宽**：
                 不占的话它们的图标比底下那棵树往左挪一格，看着像自建文件夹
                 全是它们的下级。 -->
            <span class="fold-caret" aria-hidden="true" />
            <el-icon class="ficon"><component :is="item.icon" /></el-icon>
            <span class="fname">{{ t(`emails.folders.${item.key}`) }}</span>
            <!-- 数字只给当前这个箱：别的箱的分文件夹计数服务端没给，
                 编一个出来比空着坏得多。 -->
            <span v-if="modelValue === b.id && countOf(item.key) > 0" class="cnt">
              {{ countOf(item.key) > 99 ? '99+' : countOf(item.key) }}
            </span>
          </button>
          <!-- 服务器自带、ERP 不认得的（病毒文件夹、其他文件夹）：能点进去看信，
               但它不是用户建的，没有改名删除。 -->
          <button
            v-else-if="!item.custom"
            type="button"
            class="folder sub"
            :class="{
              on: modelValue === b.id && folder === item.key,
              droppable: canDrop(b.id, item),
              over: over === `${b.id}:${item.key}`,
            }"
            :title="item.hostName"
            @click="emit('select', b.id, item.key)"
            @dragover="onDragOver(b.id, item, $event)"
            @dragleave="onDragLeave(b.id, item)"
            @drop="onDrop(b.id, item, $event)"
          >
            <span class="fold-caret" aria-hidden="true" />
            <el-icon class="ficon"><Folder /></el-icon>
            <span class="fname">{{ item.name }}</span>
          </button>
          <div
            v-else
            class="folder sub custom"
            :class="{
              on: modelValue === b.id && folder === item.key,
              droppable: canDrop(b.id, item),
              over: over === `${b.id}:${item.key}`,
              child: (item.depth ?? 0) > 0,
            }"
            :style="indent(item)"
            @dragover="onDragOver(b.id, item, $event)"
            @dragleave="onDragLeave(b.id, item)"
            @drop="onDrop(b.id, item, $event)"
          >
            <!-- 三角只给**真有子文件夹**的那几行：给每一行都画一个，等于在说
                 每一行底下都有东西，点开却是空的。没有子的那几行占一个同样
                 宽的空格——不占的话同一级的名字左右对不齐。

                 它是一颗独立的按钮，不是套在下面那颗里：嵌套的可点击元素在
                 HTML 里非法（这一栏别处也踩过），而且「开合」和「进这个
                 文件夹」本来就是两件事——Foxmail、Outlook 也是分开的。 -->
            <button
              v-if="item.hasChildren"
              type="button"
              class="fold-caret"
              :aria-expanded="!isShut(b.id, item.key)"
              :title="t(isShut(b.id, item.key) ? 'mailGate.expandFolder' : 'mailGate.collapseFolder')"
              @click.stop="toggleFolder(b.id, item.key)"
            >
              <el-icon class="caret" :class="{ open: !isShut(b.id, item.key) }"><CaretRight /></el-icon>
            </button>
            <span v-else class="fold-caret" aria-hidden="true" />
            <button type="button" class="custom-main" :title="item.hostName" @click="emit('select', b.id, item.key)">
              <!-- 打开着的父文件夹画成翻开的那个图标，收起来就是合上的。
                   和三角说的是同一件事，说两遍是有意的：三角只有 12px，
                   而图标是这一行上第一眼看到的东西。 -->
              <el-icon class="ficon">
                <FolderOpened v-if="item.hasChildren && !isShut(b.id, item.key)" />
                <Folder v-else />
              </el-icon>
              <span class="fname">{{ item.name }}</span>
            </button>
            <span class="custom-acts">
              <!-- 在这个文件夹**底下**再建一个。放在这一行上而不是做成一个
                   带「上级」下拉的对话框：想建在哪儿，人手正指着那一行。
                   Foxmail、Outlook 右键菜单里的「新建子文件夹」也是这个位置。 -->
              <button type="button" class="custom-act" :title="t('mailGate.newSubfolder')" @click.stop="emit('createFolder', b.id, item.folder!.id)">＋</button>
              <button type="button" class="custom-act" :title="t('mailGate.renameFolder')" @click.stop="emit('renameFolder', item.folder!)">✎</button>
              <button type="button" class="custom-act" :title="t('mailGate.deleteFolder')" @click.stop="emit('deleteFolder', item.folder!)">✕</button>
            </span>
          </div>
        </template>
        <template v-if="!isLocked(b.id)">
          <button type="button" class="folder sub new-folder" @click="emit('createFolder', b.id)">
<span class="fold-caret" aria-hidden="true" />
            <span class="ficon">＋</span>
            <span class="fname">{{ t('mailGate.newFolder') }}</span>
          </button>
          <!-- 发完信要不要我们自己往这个箱的已发送里留一份。
               有些服务器自己会存（263 后台那个「保存客户端发信」、Gmail 一直
               会），两边都存就是客户邮箱里两封一模一样的信。这件事协议里问不
               出来，只能让用的人说——Outlook / Foxmail / Apple Mail 也都是给
               一个开关，不是替人猜。 -->
          <label class="folder sub keep-copy" :title="t('mailGate.keepSentCopyHint')">
            <span class="fold-caret" aria-hidden="true" />
            <el-checkbox
              :model-value="b.keepSentCopy"
              @change="setKeepSentCopy(b, $event as boolean)"
            />
            <span class="fname">{{ t('mailGate.keepSentCopy') }}</span>
          </label>
        </template>
      </div>
    </div>

    <el-button v-if="canAdd" link class="mbox-add" @click="adding = true">
      ＋ {{ t('mailGate.addMailbox') }}
    </el-button>

    <!-- 不跟信箱走的那一个（拒收名单）。**不给它一行标题**：那行字比它
         要解释的东西还长，而它到底为什么在树外面，说明留在 title 里——
         鼠标停上去看得到，平时不占地方。位置本身已经在说这件事了：它没有
         缩进到任何一个信箱底下，和上面隔着一条线。 -->
    <div v-if="boxes.length && shared.length && !locked" class="shared">
      <button
        v-for="f in shared"
        :key="f.key"
        type="button"
        class="folder"
        :class="{ on: folder === f.key }"
        :title="t('mailGate.sharedFoldersHint')"
        @click="emit('select', 0, f.key)"
      >
        <el-icon class="ficon"><component :is="f.icon" /></el-icon>
        <span class="fname">{{ t(`emails.folders.${f.key}`) }}</span>
        <span v-if="countOf(f.key) > 0" class="cnt">
          {{ countOf(f.key) > 99 ? '99+' : countOf(f.key) }}
        </span>
      </button>
    </div>

    <!-- 员工邮箱监管（老板端）。**不挂在任何一个信箱底下**，也不是文件夹：
         它看的是别人的信箱，和这棵树上的东西不是一类。所以摆在最底下、
         和上面隔开，点了是换一页，不是换一个文件夹。

         只有拿着 mail:supervision:read 的人看得见。看不见不等于拦得住——
         真正拦住的是网关那条权限，这里只是别让人看见一个点了会被拒的入口。 -->
    <button
      v-if="canSupervise"
      type="button"
      class="folder supervise"
      :title="t('mailGate.superviseHint')"
      @click="emit('supervise')"
    >
      <span class="fold-caret" aria-hidden="true" />
      <el-icon class="ficon"><User /></el-icon>
      <span class="fname">{{ t('mailGate.supervise') }}</span>
    </button>

    <!-- append-to-body：这个弹窗开在左侧栏里，而 .rail 是 position: sticky，
         sticky 自成一个层叠上下文——弹窗生在里面就爬不到右边的邮件列表上面
         去，表现是「点了添加邮箱，弹窗被列表盖住只露出个标题」。

         同一个栏里的 MailSignatureDialog 和 MailTemplatesDialog 早就带着这个
         属性，注释里写的就是这件事。 -->
    <el-dialog
      v-model="adding"
      :title="t('mailGate.addMailboxTitle')"
      width="min(440px, 94vw)"
      append-to-body
    >
      <MailboxCredentialsForm
        :submit-label="t('mailGate.addMailbox')"
        @bound="onAdded"
      />
    </el-dialog>
  </nav>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { get, post } from '../api'
import { CaretRight, Star, SwitchButton, Folder, FolderOpened, User } from '@element-plus/icons-vue'
import MailboxCredentialsForm from './MailboxCredentialsForm.vue'
import { adoptVerification, unlockedMailboxes, type VerifyResponse } from '../lib/mailUnlock'
import { canDropInto, dropTargetFor, type DropTarget } from '../lib/dragMails'
import {
  expandedAfterSwitch,
  parseCollapsedFolders,
  parseExpanded,
  splitFolders,
  toggleExpanded,
  revealPathTo,
  toggleFolderCollapse,
  visibleRail,
  type FolderDef, mailboxRail } from '../lib/mailFolders'
import type { CustomFolder, RailItem } from '../lib/mailFolders'

export interface Mailbox {
  id: number
  email: string
  isDefault: boolean
  lastError: string
  needsReauth: boolean
  /** 这个箱里有多少封没读。切换的理由就是它。 */
  unread: number
  /** 解绑时间，空表示还绑着。解绑的箱只能看历史，不能收发。 */
  unboundAt: string
  /**
   * 这个箱归谁：PERSONAL = 自己绑的；COMPANY = 管理员分配的主邮箱——没有
   * 「解绑」，改不了密码，登录 ERP 就开着。不给的老服务端按 PERSONAL 看。
   */
  kind?: string
  /**
   * 发完信我们要不要自己往这个箱的已发送里留一份。
   *
   * 服务端给的是**解析后的结果**：没人表过态时它等于按主机猜出来的那个值，
   * 所以这个勾显示的永远是「实际会发生什么」，而不是一个空。
   */
  keepSentCopy: boolean
}

const props = defineProps<{
  modelValue: number
  canAdd: boolean
  /** 现在停在哪个文件夹。 */
  folder: string
  /** 全部文件夹，带图标。拆成「跟信箱走的」和「不跟的」在 lib/mailFolders。 */
  folders: FolderDef[]
  /** 当前这个信箱各文件夹的数字。别的箱没有，所以只给当前那个用。 */
  counts: Record<string, number>
  /** 令牌变了的信号（解锁、退出、全部退出各拨一次）——localStorage 变化 Vue 看不见。 */
  tokensVersion: number
  /** 当前这个箱锁着没有。锁着时不画点不动的文件夹。 */
  locked: boolean
  /** 每个信箱在服务器上的全部文件夹（带角色）。由页面拉取，这里只画。 */
  hostFolders: Record<number, CustomFolder[]>
  /**
   * 正在被拖的那几封分别属于哪些信箱。空数组 = 现在没在拖。
   *
   * 只有**同一个箱**的文件夹接得住：一封 A 箱的信挪不进 B 箱的文件夹，
   * 服务端会拒（mailmove.go 里那条 target.accountID != it.accountID）。
   * 与其让人拖过去再看到一条失败提示，不如那一格干脆不亮。
   */
  dragAccounts?: number[]
  /** 这个人能不能看员工邮箱监管。看不见不等于拦得住，真正拦住的是网关。 */
  canSupervise?: boolean
}>()
const emit = defineEmits<{
  'update:modelValue': [number]
  /** 点了某个信箱下的某个文件夹。0 = 不跟信箱走的那两个。 */
  select: [number, string]
  /** 信箱清单变了（新绑了一个、换了默认），页面要跟着重新取列表。 */
  changed: [Mailbox[]]
  /**
   * 这个箱的文件夹清单要用了，页面去取。
   *
   * **每个箱都要自己那一份**：左栏上每个展开的箱都在画自己的文件夹，而
   * 页面从前只给「当前那个箱」取过。别的箱展开之后画出来的是一份**残缺
   * 的清单**——自建文件夹一个都没有，连「已归档」也不见了（那一行要靠
   * 服务器上真有归档文件夹才画），而它看着和完整的一模一样。
   * 2026-09-18 报的就是这个：263 网页版上好好的「测试文件夹1」，在 ERP
   * 左栏里没了。
   */
  needFolders: [number]
  /** 点了「员工邮箱」。页面把它变成一次跳转。 */
  supervise: []
  /** 刚收下一批新令牌。页面据此重算「哪些箱还开着」。 */
  added: []
  /** 自建文件夹的增删改：输入框和确认框都在页面那边，这里只发信号。 */
  // 建在哪个信箱里、哪个文件夹底下（不给就是顶层）。
  createFolder: [accountId: number, parentId?: number]
  renameFolder: [folder: CustomFolder]
  deleteFolder: [folder: CustomFolder]
  /** 把拖着的那几封放进这一格。做什么由 DropTarget 说（挪 or 标）。 */
  dropMails: [accountId: number, target: DropTarget]
}>()

const { t } = useI18n()
const boxes = ref<Mailbox[]>([])
const adding = ref(false)

// -------------------------------------------------------------- 接住拖拽

/**
 * 子文件夹往右缩一格。层级是服务器上真的层级（见 lib/mailFolders）。
 *
 * 缩进加在外层那一格上，而行里那颗按钮自己已经有 22px 的左内边距（图标和
 * 文字的起点）——所以这里只出「比上一级多缩多少」，不重复那 22px。
 */
function indent(item: RailItem) {
  // 最多缩四级。这一栏只有两百来像素，再深就只剩省略号了——真要看清楚，
  // 这一栏本身是能拖宽的。
  //
  // 一级 16px，正好是一颗三角的宽：孩子的三角落在父亲图标的正下方，
  // 「谁在谁底下」不用数像素就看得出来。
  const depth = Math.min(item.depth ?? 0, 4)
  // 顶层也要 8px：那是别的行（.folder.sub）的左内边距，自建文件夹的行自己
  // 把 padding 清成 0 了，不补上就比上面那些往左顶出去一截。
  return { paddingLeft: `${8 + depth * 16}px` }
}

/** 光标此刻停在哪一格上。`${accountId}:${folderId}`，空串 = 不在任何一格上。 */
const over = ref('')

/** 这个信箱的这一格，放下之后要做什么。null = 不接。规则见 lib/dragMails。 */
function targetOf(accountId: number, item: RailItem): DropTarget | null {
  if (!canDropInto(props.dragAccounts ?? [], accountId)) return null
  return dropTargetFor(item.key, {
    folderId: item.folder?.id,
    // 左栏那个「垃圾邮件」是固定视图，不带 id：从这个箱的文件夹清单里按
    // 角色找出真正的那个。服务器没有垃圾箱的账号找不到，那一格就不接。
    junkFolderId: (props.hostFolders[accountId] ?? []).find((f) => f.role === 'JUNK')?.id,
  })
}

const canDrop = (accountId: number, item: RailItem) => targetOf(accountId, item) !== null

const dropKey = (accountId: number, key: string) => `${accountId}:${key}`

function onDragOver(accountId: number, item: RailItem, ev: DragEvent) {
  if (!canDrop(accountId, item)) return
  // preventDefault 才算「我接」——不调用的话浏览器一律当成不接，光标是禁止符。
  ev.preventDefault()
  if (ev.dataTransfer) ev.dataTransfer.dropEffect = 'move'
  over.value = dropKey(accountId, item.key)
}

function onDragLeave(accountId: number, item: RailItem) {
  if (over.value === dropKey(accountId, item.key)) over.value = ''
}

function onDrop(accountId: number, item: RailItem, ev: DragEvent) {
  over.value = ''
  const target = targetOf(accountId, item)
  if (!target) return
  ev.preventDefault()
  emit('dropMails', accountId, target)
}

const split = computed(() => splitFolders(props.folders))
const perMailbox = computed(() => split.value.perMailbox)
function railFor(accountId: number) {
  return visibleRail(mailboxRail(perMailbox.value, props.hostFolders[accountId] ?? []), shutIn(accountId))
}

// ------------------------------------------------ 父文件夹的收起与展开
//
// 记的是收起来的那几个（默认全展开，和从前看到的一样）。存的键带信箱号：
// 两个箱底下可以有同名的文件夹，只记名字的话收起一个会连另一个箱的一起收。
const COLLAPSED_KEY = 'mail.collapsedFolders'
const collapsedFolders = ref<string[]>(parseCollapsedFolders(localStorage.getItem(COLLAPSED_KEY)))
const shutKey = (accountId: number, key: string) => `${accountId}:${key}`

function shutIn(accountId: number): string[] {
  const prefix = `${accountId}:`
  return collapsedFolders.value.filter((k) => k.startsWith(prefix)).map((k) => k.slice(prefix.length))
}
function isShut(accountId: number, key: string): boolean {
  return collapsedFolders.value.includes(shutKey(accountId, key))
}
function persistCollapsed() {
  try {
    localStorage.setItem(COLLAPSED_KEY, JSON.stringify(collapsedFolders.value))
  } catch {
    // 无痕模式记不住而已，不该连折叠都不让用。
  }
}
function toggleFolder(accountId: number, key: string) {
  collapsedFolders.value = toggleFolderCollapse(collapsedFolders.value, shutKey(accountId, key))
  persistCollapsed()
}

// 换到某个文件夹（点左栏、开书签、地址栏回退）：它头上收着的几级一起放开，
// 否则人点进一个看不见的文件夹，左栏上没有任何地方说「你在这儿」。
// 文件夹清单是异步拉的，所以它到了也要再算一次——immediate 让第一次进来
// 就算上。
watch(
  () => [props.modelValue, props.folder, props.hostFolders[props.modelValue]] as const,
  ([id, key]) => {
    if (!id || !key || collapsedFolders.value.length === 0) return
    const items = mailboxRail(perMailbox.value, props.hostFolders[id] ?? [])
    const keep = new Set(revealPathTo(shutIn(id), items, key))
    const prefix = `${id}:`
    const next = collapsedFolders.value.filter(
      (k) => !k.startsWith(prefix) || keep.has(k.slice(prefix.length)),
    )
    if (next.length !== collapsedFolders.value.length) {
      collapsedFolders.value = next
      persistCollapsed()
    }
  },
  { immediate: true },
)
const shared = computed(() => split.value.shared)

function countOf(key: string): number {
  return Number(props.counts?.[key] ?? 0)
}

// ---------------------------------------------------------------- 开合

const EXPANDED_KEY = 'mail.expandedMailboxes'
const expanded = ref<number[]>(parseExpanded(localStorage.getItem(EXPANDED_KEY)))

function persist() {
  localStorage.setItem(EXPANDED_KEY, JSON.stringify(expanded.value))
}
function isOpen(id: number) {
  return expanded.value.includes(id)
}
function toggle(id: number) {
  expanded.value = toggleExpanded(expanded.value, id)
  persist()
  // 展开才要：收着的那个箱，它的文件夹一行都不画，取回来也没处放。
  if (isOpen(id)) emit('needFolders', id)
}
// 切过去的那个一定展开：要读它，不能让人再点一下才看得见文件夹。
watch(
  () => props.modelValue,
  (id) => {
    if (!id) return
    const next = expandedAfterSwitch(expanded.value, id)
    if (next.length !== expanded.value.length) {
      expanded.value = next
      persist()
    }
  },
  { immediate: true },
)

// 哪些箱手上还有令牌。localStorage 变化 Vue 看不见，靠 tokensVersion 拨一下。
const openIds = computed(() => {
  void props.tokensVersion
  return new Set(unlockedMailboxes())
})
function isLocked(id: number) {
  return !openIds.value.has(id)
}

// ---------------------------------------------------------------- 数据

async function load() {
  const d = await get<{ accounts?: Mailbox[] }>('/my-mailboxes')
  // 服务端按「默认排最前」返回，这个顺序就是"用哪个箱发信"的答案，
  // 不要在前端再排一次。
  boxes.value = (d.accounts ?? []).map((a) => ({
    id: Number(a.id ?? 0),
    email: a.email ?? '',
    isDefault: !!a.isDefault,
    lastError: a.lastError ?? '',
    needsReauth: !!a.needsReauth,
    // protojson 把 int64 打成字符串，普通 JSON 打成数字。两条路都过一遍
    // Number——这个仓库为同一件事已经踩过一次（见 excelQuota.test.ts）。
    unread: Number(a.unread ?? 0),
    unboundAt: a.unboundAt ?? '',
    // 服务端给的是解析后的结果，没表过态时它已经等于按主机猜出来的值。
    // 缺字段时退回 true：这是「我们自己存一份」，也就是安全的那一侧——
    // 猜错这边是多一封能删掉的信，猜错另一边是已发送空掉。
    keepSentCopy: a.keepSentCopy ?? true,
  }))
  emit('changed', boxes.value)
  // 上次留下的展开状态是从 localStorage 读的，所以清单一到就可能有好几个
  // 箱是开着的。它们各自的文件夹现在就要。
  for (const b of boxes.value) {
    if (isOpen(b.id)) emit('needFolders', b.id)
  }
}

onMounted(load)

async function unbind(b: Mailbox) {
  await post('/my-mailboxes/unbind', { accountId: b.id })
  ElMessage.success(t('mailGate.unbindDone', { email: b.email }))
  await load()
  // 解的是当前正看着的那个：切到剩下的第一个。留在原地的话，右边列的是一个
  // 不能写信的箱，而左边看不出为什么。
  if (b.id === props.modelValue) {
    const rest = boxes.value.filter((x) => !x.unboundAt)
    if (rest.length) emit('update:modelValue', rest[0].id)
  }
}

async function setDefault(b: Mailbox) {
  await post('/my-mailboxes/default', { accountId: b.id })
  ElMessage.success(t('mailGate.setDefaultDone', { email: b.email }))
  await load()
}

// 关掉 = 「这个箱的服务器自己会存，你别再存一份」。
//
// 不做二次确认：两个方向都是正当选择，而且都能立刻改回来。关错了的代价
// （已发送空掉）由发信后那条空副本检查兜着，不靠一个弹窗拦。
async function setKeepSentCopy(b: Mailbox, keep: boolean) {
  await post('/my-mailboxes/keep-sent-copy', { accountId: String(b.id), keep })
  ElMessage.success(t(keep ? 'mailGate.keepSentCopyOn' : 'mailGate.keepSentCopyOff', { email: b.email }))
  await load()
}

async function onAdded(d: VerifyResponse) {
  adding.value = false
  // **先收令牌，再切过去。** 漏了这一步的表现是：刚添加成功的那个箱，
  // 一点就弹回邮箱登录页——它确实绑上了，只是浏览器手上没有它那把令牌，
  // 而切换恰恰是拿令牌换的。
  const acct = adoptVerification(d)
  ElMessage.success(t('mailGate.addMailboxDone', { email: d.email }))
  await load()
  emit('added')
  // 绑完直接切过去：人刚填完一个地址，想看的就是它。
  if (acct) emit('update:modelValue', acct)
}

defineExpose({ reload: load })
</script>

<style scoped>
.rail-tree {
  display: block;
}

/* ------------------------------------------------------------- 信箱那一行 */

.mbox-group + .mbox-group {
  margin-top: 2px;
}
.mbox-row {
  display: flex;
  align-items: center;
  border-radius: var(--mail-pill, 6px);
}
.mbox-row:hover {
  background: var(--el-fill-color-light);
}
.mbox-row.on {
  background: var(--el-color-primary-light-9);
}
.mbox-row.on .mbox {
  color: var(--el-color-primary);
  font-weight: 600;
}
.mbox {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 1;
  min-width: 0;
  /* 左 6px：三角自己占 12px 宽，加起来和 .folder 的 12px 缩进对得上。 */
  padding: 6px 4px 6px 6px;
  border: none;
  border-radius: var(--mail-pill, 6px);
  background: transparent;
  font-size: 13px;
  color: var(--el-text-color-primary);
  /* 同 .folder：这一栏是导航，不是一排按钮。 */
  cursor: default;
  text-align: left;
}
.mbox:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
}
/* 三角转 90 度表示展开。transform 而不是换字符：换字符会让那一格的宽度跟着
   字形变，一排信箱的名字左边缘就对不齐了。 */
.caret {
  flex: none;
  width: 12px;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
  transition: transform var(--mail-fast, 0.15s) var(--mail-ease, ease);
}
.caret.open {
  transform: rotate(90deg);
}
.mbox-dot {
  flex: none;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--el-color-success);
}
/* 这个箱最近一次收发出过错。红点比一句横幅省地方，鼠标停上去看得到地址，
   点进去才是完整的错误——多信箱之后横幅说不清是哪个箱在报错。
   红 = 授权码被拒，得重新登录；黄 = 服务器暂时连不上，会自己重试。
   和横幅的规矩一致（lib/syncBanner）：不能横幅说"不用重登"、旁边却亮着红点。 */
.mbox-dot.bad {
  background: var(--el-color-danger);
}
.mbox-dot.warn {
  background: var(--el-color-warning);
}
/* 自建文件夹那一行：主体是按钮，右边两个小动作只在悬停时露出来。 */
.folder.custom {
  display: flex;
  align-items: center;
  padding: 0;
}

/* 拖拽时：能接的那几格轻轻标一下，光标停在哪一格上那一格实心。
   两档而不是一档：只标"停在哪儿"的话，人拖起来要挨个试才知道哪些能放；
   只标"哪些能放"的话，又看不出手上这一下会落在哪儿。 */
.folder.droppable {
  outline: 1px dashed var(--el-color-primary-light-5);
  outline-offset: -2px;
}
.folder.over {
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
  background: var(--el-color-primary-light-9);
}
/* 里面的按钮和图标不接拖：它们是 .folder 的子元素，光标压到它们身上时
   dragleave 会在父元素上触发一次，高亮就闪。 */
.folder.droppable *,
.folder.over * {
  pointer-events: none;
}
/* 三角那一格。**没有子文件夹的那几行也占**：不占的话同一级的名字左右
   对不齐，一栏文件夹看着是歪的。 */
.fold-caret {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 100%;
  padding: 0;
  border: 0;
  background: none;
  cursor: pointer;
}
button.fold-caret:hover .caret {
  color: var(--el-color-primary);
}
.custom-main {
  flex: 1;
  display: flex;
  align-items: center;
  /* 和 .folder 的 gap 一样，这样名字那一列和上面那些固定视图对得齐。 */
  gap: 10px;
  min-width: 0;
  /* 左边不再留 22px：那一截现在是三角那一格。 */
  padding: 5px 8px 5px 0;
  border: 0;
  background: none;
  color: inherit;
  font: inherit;
  text-align: left;
  /* 同 .folder。 */
  cursor: default;
}
.custom-acts {
  display: none;
  /* 不许被压缩：里面三颗按钮自己不会变窄，容器一被压，它们就溢出到行外
     （行外就是栏外）。该让位的是左边那个名字，它有省略号。 */
  flex: none;
  gap: 2px;
  padding-right: 6px;
}
.folder.custom:hover .custom-acts,
.folder.custom.on .custom-acts {
  display: inline-flex;
}
.custom-act {
  border: 0;
  background: none;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  font-size: 12px;
  padding: 2px 4px;
  border-radius: 4px;
}
.custom-act:hover {
  color: var(--el-color-primary);
  background: var(--el-fill-color);
}
/* 「＋ 新建文件夹」是动作，不是文件夹：小手留着。上面那条把整栏改成箭头，
   这里单独抬回来。 */
.new-folder {
  color: var(--el-text-color-secondary);
  font-size: 12px;
  cursor: pointer;
}
/* 设置，不是文件夹。跟着文件夹的缩进走（它属于这个箱），但不给悬停高亮，
   免得看着像又一个能点进去的文件夹。 */
.keep-copy {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  cursor: pointer;
}
.keep-copy:hover {
  background: transparent;
}
.keep-copy .fname {
  white-space: normal;
}
/* 还没登录这个箱：灰点。绿点说的是"在收信"，而没登录的箱确实没在收。 */
.mbox-dot.off {
  background: var(--el-text-color-placeholder);
}
.mbox-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.mbox-tag {
  flex: none;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}
/* 已解绑：比「默认」那个标签更灰，因为它说的是「这一行不能做事了」。 */
.mbox-off {
  color: var(--el-text-color-placeholder);
}
/* 主邮箱：比「默认」深一点——它说的是「这是公司的」，不是一个随手能改的偏好。 */
.mbox-company {
  color: var(--el-color-primary);
}
/* 数字，不是一个红点：红点只说「有东西」，而这里要回答的是「值不值得现在
   切过去」——3 封和 40 封是两个决定。min-width 让一位数和两位数的行宽一样，
   否则一排信箱的右边缘会随未读数跳动。 */
.mbox-unread {
  flex: none;
  min-width: 18px;
  padding: 0 5px;
  border-radius: 9px;
  background: var(--el-color-danger);
  color: #fff;
  font-size: 11px;
  line-height: 16px;
  text-align: center;
  font-variant-numeric: tabular-nums;
}
/* 动作区宽度固定，**每行都一样**——里面永远是两格，没有那个动作时是个
   空的 span。不固定的话，默认那一行少一个「设为默认」，尾部就短一截，
   名字那一列跟着长短不一，一排信箱看上去是歪的。 */
.mbox-actions {
  display: flex;
  flex: none;
  align-items: center;
}
/* 淡出而不是消失：opacity 0 的元素照样占位、照样可点，在触屏上就是一颗
   看不见的按钮盖在那儿。所以未激活时是浅色而不是透明，指针设备上悬停才
   变深——键盘 tab 过去也一样看得见。

   宽高写死：图标本身的字形宽度各不相同（星星比电源符号窄），按内容撑的话
   两格宽度不等，一排下来还是歪的。 */
.mbox-act {
  flex: none;
  width: 24px;
  height: 24px;
  margin: 0;
  padding: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  color: var(--el-text-color-placeholder);
}
.mbox-row:hover .mbox-act,
.mbox-act:focus-visible {
  color: var(--el-color-primary);
}
/* el-button 之间默认有左外边距，两格会被推开而空的 span 不会——那正好又
   把对齐破坏掉。 */
.mbox-actions :deep(.el-button + .el-button) {
  margin-left: 0;
}

/* --------------------------------------------------------- 底下的文件夹 */

/* 这一段从 EmailsPage 搬过来的：文件夹现在由这个组件画，而 scoped 样式
   不作用到别的组件的元素上——留在原处的话，这里的文件夹会一行样式都没有。
   变量在 styles/mailbox.css 的 :root 上，跨组件照样读得到。 */
.folder {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  /* border-box，否则 width:100% 加上左右内边距会比这一栏宽 16–24px，多出来
     的那截被 .rail 的 overflow 裁掉。空着的时候看不出来（裁掉的是留白），
     而一旦右边站着按钮，最右那颗就点不着了——多层文件夹的「删除」正是这么
     消失的：缩进把它又往右推了一截。 */
  box-sizing: border-box;
  height: var(--mail-row-h);
  padding: 0 12px;
  margin-bottom: 2px;
  background: none;
  border: none;
  /* The capsule, cut flat against the rail's edge — the shape says "this
     column continues off-screen" rather than "here is a floating chip". */
  border-radius: var(--mail-pill);
  font-size: var(--mail-text);
  color: var(--el-text-color-regular);
  /* 箭头，不是小手。和列表那一栏同一条规矩：一列文件夹是「我的东西在哪儿」
     的导航，不是一排按钮；每一格都变成小手，整栏看着像在催人点。Foxmail、
     Outlook、Apple Mail 的左栏都是箭头。
     下面那几个真正的控件（新建文件夹、改名、删除、留副本的勾选框）仍然是
     小手——那时它还起到瞄准的作用。 */
  cursor: default;
  text-align: left;
  transition: background var(--mail-fast) var(--mail-ease);
}
.folder .fname {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.ficon {
  flex: none;
  font-size: 16px;
  color: var(--el-text-color-secondary);
}
.folder.on .ficon {
  color: inherit;
}
/* 层级靠颜色分，这是这次改动的要点：一支的头是暖色（琥珀），它底下的是
   冷色（蓝）。扫一眼就知道哪几行是同一支的。

   排在 .folder.on .ficon 后面，所以选中的那一行也留着自己的颜色——颜色在
   这里说的是「第几层」，不是「选没选中」，那件事由整行的底色说。 */
.folder.custom .ficon {
  color: var(--el-color-warning);
}
.folder.custom.child .ficon {
  color: var(--el-color-primary);
}
.folder:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
}
/* Grey under the cursor — a plain "you are pointing at this", distinct from
   the blue capsule that means "you are here". Two different statements should
   not be made in the same colour. */
.folder:hover {
  background: var(--mail-hover);
}
.folder.on {
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
  font-weight: 600;
}
/* The current folder keeps its own colour when pointed at: greying it would
   read as if the selection had been lost. */
.folder.on:hover {
  background: var(--el-color-primary-light-8);
}

.mbox-folders {
  /* 一条竖线代替一层缩进的空白：三个箱展开之后，没有这条线就看不出哪几行
     属于哪个箱——缩进 16px 在 178px 宽的栏里太细微了。 */
  margin: 2px 0 4px 13px;
  padding-left: 5px;
  border-left: 1px solid var(--el-border-color-lighter);
}
.folder.sub {
  height: 28px;
  font-size: 12.5px;
  padding: 0 8px;
}
.folder.sub .ficon {
  font-size: 14px;
}
.folder.locked {
  color: var(--el-text-color-secondary);
}
.cnt {
  flex: none;
  font-size: 11px;
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
}
.folder.on .cnt {
  color: inherit;
}

.mbox-add {
  margin-top: 6px;
  margin-left: 12px;
  font-size: 12px;
}
/* 一条线代替那行标题：把「它不属于上面任何一个信箱」这件事说清楚，
   而不占一整行的高度。 */
/* 「员工邮箱」不是文件夹，摆在最底下、和上面隔一条线。 */
.supervise {
  margin-top: 6px;
  border-top: 1px solid var(--el-border-color-lighter);
  padding-top: 8px;
  cursor: pointer;
}
.supervise .ficon {
  color: var(--el-color-primary);
}
.shared {
  margin-top: 10px;
  padding-top: 8px;
  border-top: 1px solid var(--el-border-color-lighter);
}
</style>
