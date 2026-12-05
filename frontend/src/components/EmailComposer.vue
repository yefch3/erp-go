<template>
  <!-- 写信框：**停在右下角，后面那一页照常用**。
       从前是一个带遮罩的对话框，遮罩把整页盖住——于是「照着刚收到的那封信
       回一句」这件最常做的事做不了：看不见那封信，更选不中、复制不了。
       Gmail 的写信窗就是这么解的，这里照着做。

       所以它不是 el-dialog：那个东西必带一层铺满屏幕的 overlay，即使把
       modal 关掉，那一层仍然在最上面接着点击。自己画一个浮层，后面那一页
       连选中文字都不受影响。

       三档：停靠（默认，大小可以拖）、最大化（铺满屏幕）、收起（只剩标题条）。
       人选的那一档记在本地，下次开还是它。

       拖文件进窗子任何位置 = 加附件（图片拖进正文那块除外，那是插成正文里的图）。 -->
  <Teleport to="body">
    <section
      v-if="modelValue"
      ref="shell"
      class="composer"
      :class="`is-${pane}`"
      :style="pane === 'dock' ? dockStyle : undefined"
      role="dialog"
      :aria-label="composerTitle"
      tabindex="-1"
      @dragenter="onDragEnter"
      @dragover="onDragOver"
      @dragleave="onDragLeave"
      @drop="onDropFiles"
    >
      <!-- 标题条。收起来的时候整条是一颗按钮——那时它是唯一能点的东西。 -->
      <header class="composer-bar" @click="pane === 'min' && toggleMinimize()">
        <span class="composer-title ellipsis">{{ composerTitle }}</span>
        <button
          type="button"
          class="composer-btn"
          :title="pane === 'min' ? t('emails.paneRestore') : t('emails.paneMinimize')"
          @click.stop="toggleMinimize()"
        >
          <el-icon><Minus v-if="pane !== 'min'" /><CaretTop v-else /></el-icon>
        </button>
        <button
          type="button"
          class="composer-btn"
          :title="pane === 'full' ? t('emails.paneDock') : t('emails.paneExpand')"
          @click.stop="setPane(pane === 'full' ? 'dock' : 'full')"
        >
          <el-icon><ScaleToOriginal v-if="pane === 'full'" /><FullScreen v-else /></el-icon>
        </button>
        <button
          type="button"
          class="composer-btn"
          :title="common('cancel')"
          @click.stop="requestClose()"
        >
          <el-icon><Close /></el-icon>
        </button>
      </header>

      <!-- 停靠时可以拖左边、上边、左上角改大小。窗子贴着右下角，只有这三边能拖。 -->
      <template v-if="pane === 'dock'">
        <div class="resize-handle resize-w" @pointerdown="startResize('w', $event)" />
        <div class="resize-handle resize-n" @pointerdown="startResize('n', $event)" />
        <div class="resize-handle resize-nw" @pointerdown="startResize('nw', $event)" />
      </template>
      <!-- 拖着文件经过时罩一层。不接指针事件，正文那块照样接得到拖进去的图片。 -->
      <div v-if="dragDepth > 0 && pane !== 'min'" class="drop-files" aria-hidden="true">
        {{ t('emails.dropFiles') }}
      </div>

      <div v-show="pane !== 'min'" class="composer-body">
    <!-- Stated once, plainly, where the person sending can see it: which of
         the two promises this send makes. Separate = nobody sees anybody
         else; merged = everybody sees everybody, on purpose. -->
    <el-alert
      :type="form.sendMode === 'MERGED' ? 'warning' : 'info'"
      :closable="false"
      class="privacy"
      show-icon
    >
      {{ form.sendMode === 'MERGED' ? t('emails.privacyNoteMerged') : t('emails.privacyNote') }}
    </el-alert>
    <!-- Two different promises, so two different sentences. A forward that
         carries the original's files and one that carries the original itself
         look identical in this composer — same empty body, same Fwd: subject
         — and the only place the difference can be stated is here. -->
    <el-alert
      v-if="replyCtx.forwardInboundId !== '0'"
      type="info"
      :closable="false"
      class="privacy"
      show-icon
    >
      {{
        replyCtx.forwardAsAttachment
          ? t('emails.forwardCarriesEml')
          : t('emails.forwardCarries')
      }}
    </el-alert>

    <el-form label-width="88px" class="compose-form">
      <!-- 发件人。只在绑了不止一个信箱时出现——一个选项的选择器是噪音。

           **必须看得见。** 不显示的话，人在 163 那个箱里写信、信从 QQ 发
           出去，而他要等客户回信才发现发件人不对。默认跟着「当前在看的箱」
           走；改了只影响这一封，关掉再开又回到当前箱。 -->
      <el-form-item v-if="(mailboxes?.length ?? 0) > 1" :label="t('emails.fromLabel')">
        <el-select v-model="fromAccount" style="width: 100%">
          <el-option
            v-for="b in mailboxes"
            :key="b.id"
            :value="b.id"
            :label="b.email"
          />
        </el-select>
      </el-form-item>
      <!-- 那句说明**排在单选框旁边**，不另起一行：它只有一句话，而写信框
           上半截每多一行，正文就往下走一行。 -->
      <el-form-item :label="t('emails.sendModeLabel')">
        <div class="mode-row">
          <el-radio-group v-model="form.sendMode">
            <el-radio value="SEPARATE">{{ t('emails.modeSeparate') }}</el-radio>
            <el-radio value="MERGED">{{ t('emails.modeMerged') }}</el-radio>
          </el-radio-group>
          <span class="var-hint">
            {{ form.sendMode === 'MERGED' ? t('emails.modeMergedHint') : t('emails.modeSeparateHint') }}
          </span>
        </div>
      </el-form-item>

      <!-- 抄送、密送**空着就不占行**，收件人这一行上给两颗开关（照 Gmail 和
           Foxmail）。从前它们在合并模式下一直摆着，一格是输入框、一格是
           「从通讯录选择 已选 0 人」，两行说的都是「这里没人」。
           里面有人时自动展开——回复全部预填的抄送不会被藏起来，草稿存的
           也一样。 -->
      <el-form-item :label="t('emails.recipients')">
        <RecipientField v-model="selected" :label="t('emails.recipients')" :account-id="fromAccount">
          <template v-if="form.sendMode === 'MERGED'" #extra>
            <el-button v-if="!ccShown" size="small" link type="primary" @click="ccOpen = true">
              {{ t('emails.ccLabel') }}
            </el-button>
            <el-button v-if="!bccShown" size="small" link type="primary" @click="bccOpen = true">
              {{ t('emails.bccLabel') }}
            </el-button>
          </template>
        </RecipientField>
      </el-form-item>

      <el-form-item v-if="ccShown" :label="t('emails.ccLabel')">
        <RecipientField v-model="ccSelected" :label="t('emails.ccLabel')" :account-id="fromAccount" />
      </el-form-item>

      <!-- Blind copies. Only in merged mode, like CC: in separate mode every
           recipient already gets their own copy, so a blind list would just
           mean one person receiving the mail N times. -->
      <el-form-item v-if="bccShown" :label="t('emails.bccLabel')">
        <div class="body-box">
          <RecipientField v-model="bccSelected" :label="t('emails.bccLabel')" :account-id="fromAccount" />
          <div class="var-hint">{{ t('emails.bccHint') }}</div>
        </div>
      </el-form-item>

      <el-form-item :label="t('emails.subject')">
        <el-input v-model="form.subject" :placeholder="t('emails.subjectPlaceholder')" />
      </el-form-item>

      <el-form-item :label="t('emails.body')">
        <div class="body-box">
          <div class="var-bar">
            <!-- The template library (C5). Applying one fills the subject
                 (only when blank — a reply's Re: must survive) and drops the
                 body in with its {{variables}} intact: they resolve at send
                 time, per recipient, by the same pass a campaign uses, and
                 the same guard refuses to send anything left unresolved. -->
            <el-dropdown
              trigger="click"
              @command="applyTemplate"
              @visible-change="(v: boolean) => v && loadTemplates()"
            >
              <el-button size="small" link type="primary">
                📋 {{ t('emails.applyTemplate') }}
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <template v-if="templates.length">
                    <el-dropdown-item v-for="tp in templates" :key="tp.id" :command="tp">
                      {{ tp.name }}
                      <span v-if="tp.lang" class="tpl-item-meta">
                        {{ t(`templates.langs.${tp.lang}`) }}
                      </span>
                    </el-dropdown-item>
                  </template>
                  <el-dropdown-item v-else disabled>{{ t('emails.noTemplates') }}</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
            <el-radio-group v-model="form.format" size="small" @change="onFormatChange">
              <el-radio-button value="HTML">{{ t('emails.rich') }}</el-radio-button>
              <el-radio-button value="TEXT">{{ t('emails.plain') }}</el-radio-button>
            </el-radio-group>
            <span class="grow" />
            <span v-if="form.sendMode === 'MERGED'" class="var-hint">
              {{ t('emails.mergedNoVars') }}
            </span>
            <template v-if="form.format === 'TEXT' && form.sendMode !== 'MERGED'">
              <span class="var-hint">{{ t('emails.insertVariable') }}</span>
              <el-button
                v-for="v in VARIABLES"
                :key="v"
                size="small"
                link
                type="primary"
                @click="insertVariable(v)"
              >
                {{ t(`emails.vars.${v}`) }}
              </el-button>
            </template>
          </div>

          <MailEditor
            v-if="form.format === 'HTML'"
            v-model="form.body"
            :placeholder="t('emails.bodyPlaceholder')"
            @insert-variable="variablePickerOpen = true"
          />
          <el-input
            v-else
            ref="bodyInput"
            v-model="form.body"
            type="textarea"
            :rows="9"
            :placeholder="t('emails.bodyPlaceholder')"
          />
          <!-- The quoted original, with a ··· trimmer over it. It lives in
               its own region rather than inside the editor, which is what
               makes the fold reversible: the boundary between what you wrote
               and what you are quoting never has to be guessed. Part of the
               outgoing mail either way, open or shut.
               展开着进来（照 Foxmail，见 quoteOpen）——底下这一块就是 #366
               要的「不关掉写信框也看得见对方原信」。 -->
          <template v-if="quoted">
            <button
              type="button"
              class="quote-trim"
              :class="{ on: quoteOpen }"
              :title="t(quoteOpen ? 'emails.hideQuoted' : 'emails.showQuoted')"
              @click="quoteOpen = !quoteOpen"
            >···</button>
            <!-- Editable while open, so the quote can be trimmed by hand.
                 Deliberately not v-html-bound: re-rendering on every
                 keystroke would drop the caret back to the start. -->
            <div
              v-show="quoteOpen"
              ref="quoteBox"
              class="quote-box"
              :class="{ plain: form.format === 'TEXT' }"
              contenteditable="true"
              @input="onQuoteInput"
            />
          </template>
        </div>
      </el-form-item>

      <el-form-item :label="t('emails.attachments')">
        <div class="body-box">
          <div class="attach-bar">
            <el-upload :show-file-list="false" :before-upload="uploadAttachment" multiple>
              <el-button size="small">{{ t('emails.addAttachment') }}</el-button>
            </el-upload>
            <span v-if="attachments.length" class="var-hint">
              {{ t('emails.attachmentTotal', { n: attachments.length, s: humanSize(totalBytes) }) }}
            </span>
            <span v-else class="var-hint">{{ t('emails.noAttachments') }}</span>
          </div>
          <div v-if="attachments.length" class="chips">
            <!-- 会变成下载链接的标出来。发之前就得看见：收件人拿到的东西
                 变了——不是附件而是一个链接，有些企业安全网关会拦外链。
                 Outlook 和 Gmail 同样会当面说清楚，不是悄悄换掉。 -->
            <el-tag
              v-for="(a, i) in attachments"
              :key="a.fileKey"
              closable
              :type="linkedFlags[i] ? 'warning' : 'info'"
              @close="attachments.splice(i, 1)"
            >
              {{ a.fileName }} · {{ humanSize(a.size) }}
              <span v-if="linkedFlags[i]"> · {{ t('emails.asDownloadLink') }}</span>
              <!-- 看一眼再发。转发带过来的附件自己没打开过，而发错附件是
                   这类邮件里代价最高的手滑之一。能不能看由服务端签出来的
                   地址决定，见 lib/draftAttachmentPreview。 -->
              <button
                type="button"
                class="att-act"
                :disabled="linksBusy === a.fileKey"
                @click.stop="openDraftAttachment(a)"
              >{{ t('emails.previewFile') }}</button>
            </el-tag>
          </div>
          <div v-if="linkedCount" class="var-hint big-files">
            {{ t('emails.bigFilesHint', { n: linkedCount }) }}
          </div>
          <!-- The cost that is invisible while composing: a file is sent once
               per recipient, so it multiplies by the size of the list. -->
          <div v-if="egressWarning" class="egress">{{ egressWarning }}</div>
        </div>
      </el-form-item>

      <el-form-item :label="t('emails.signature')">
        <el-select v-model="form.signatureId" clearable style="width: 320px">
          <el-option :label="t('emails.noSignature')" :value="'0'" />
          <el-option v-for="s in signatures" :key="s.id" :label="s.name" :value="s.id" />
        </el-select>
      </el-form-item>
    </el-form>

    <!-- Preview is not optional decoration: an unresolved variable is only
         obvious when somebody sees the gap where the name should be. Send
         runs it automatically when it has not been run by hand, and an
         unclean result blocks the send with this panel open. -->
    <el-card v-if="preview" shadow="never" class="preview">
      <div class="preview-head">
        <strong>{{ t('emails.previewFor', { n: previewName }) }}</strong>
        <el-button link type="primary" @click="preview = null">{{ t('emails.closePreview') }}</el-button>
      </div>
      <div class="preview-subject">{{ preview.subject }}</div>
      <!-- Sanitised server-side before it was stored, and again before it was
           returned here; this is the same markup the recipient will get. -->
      <!-- The preview is what the recipient will see, so it is rendered the
           way a received mail is: in its own frame. Rendered here instead,
           our page's typography and link colour cascade into it and the
           preview quietly lies about what is being sent. -->
      <MailBody v-if="preview.bodyFormat === 'HTML'" :html="preview.body" />
      <pre v-else class="preview-body">{{ preview.body }}</pre>
      <div v-if="preview.bodyFormat === 'HTML' && preview.bodyText" class="alt">
        <div class="alt-head">{{ t('emails.textAlternative') }}</div>
        <pre class="preview-body">{{ preview.bodyText }}</pre>
      </div>
      <el-alert
        v-if="preview.missingVariables?.length"
        type="warning"
        :closable="false"
        show-icon
        class="miss"
      >
        {{ t('emails.missingVars', { v: preview.missingVariables.join('、') }) }}
      </el-alert>
    </el-card>

      </div>

      <footer v-show="pane !== 'min'" class="composer-foot">
        <span class="foot">
        <!-- Said quietly, but said. Autosaving without telling anybody buys
             no confidence: people who cannot see it happening keep reaching
             for 保存草稿 anyway, and the ones who do trust it have only our
             word for it. -->
        <span v-if="autosavedAt" class="autosaved">
          {{ t('emails.autosavedAt', { t: shortClock(autosavedAt) }) }}
        </span>
        <span class="foot-grow" />
        <!-- Called with explicit parens: bare @click hands the handler a
             MouseEvent, which is how this button once emitted a truthy value
             and told the parent to stay open. -->
        <el-button @click="requestClose()">{{ common('cancel') }}</el-button>
        <el-button :loading="savingDraft" @click="saveDraft">
          {{ t('emails.saveDraft') }}
        </el-button>
        <el-button :disabled="!canPreview" :loading="previewing" @click="doPreview">
          {{ t('emails.preview') }}
        </el-button>
        <!-- Send and schedule sit together because they are one decision made
             twice a day: the same mail, now or at a better hour. Splitting
             them into separate places would hide the second behind a menu
             nobody opens. -->
        <el-button-group>
          <el-button
            type="primary"
            :disabled="!canPreview"
            :loading="sending"
            @click="doSend"
          >
            {{ t('emails.send', { n: selected.length }) }}
          </el-button>
          <el-button
            type="primary"
            :disabled="!canPreview || sending"
            :title="t('emails.scheduleSend')"
            @click="openSchedule"
          >
            <el-icon><Clock /></el-icon>
          </el-button>
        </el-button-group>
        </span>
      </footer>
    </section>
  </Teleport>

  <!-- Scheduling asks two questions, and the second one is the point: a
       time without a zone is ambiguous the moment the customer is not in
       yours. Both the chosen moment and its local reading are shown back. -->
  <el-dialog
    v-model="scheduleOpen"
    :title="t('emails.scheduleTitle')"
    width="520px"
    append-to-body
  >
    <el-form label-width="96px">
      <el-form-item :label="t('emails.scheduleQuick')">
        <el-space wrap>
          <el-button
            v-for="p in quickPicks"
            :key="p.key"
            size="small"
            plain
            @click="applyQuick(p)"
          >
            {{ p.label }}
          </el-button>
        </el-space>
      </el-form-item>
      <el-form-item :label="t('emails.scheduleZone')">
        <el-select v-model="scheduleZone" filterable style="width: 100%">
          <el-option
            v-for="z in zones"
            :key="z.value"
            :value="z.value"
            :label="z.label"
          />
        </el-select>
      </el-form-item>
      <el-form-item :label="t('emails.scheduleWhen')">
        <el-date-picker
          v-model="scheduleLocal"
          type="datetime"
          format="YYYY-MM-DD HH:mm"
          value-format="YYYY-MM-DD HH:mm"
          :placeholder="t('emails.scheduleWhen')"
          style="width: 100%"
        />
      </el-form-item>
      <el-alert v-if="scheduleError" type="error" :closable="false" show-icon>
        {{ scheduleError }}
      </el-alert>
      <el-alert v-else-if="schedulePreview" type="info" :closable="false" show-icon>
        {{ schedulePreview }}
      </el-alert>
      <!-- 撤回窗口放在这里，是因为这个对话框决定的就是「什么时候发」——它顺带
           也管着「现在发」那一档。
           原本刻意不给 0（「一张可以摘掉的网就是已经被人摘掉的网」）。现在给了，
           并且默认 0：使用方要的是点了就走。代价是发错了追不回来，所以 0 这一
           档的说明文字要把这句话说出来，而不是只显示一个数字。 -->
      <el-divider />
      <el-form-item :label="t('emails.undoWindow')">
        <div class="body-box">
          <el-radio-group v-model="undoSeconds" size="small">
            <el-radio-button v-for="s in [5, 10, 20, 30]" :key="s" :value="s">
              {{ s }}s
            </el-radio-button>
          </el-radio-group>
          <div class="var-hint">
            {{ undoSeconds === 0 ? t('emails.undoWindowOff') : t('emails.undoWindowHint', { s: undoSeconds }) }}
          </div>
        </div>
      </el-form-item>
      <el-form-item :label="t('emails.trackOpens')">
        <div class="body-box">
          <el-switch v-model="trackOpens" />
          <div class="var-hint">
            {{ trackOpens ? t('emails.trackOpensOn') : t('emails.trackOpensOff') }}
          </div>
        </div>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="scheduleOpen = false">{{ common('cancel') }}</el-button>
      <el-button
        type="primary"
        :disabled="!scheduleAt || !!scheduleError"
        :loading="sending"
        @click="doSchedule"
      >
        {{ t('emails.scheduleConfirm') }}
      </el-button>
    </template>
  </el-dialog>

    <el-dialog v-model="variablePickerOpen" :title="t('emails.insertVariable')" width="420px" append-to-body>
      <div class="var-list">
        <el-button v-for="v in VARIABLES" :key="v" @click="insertVariableRich(v)">
          {{ t(`emails.vars.${v}`) }}
        </el-button>
      </div>
    </el-dialog>
</template>

<script setup lang="ts">
import { applyTemplateToBody, type AppliedTemplate } from '../lib/mailTemplateApply'
import { linkedAttachmentFlags } from '../lib/bigAttachments'
import { computed, h, nextTick, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { CaretTop, Clock, Close, FullScreen, Minus, ScaleToOriginal } from '@element-plus/icons-vue'
import {
  COMPOSER_MARGIN,
  readComposerSize,
  resizedSize,
  writeComposerSize,
  type ResizeEdge,
  type Size,
} from '../lib/composerSize'
import { useI18n } from 'vue-i18n'
import MailBody from './MailBody.vue'
import { get, post, quietErrors } from '../api'
import MailEditor from './MailEditor.vue'
import RecipientField, { type Recipient } from './RecipientField.vue'
import {
  daysToWeekday,
  localZone,
  offsetLabel,
  wallAt,
  wallClockIn,
  zonedToInstant,
} from '../lib/zonedtime'
import { escapeText, quotedBlock, type QuotedSource } from '../lib/quotedMail'
import { addressesToLookUp, bookHitsFor, withBookDetails } from '../lib/replyContacts'
import {
  draftPreviewKind,
  draftSheetHref,
  type DraftAttachmentLinks,
} from '../lib/draftAttachmentPreview'

interface Signature {
  id: string
  name: string
  content: string
  isDefault: boolean
}
interface Preview {
  subject: string
  body: string
  bodyText: string
  bodyFormat: string
  missingVariables: string[]
}
interface PendingFile {
  fileName: string
  fileKey: string
  size: number
}
interface Skipped {
  email: string
  name: string
  reason: string
}
interface CreateResult {
  campaignId: string
  campaignNo: string
  queued: number
  suppressed: Skipped[]
  needsReview: Skipped[]
}

// C7 撤回缓冲. How long a just-sent mail sits in the queue before really
// going, and so how long the 撤回 button lives. Gmail offers 5–30 and
// defaults to 5; ten fits "read the toast, realise, click" without making
// every send feel slow. The machinery is C6's: an immediate send IS a
// scheduled send a few seconds out, and 撤回 IS cancelling it — the server
// already restores the draft and already answers the race where the worker
// got there first.
//
// Per person per browser (localStorage), like the rest of this page's
// preferences: the window is a reflex-speed setting, and reflexes do not
// need to sync across devices badly enough to earn a server round trip.
// 0 是「点了就寄出去，没有反悔时间」。
//
// 这里原本刻意不给 0，理由写在下面那段注释里，是对的：延迟就是那张安全网。
// 现在给了，并且默认给 0 —— 这是使用方明确要求的取舍，记在这里而不是留一句
// 与代码不符的注释：日后有人因为「发错了追不回」回来看这段，该看到的是一个
// 有人做过的决定，不是一个像是漏掉的选项。
const UNDO_CHOICES = [0, 5, 10, 20, 30]
// Per-person default, per-message choice — same pattern as the undo window.
// True unless they switched it off last time: the switch changes who
// decides, not what happens when nobody does.
const trackOpens = ref(localStorage.getItem('mail.trackOpens') !== 'off')
watch(trackOpens, (v) => localStorage.setItem('mail.trackOpens', v ? 'on' : 'off'))

const storedUndo = Number(localStorage.getItem('mail.undoSeconds'))
const undoSeconds = ref(UNDO_CHOICES.includes(storedUndo) ? storedUndo : 0)
watch(undoSeconds, (s) => localStorage.setItem('mail.undoSeconds', String(s)))

// The whole substitution vocabulary. It mirrors app.KnownVariables() in the
// notification service; the two are small and fixed, and the frontend needs
// its own copy anyway to label them in three languages.
const VARIABLES = [
  'contact_name',
  'contact_first_name',
  'company_name',
  'my_name',
  'my_title',
  'my_email',
  'my_phone',
] as const

// The template library, loaded the first time the picker opens. A template
// row is small and the list short; refetching per compose would only add a
// spinner to a menu.
interface ComposeTemplate {
  id: string
  name: string
  lang: string
  subject: string
  content: string
  bodyFormat: string
}

const props = defineProps<{
  modelValue: boolean
  /** 这个人名下的信箱。只有一个时不显示发件人那一行——一个选项的选择器是噪音。 */
  mailboxes?: { id: number; email: string }[]
  /** 当前在看哪个箱。发件人默认跟着它走：你在哪个箱里写信，就从哪个箱发。 */
  currentAccount?: number
}>()
const emit = defineEmits<{ 'update:modelValue': [boolean]; sent: []; saved: [] }>()

const { t, locale } = useI18n()
const common = (k: string) => t(`common.${k}`)

// 从哪个信箱发。0 = 跟着当前在看的那个箱（网关会填）。
//
// 多信箱之后这件事必须**看得见**：不显示的话，人在 163 那个箱里写信，
// 信从 QQ 发出去，而他要等客户回信才发现发件人不对。
const fromAccount = ref(0)

const form = reactive({
  subject: '',
  body: '',
  signatureId: '0',
  format: 'HTML',
  // SEPARATE: one copy per recipient, invisible to each other. MERGED: one
  // shared mail where To and CC are open — the mode for writing to the three
  // people at one customer, not for campaigns.
  sendMode: 'SEPARATE',
})
const attachments = ref<PendingFile[]>([])
const ccSelected = ref<Recipient[]>([])
const bccSelected = ref<Recipient[]>([])
// 抄送、密送那两格摆不摆出来。人点过开关，或者里面本来就有人（回复全部
// 预填的、草稿存下的），就摆出来；否则收件人那一行上只留一颗开关。
//
// 空着也摆的代价不是一行而是两行：一格输入框、一格「从通讯录选择 已选 0
// 人」，说的都是「这里没人」，而写信框上半截每多一行，正文就往下走一行。
const ccOpen = ref(false)
const bccOpen = ref(false)
const ccShown = computed(
  () => form.sendMode === 'MERGED' && (ccOpen.value || ccSelected.value.length > 0),
)
const bccShown = computed(
  () => form.sendMode === 'MERGED' && (bccOpen.value || bccSelected.value.length > 0),
)
// Set when this compose answers or forwards a mail from the inbox. '0' means
// a fresh mail. The server takes threading headers (reply) or the original's
// attachments (forward) from the referenced message.
const replyCtx = reactive({
  replyToInboundId: '0',
  forwardInboundId: '0',
  forwardAsAttachment: false,
})
const variablePickerOpen = ref(false)
const savingDraft = ref(false)
// When the draft was last written without being asked. Null until the first
// one, which is also what keeps the line off an untouched composer.
const autosavedAt = ref<Date | null>(null)
// Set once a draft has been saved or opened, so later saves update that row
// rather than leaving a trail of near-identical drafts behind.
const draftId = ref('0')
const signatures = ref<Signature[]>([])
const selected = ref<Recipient[]>([])
const preview = ref<Preview | null>(null)
const previewing = ref(false)
const sending = ref(false)
const bodyInput = ref()

// The content as it stood the last time walking away cost nothing: a fresh
// compose, a draft just loaded, or a draft just saved. Cancel compares against
// this rather than against emptiness, so reopening a saved draft and closing
// it again does not claim work is about to be lost when it is not.
let baseline = ''

// A reply's quoted original. Held apart from the editor for the whole life of
// the compose — that separation is the feature: because the two are never
// merged, the trimmer can fold as well as unfold, and nothing has to guess
// where your text ends and the quote begins. Always part of what is sent;
// see fullBody.
const quoted = ref('')
// 默认**展开**，照 Foxmail（issue #366 上 sgao19：「参考 foxmail 做别按
// gmail 了」）。原本是折叠的，那是 Gmail 的做法，连同上面那颗 ··· 一起抄的。
//
// 两家的差别不是喜好：Gmail 把引用块放在编辑区**里面**，展开就把光标推到
// 屏幕外，所以它必须折叠；这里引用块在编辑区**下面**，展开不占上面任何位置，
// 折叠换不来什么，只让人为了核对原文多点一下。而 #366 要的正是「回复的时候
// 不用关掉写信框就能看见对方原信」。
//
// 折叠仍在，只是变成了主动收起。
const quoteOpen = ref(true)
const quoteBox = ref<HTMLElement>()

// What actually goes out: the typed text plus the quote, open or shut. Every
// consumer of the body — preview, send, draft — reads this, never form.body,
// so folding the quote can never silently drop it from the mail.
function fullBody() {
  return quoted.value ? form.body + quoted.value : form.body
}

// The quote is written into the box once, when it opens, and read back on
// edit. Binding it reactively instead would rewrite the DOM under the cursor.
watch([quoteOpen, () => form.format], ([open]) => {
  if (!open) return
  nextTick(() => fillQuoteBox())
})

// 设置引用原文，并负责把它写进那个框。
//
// 从前不需要这个函数：引用块默认折叠，所以「填框」总是跟在一次展开后面，
// 上面那个 watch 接得住。改成默认展开之后 quoteOpen 从头到尾都是 true，
// **没有变化可听**，框子会一直空着——回复里看不到原文，而它其实照样跟着信
// 发出去（fullBody 读的是 quoted，不是框）。看不见的引用比折叠起来的更坏。
//
// 那为什么不干脆 watch quoted？因为每敲一个字 onQuoteInput 都会写它一次，
// 回填会把光标扔回开头。所以由设置的人负责填，改动的人不填。
function setQuoted(html: string) {
  quoted.value = html
  nextTick(() => fillQuoteBox())
}

// 框子一出现就填。
//
// 和 setQuoted 各管一头，缺一不可：写信框里的东西要到它真的打开了才渲染
// （最外层那个 v-if），那时 setQuoted 那一个 nextTick 早过去了，框还不存在；
// 反过来，写信框已经开着时再回复一封，reset 把 quoted 清空又立刻填上，同一拍
// 里 v-if 没真的翻过，元素被复用，这个 watch 不会响。
watch(quoteBox, (el) => {
  if (el) fillQuoteBox()
})

function fillQuoteBox() {
  const el = quoteBox.value
  if (!el) return
  if (form.format === 'TEXT') {
    el.textContent = quoted.value
  } else {
    // mail-sandbox-ok: quoted 是 quotedBlock 拼的，原信的 HTML 在那儿已经被
    // stripStylesheets 摘掉了样式表——这个框不是沙箱 iframe（人要能手工删减
    // 引用，iframe 里做不到），所以摘除是它进得来的前提。行内的 position
    // 由 .quote-box 上的 contain 关住。见 scripts/check-mail-sandbox.sh。
    el.innerHTML = quoted.value
  }
}

function onQuoteInput() {
  const el = quoteBox.value
  if (!el) return
  quoted.value = form.format === 'TEXT' ? el.innerText : el.innerHTML
}

// The rich editor leaves markup behind even when the box looks empty, so an
// emptiness test has to read the text rather than the tags. Reads the full
// body: dirty-tracking must not change when the quote expands into the editor.
function plainBody() {
  return fullBody().replace(/<[^>]*>/g, '').replace(/&nbsp;/g, ' ').trim()
}

function signature() {
  return JSON.stringify([
    form.subject.trim(),
    plainBody(),
    form.format,
    form.signatureId,
    form.sendMode,
    selected.value.map((r) => r.email).sort(),
    ccSelected.value.map((r) => r.email).sort(),
    attachments.value.map((a) => a.fileKey).sort(),
    replyCtx.replyToInboundId,
    replyCtx.forwardInboundId,
    replyCtx.forwardAsAttachment,
    // 改了发件箱也算改动。不算的话自动保存不会被触发——人在下拉里挑了
    // 163、关掉、再打开，还是原来那个箱，而这一次没有任何提示。和上面
    // forwardAsAttachment 是同一类：字都还在，信变了。
    fromAccount.value,
  ])
}

function hasContent() {
  return (
    form.subject.trim() !== '' ||
    plainBody() !== '' ||
    selected.value.length > 0 ||
    attachments.value.length > 0
  )
}

function markClean() {
  baseline = signature()
}

// 每次打开写信框，发件人回到「当前在看的那个箱」。上一次改过的发件人不该
// 粘着——那是上一封信的事。openDraft 在这之后跑，所以草稿存的那个箱盖得住。
//
// 放在 markClean 下面而不是 fromAccount 旁边：immediate 的回调是同步跑的，
// 声明在上面的话 hasContent 会读到还没初始化的 form。
watch(
  () => [props.modelValue, props.currentAccount] as const,
  ([open, cur], previous) => {
    if (!open || (previous?.[0] && fromAccount.value)) return
    fromAccount.value = Number(cur ?? 0)
    // 归位是程序干的，不是人干的，所以不能算成「有未保存的改动」。不重新
    // 取基准的话：上一封信里改过发件箱、关掉、再打开一个空白写信框，点叉
    // 就会问「要丢弃吗」——而里面一个字都没有。和 loadSignatures 里套用
    // 租户默认签名是同一件事，同一个守卫。
    if (!hasContent()) markClean()
  },
  { immediate: true },
)

const isDirty = () => signature() !== baseline

const canPreview = computed(
  () => selected.value.length > 0 && form.subject.trim() !== '' && form.body.trim() !== '',
)
const previewName = computed(() =>
  form.sendMode === 'MERGED' ? t('emails.allRecipients') : (selected.value[0]?.name ?? ''),
)

// Any edit invalidates the preview: a stale one would vouch for text that is
// no longer what would be sent.
const totalBytes = computed(() => attachments.value.reduce((n, a) => n + a.size, 0))
// 哪几个会变成下载链接。规则和服务端 splitCarriedAndLinked 同源，见
// lib/bigAttachments 顶上关于「为什么两边各写一遍」的说明。
const linkedFlags = computed(() => linkedAttachmentFlags(attachments.value))
const linkedCount = computed(() => linkedFlags.value.filter(Boolean).length)

// 500 recipients x 5 MB is 2.5 GB through the provider. Nothing on this
// screen otherwise hints at that, so it is spelled out once it matters.
const egressWarning = computed(() => {
  const n = selected.value.length
  if (!n || totalBytes.value === 0) return ''
  const total = totalBytes.value * n
  if (total < 200 * 1024 * 1024) return ''
  return t('emails.egressWarning', { n, s: humanSize(total) })
})

watch(
  () => [form.subject, form.body, form.signatureId, form.format, form.sendMode, selected.value.length, ccSelected.value.length, attachments.value.length],
  () => {
    preview.value = null
  },
)

watch(
  () => props.modelValue,
  (open) => {
    if (!open) {
      // A pending save belongs to the composer that scheduled it. Left
      // running, it fires against a form that has since been reset and writes
      // an empty draft over what was there.
      cancelAutosave()
      return
    }
    loadSignatures()
  },
)

onBeforeUnmount(cancelAutosave)

// Opening the composer with a draft restores everything that was saved.
async function openDraft(id: string) {
  const d = await get<{ draft: any }>(`/email-drafts/${id}`)
  const draft = d.draft
  draftId.value = draft.id
  form.subject = draft.subject ?? ''
  form.body = draft.body ?? ''
  form.format = draft.bodyFormat || 'HTML'
  form.signatureId = draft.signatureId ?? '0'
  form.sendMode = draft.sendMode === 'MERGED' ? 'MERGED' : 'SEPARATE'
  selected.value = draft.recipients ?? []
  ccSelected.value = draft.cc ?? []
  bccSelected.value = draft.bcc ?? []
  // 从哪个箱发也要还原——「我在 Gmail 里写了一半」正是存它的理由。不还原
  // 的话，接着写完一发又从当前这个箱出去了，而人根本不会想到去看发件人。
  //
  // 两种情况退回当前箱：0（00047 之前存的老草稿），以及那个箱已经解绑了。
  // 后者不退的话选择器里是个空白项，发出去才知道从哪儿发的。
  const saved = Number(draft.accountId ?? 0)
  fromAccount.value = (props.mailboxes ?? []).some((b) => b.id === saved)
    ? saved
    : Number(props.currentAccount ?? 0)
  replyCtx.replyToInboundId = draft.replyToInboundId ?? '0'
  replyCtx.forwardInboundId = draft.forwardInboundId ?? '0'
  replyCtx.forwardAsAttachment = draft.forwardAsAttachment ?? false
  trackOpens.value = !(draft.disableTracking ?? false)
  attachments.value = (draft.attachments ?? []).map((a: any) => ({
    fileName: a.fileName,
    fileKey: a.fileKey,
    size: 0,
  }))
  preview.value = null
  // Everything on screen is already stored, so closing now loses nothing.
  markClean()
}
// What reply and forward need from the mail being answered. 引用块本身怎么拼
// 在 lib/quotedMail（那段东西会跟着信发到客户手上，值得单独测）。
interface QuotedMail extends QuotedSource {
  id: string
  subject?: string
}

function prefixSubject(subject: string, tag: string) {
  const s = (subject || '').trim()
  return s.toLowerCase().startsWith(tag.toLowerCase()) ? s : `${tag} ${s}`
}

// Prefills a reply: the sender becomes the recipient, the subject gains Re:,
// the original is quoted below the editor, and the server threads it
// via replyToInboundId. markClean afterwards — the prefill is machine work,
// losing it costs nothing.
function openReply(mail: QuotedMail) {
  reset()
  replyCtx.replyToInboundId = mail.id
  // customerName 补一个空串，和 RecipientField 里手输地址走的是同一条约定：
  // 每个收件人都带着这个字段，不认识的人就是空。回信的对象常常还不是客户。
  selected.value = [{ name: mail.fromName || '', email: mail.fromEmail, customerName: '' }]
  form.subject = prefixSubject(mail.subject || '', 'Re:')
  form.format = 'HTML'
  form.body = '<p><br></p>'
  setQuoted(quotedBlock(mail, t))
  markClean()
  void fillNamesFromContactBook()
}

// 回信时按地址去通讯录补名字（规则在 lib/replyContacts）。
//
// 异步：写信框先开、名字后到。到的时候只改「还是那个地址、还没配上通讯录」
// 的格子，人已经换掉的不动；写信框已经重开成另一封（token 变了）就全部
// 作废。只补名字不算改动——脏检查（signature）只看地址。
//
// 通讯录查不到、查失败都不是错：格子空着，和从前一样，发送前的预览会说。
let bookFillToken = 0

async function fillNamesFromContactBook() {
  const mine = ++bookFillToken
  for (const email of addressesToLookUp([...selected.value, ...ccSelected.value])) {
    let hits: Recipient[]
    try {
      const d = await get<{ contacts: Recipient[] }>('/mailing-contacts', { keyword: email })
      hits = bookHitsFor(email, d.contacts ?? []) as Recipient[]
    } catch {
      return
    }
    if (mine !== bookFillToken) return
    if (hits.length === 0) continue
    const fill = (r: Recipient) =>
      !r.contactId && r.email.trim().toLowerCase() === email ? withBookDetails(r, hits) : r
    selected.value = selected.value.map(fill)
    ccSelected.value = ccSelected.value.map(fill)
  }
}

// 回复全部。收件人和抄送由页面算好传进来（规则在 lib/replyAll：发信人为
// 收件人，原信其余的人进抄送，去掉我自己的地址）。
//
// **切到「合并一封」。** 抄送只在那个模式下存在——「分别发送」是每人一封、
// 互相看不见，而回复全部的本意恰恰是所有人看到同一封、知道彼此都收到了。
// 客户群发给七个同事的信，回一封让七个人和客户都在同一条线上，这才叫回复全部。
function openReplyAll(mail: QuotedMail, who: { to: { name?: string; email: string }; cc: { name?: string; email: string }[] }) {
  reset()
  replyCtx.replyToInboundId = mail.id
  form.sendMode = 'MERGED'
  selected.value = [{ name: who.to.name || mail.fromName || '', email: who.to.email, customerName: '' }]
  ccSelected.value = who.cc.map((p) => ({ name: p.name || '', email: p.email, customerName: '' }))
  form.subject = prefixSubject(mail.subject || '', 'Re:')
  form.format = 'HTML'
  form.body = '<p><br></p>'
  setQuoted(quotedBlock(mail, t))
  markClean()
  void fillNamesFromContactBook()
}

// Prefills a forward: no recipient yet, subject gains Fwd:, the original is
// quoted below the editor and its attachments travel along server-side.
function openForward(mail: QuotedMail) {
  reset()
  replyCtx.forwardInboundId = mail.id
  form.subject = prefixSubject(mail.subject || '', 'Fwd:')
  form.format = 'HTML'
  form.body = '<p><br></p>'
  setQuoted(quotedBlock(mail, t))
  markClean()
}

// The same forward, sent as the original message rather than as a quote of
// it. Deliberately no quoted block: the point is that the recipient opens the
// real thing, and pasting our rendering above it invites them to read that
// instead — which is the version whose headers cannot be trusted.
function openForwardAsAttachment(mail: QuotedMail) {
  reset()
  replyCtx.forwardInboundId = mail.id
  replyCtx.forwardAsAttachment = true
  form.subject = prefixSubject(mail.subject || '', 'Fwd:')
  form.format = 'HTML'
  form.body = '<p><br></p>'
  markClean()
}

defineExpose({ openDraft, openReply, openReplyAll, openForward, openForwardAsAttachment })

// Contacts arrive from the address book with more on them than the wire
// message declares, and protojson refuses unknown fields outright. Every path
// that leaves this component shapes its recipients through here.
function asProto(r: Recipient) {
  return {
    contactId: r.contactId,
    name: r.name,
    email: r.email,
    customerId: r.customerId,
    customerName: r.customerName,
  }
}

// Everything the composer holds, in one place. Saving used to send the words
// and drop the rest - send mode, CC, what the mail was answering - so a saved
// reply came back as a plain new mail with the same text.
function draftPayload() {
  return {
    id: draftId.value,
    subject: form.subject,
    body: fullBody(),
    bodyFormat: form.format,
    signatureId: form.signatureId,
    kind: 'MARKETING',
    sendMode: form.sendMode,
    cc: form.sendMode === 'MERGED' ? ccSelected.value.map(asProto) : [],
    bcc: form.sendMode === 'MERGED' ? bccSelected.value.map(asProto) : [],
    // 从哪个信箱发。不传的话网关会填「此刻解锁的那个箱」——也就是你正在看
    // 的那个。这里传是因为发件人可以在下拉里改成别的箱。
    accountId: String(fromAccount.value || 0),
    replyToInboundId: replyCtx.replyToInboundId,
    forwardInboundId: replyCtx.forwardInboundId,
    forwardAsAttachment: replyCtx.forwardAsAttachment,
    disableTracking: !trackOpens.value,
    recipients: selected.value.map(asProto),
    attachments: attachments.value.map((a) => ({
      fileName: a.fileName,
      fileKey: a.fileKey,
    })),
  }
}

async function saveDraft() {
  savingDraft.value = true
  try {
    const r = await post<{ id: string }>('/email-drafts', draftPayload())
    draftId.value = r.id
    markClean()
    ElMessage.success(t('emails.draftSaved'))
    emit('saved')
    close(false)
  } finally {
    savingDraft.value = false
  }
}

// ------------------------------------------------------------ autosaving
//
// Losing half an hour of writing was possible in three ordinary ways: the
// browser falls over, the tab is closed by accident, or the session runs out
// while somebody thinks. Saving only when asked meant all three cost the whole
// message — and the person who writes the longest, most careful mail is the
// one most exposed, because they are the one who has not pressed anything yet.
//
// Idle-triggered rather than on a fixed clock. Writing produces a save a few
// seconds after the writer stops, which is when there is something worth
// keeping; a fixed interval instead saves mid-word and, worse, keeps saving an
// abandoned composer nobody will return to.
const AUTOSAVE_IDLE_MS = 3000
// ...but a fixed ceiling as well, because "after they stop" never arrives for
// somebody typing steadily for ten minutes, which is exactly the session this
// exists to protect.
const AUTOSAVE_MAX_WAIT_MS = 30000

let autosaveTimer: ReturnType<typeof setTimeout> | undefined
let lastAutosaveAt = 0

function scheduleAutosave() {
  if (!props.modelValue || !hasContent() || !isDirty()) return
  clearTimeout(autosaveTimer)
  const waited = Date.now() - lastAutosaveAt
  const delay = lastAutosaveAt > 0 && waited >= AUTOSAVE_MAX_WAIT_MS ? 0 : AUTOSAVE_IDLE_MS
  autosaveTimer = setTimeout(runAutosave, delay)
}

function cancelAutosave() {
  clearTimeout(autosaveTimer)
  autosaveTimer = undefined
}

async function runAutosave() {
  // Re-checked rather than trusted from when the timer was set: three seconds
  // is long enough for the composer to have been closed, sent, or saved by
  // hand, and any of those makes this write wrong rather than merely wasteful.
  if (!props.modelValue || sending.value || savingDraft.value) return
  if (!hasContent() || !isDirty()) return

  const wasNew = draftId.value === '0'
  try {
    // quietErrors: a failure here is nobody's fault and nobody's business. The
    // next edit tries again, and a toast every few seconds while a mailbox is
    // locked would be a fault of its own.
    const r = await post<{ id: string }>('/email-drafts', draftPayload(), quietErrors)
    draftId.value = r.id
    // Clean, so cancelling now asks no question: the work is in the drafts
    // folder, and warning about losing something already saved is noise.
    markClean()
    lastAutosaveAt = Date.now()
    autosavedAt.value = new Date()
    // Only the first one. Later saves change this draft's contents but not
    // which drafts exist, and telling the list to reload on every pause in
    // typing would have it flickering all afternoon.
    if (wasNew) emit('saved')
  } catch {
    // Deliberately silent; see above.
  }
}

// The same signature dirty-tracking uses, so autosave and "are there unsaved
// changes?" can never disagree about what counts as a change.
watch(() => signature(), scheduleAutosave)

function shortClock(d: Date) {
  return d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })
}

function reset() {
  cancelAutosave()
  // 上一封回信还在路上的通讯录查询，不能落到这一封上。
  bookFillToken++
  autosavedAt.value = null
  lastAutosaveAt = 0
  draftId.value = '0'
  form.subject = ''
  form.body = ''
  quoted.value = ''
  quoteOpen.value = true
  form.format = 'HTML'
  form.signatureId = '0'
  form.sendMode = 'SEPARATE'
  attachments.value = []
  selected.value = []
  ccSelected.value = []
  bccSelected.value = []
  // 上一封点开过抄送，不该让下一封一开就摆着两个空格子。
  ccOpen.value = false
  bccOpen.value = false
  replyCtx.replyToInboundId = '0'
  replyCtx.forwardInboundId = '0'
  replyCtx.forwardAsAttachment = false
  preview.value = null
  scheduleLocal.value = ''
  scheduleOpen.value = false
  markClean()
}

async function loadSignatures() {
  const d = await get<{ signatures: Signature[] }>('/email-signatures')
  signatures.value = d.signatures ?? []
  const def = signatures.value.find((s) => s.isDefault)
  if (def) form.signatureId = def.id
  // Applying the tenant default is the app's doing, not the user's, so it must
  // not register as unsaved work. Guarded because this resolves asynchronously
  // and must never overwrite a baseline once somebody has started writing.
  if (!hasContent()) markClean()
}

// Inserts at the cursor rather than appending, so a variable can be dropped
// into the middle of a sentence that is already written.
// ---------------------------------------------------------------- templates

const templates = ref<ComposeTemplate[]>([])

// 每次点开下拉都重新拉，不缓存。
//
// 从前拉一次就记住了，而这个写信框在页面上是常驻的：第一次点开时还没有模板，
// 人照着提示去侧栏建了七个，回来一点还是「还没有模板」——直到刷新整页。
// 客户就是这么撞上的。一次请求几毫秒，换一个永远是真的列表。
async function loadTemplates() {
  const d = await get<{ templates: ComposeTemplate[] }>('/email-templates')
  templates.value = d.templates ?? []
}

// Same conversions the dialogs use, for the same reasons: a plain-text
// template handed to the rich editor raw would lose its line breaks, and an
// HTML template dropped into the textarea would arrive as literal markup.
function tplTextToHTML(s: string) {
  const div = document.createElement('div')
  div.textContent = s
  return div.innerHTML.replace(/\r?\n/g, '<br>')
}

function tplHTMLToText(html: string) {
  // Parsed, not innerHTML-ed into the live document. The content was
  // sanitised on every write, but the cheap way is also the safe way here.
  return new DOMParser().parseFromString(html, 'text/html').body.textContent ?? ''
}

function bodyIsBlank(): boolean {
  if (form.format === 'HTML') {
    return tplHTMLToText(form.body).trim() === ''
  }
  return form.body.trim() === ''
}

// 上一次套进正文的是哪个模板、套之前正文是什么。有了它，同一个模板点几次
// 正文都只有一份，换模板是换掉而不是叠上去——规则和测试都在 lib/mailTemplateApply。
const lastTemplate = ref<AppliedTemplate | null>(null)

function applyTemplate(tp: ComposeTemplate) {
  // The subject fills only when blank: a reply's "Re: ..." is the thread's
  // identity and must survive a template.
  if (tp.subject && !form.subject.trim()) {
    form.subject = tp.subject
  }
  let content = tp.content
  if (form.format === 'HTML' && tp.bodyFormat !== 'HTML') {
    content = tplTextToHTML(content)
  } else if (form.format !== 'HTML' && tp.bodyFormat === 'HTML') {
    content = tplHTMLToText(content)
  }
  const r = applyTemplateToBody({
    body: form.body, format: form.format, isBlank: bodyIsBlank(),
    templateId: tp.id, content, last: lastTemplate.value,
  })
  form.body = r.body
  lastTemplate.value = r.last
  if (r.kind === 'unchanged') {
    // 点了第二次。说一声「已经是它了」，而不是再弹一次「已套用」——那会让人
    // 以为又加了一遍。
    ElMessage.info(t('emails.templateAlreadyApplied'))
    return
  }
  if (form.sendMode === 'MERGED' && /\{\{\s*[a-z_]/.test(tp.content + tp.subject)) {
    // Merged mode sends one identical mail to everyone, so per-recipient
    // variables cannot resolve. The send-time guard would refuse it anyway;
    // saying it now saves the round trip.
    ElMessage.warning(t('emails.templateMergedVars'))
  } else {
    ElMessage.success(t('emails.templateApplied'))
  }
}

function insertVariable(name: string) {
  const tag = `{{${name}}}`
  const el = bodyInput.value?.textarea as HTMLTextAreaElement | undefined
  if (!el) {
    form.body += tag
    return
  }
  const start = el.selectionStart ?? form.body.length
  const end = el.selectionEnd ?? start
  form.body = form.body.slice(0, start) + tag + form.body.slice(end)
  // nextTick, not requestAnimationFrame: the caret has to be placed after
  // Vue has written the new value into the DOM. A frame callback can run
  // first, in which case the range is set on the old text and the later
  // update drops the caret back to position 0 — so whatever you typed next
  // landed at the very start of the message.
  nextTick(() => {
    el.focus()
    el.setSelectionRange(start + tag.length, start + tag.length)
  })
}

// Switching format clears what somebody wrote, because silently rewriting
// their markup into text (or the reverse) loses work in a way that is hard to
// undo. Starting clean is blunter but honest.
//
// The quoted original is not their writing, though, and it used to go with
// it: switching format made the ··· vanish along with the mail being replied
// to. Converting it costs nothing — nobody typed it, so nothing of theirs is
// mangled — and losing the original is far worse than losing its formatting.
function onFormatChange() {
  const to = form.format
  if (form.body.trim() === '') {
    convertQuote(to)
    return
  }
  ElMessageBox.confirm(t('emails.formatSwitchHint'), t('emails.formatSwitch'), {
    type: 'warning',
  })
    .then(() => {
      form.body = ''
      convertQuote(to)
    })
    .catch(() => {
      form.format = to === 'HTML' ? 'TEXT' : 'HTML'
    })
}

// Rewrites the quote into the format now in force. HTML → text keeps the
// words and drops the tags; text → HTML re-wraps them in a blockquote. The
// round trip loses the original's markup, which is the same bargain the body
// makes, but the quote itself always survives.
function convertQuote(to: string) {
  if (!quoted.value) return
  if (to === 'TEXT') {
    const text = quoted.value
      .replace(/<br\s*\/?>/gi, '\n')
      .replace(/<\/(p|div|blockquote|tr|li|h[1-6])>/gi, '\n')
      .replace(/<[^>]*>/g, '')
      .replace(/&nbsp;/g, ' ')
      .replace(/&lt;/g, '<')
      .replace(/&gt;/g, '>')
      .replace(/&amp;/g, '&')
      .replace(/\n{3,}/g, '\n\n')
      .trim()
    // Prefixed the way every plain-text client quotes, so the recipient sees
    // a quote rather than an unmarked wall of somebody else's words.
    quoted.value = '\n\n' + text.split('\n').map((l) => `> ${l}`).join('\n')
    return
  }
  quoted.value = `<blockquote>${escapeText(quoted.value.replace(/^> ?/gm, '').trim())}</blockquote>`
}

function insertVariableRich(name: string) {
  variablePickerOpen.value = false
  if (form.sendMode === 'MERGED') {
    // One shared body cannot carry a per-recipient value; better refused at
    // the button than bounced by the server at send time.
    ElMessage.warning(t('emails.mergedNoVars'))
    return
  }
  document.execCommand('insertText', false, `{{${name}}}`)
}

function humanSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

// 点「预览」时才去要地址，不在上传时预取：签出来的地址是短命的，列表里每个
// 附件都提前签一份，等于给没人看的附件也白签一次（和收信那边办公文档的做法
// 一致，见 attachment.go 里那段注释）。
const linksBusy = ref('')

async function openDraftAttachment(a: PendingFile) {
  linksBusy.value = a.fileKey
  try {
    const d = await post<{ files: DraftAttachmentLinks[] }>('/email-attachments/preview', {
      files: [{ fileKey: a.fileKey, fileName: a.fileName }],
    })
    const file = d.files?.[0]
    if (!file) throw new Error('no links')
    switch (draftPreviewKind(file)) {
      case 'direct':
        window.open(file.previewUrl, '_blank', 'noopener')
        return
      case 'sheet':
        window.open(draftSheetHref(file), '_blank', 'noopener')
        return
      default:
        // 看不了就退成下载——人要的是"看看里面是什么"，下载一样能达到，
        // 而一句「不支持预览」什么也不给，等于让他自己再想办法。
        if (file.downloadUrl) {
          window.open(file.downloadUrl, '_blank', 'noopener')
          return
        }
        ElMessage.warning(t('emails.previewUnavailable'))
    }
  } catch {
    ElMessage.error(t('emails.previewUnavailable'))
  } finally {
    linksBusy.value = ''
  }
}

// Bytes go browser-to-bucket; only the key comes back. The file is not
// registered yet — that happens inside the transaction that creates the send,
// so a message can never go out before its attachment row exists.
async function uploadAttachment(file: File) {
  try {
    const p = await post<{ fileKey: string; uploadUrl: string }>('/email-attachments/presign', {
      fileName: file.name,
    })
    const put = await fetch(p.uploadUrl, {
      method: 'PUT',
      body: file,
      headers: { 'Content-Type': file.type || 'application/octet-stream' },
    })
    if (!put.ok) throw new Error(String(put.status))
    attachments.value.push({ fileName: file.name, fileKey: p.fileKey, size: file.size })
  } catch {
    ElMessage.error(t('emails.uploadFailed', { n: file.name }))
  }
  return false
}

async function doPreview() {
  // Merged mode previews against nobody: whatever fails to resolve is
  // exactly the set of per-recipient variables, which one shared body
  // cannot carry — surfacing them here is what blocks the send.
  const r =
    form.sendMode === 'MERGED'
      ? { contactId: '0', name: '', email: '', customerId: '0', customerName: '' }
      : selected.value[0]
  previewing.value = true
  try {
    preview.value = await post<Preview>('/email-campaigns/preview', {
      subject: form.subject,
      body: fullBody(),
      bodyFormat: form.format,
      signatureId: form.signatureId,
      recipient: {
        contactId: r.contactId,
        name: r.name,
        email: r.email,
        customerId: r.customerId,
        customerName: r.customerName,
      },
    })
  } finally {
    previewing.value = false
  }
}

// ------------------------------------------------------------ scheduling
//
// The zone is the point of this dialog. "Nine in the morning" is a promise
// about the customer's morning, not ours, and the two are eight hours and a
// daylight-saving rule apart — so the person picks the zone they are thinking
// in and sees, before committing, what that means on their own clock.

const scheduleOpen = ref(false)
const scheduleZone = ref(localZone())
const scheduleLocal = ref('')

const zones = computed(() => {
  const mine = localZone()
  const list = [
    mine,
    'Asia/Shanghai',
    'Asia/Tokyo',
    'Asia/Dubai',
    'Europe/London',
    'Europe/Madrid',
    'Europe/Berlin',
    'America/New_York',
    'America/Chicago',
    'America/Los_Angeles',
    'America/Sao_Paulo',
    'America/Mexico_City',
    'Australia/Sydney',
  ].filter((z, i, all) => all.indexOf(z) === i)
  return list.map((z) => ({
    value: z,
    label: `${z} (${offsetLabel(z)})${z === mine ? ' · ' + t('emails.scheduleHere') : ''}`,
  }))
})

// Presets in the chosen zone, not ours: "tomorrow morning" means the
// customer's tomorrow, which is the whole reason the zone was picked.
const quickPicks = computed(() => {
  const nowThere = wallClockIn(new Date(), scheduleZone.value)
  return [
    { key: 'tonight', label: t('emails.quickTonight'), wall: wallAt(nowThere, 0, 18) },
    { key: 'tomorrow', label: t('emails.quickTomorrow'), wall: wallAt(nowThere, 1, 8) },
    {
      key: 'monday',
      label: t('emails.quickMonday'),
      wall: wallAt(nowThere, daysToWeekday(nowThere, 1), 8),
    },
  ]
})

const scheduleAt = computed(() => {
  if (!scheduleLocal.value) return ''
  const at = zonedToInstant(scheduleLocal.value, scheduleZone.value)
  return at ? at.toISOString() : ''
})

const scheduleError = computed(() => {
  if (!scheduleAt.value) return ''
  return new Date(scheduleAt.value).getTime() <= Date.now() ? t('emails.schedulePast') : ''
})

// What the chosen moment reads as here. Stated even when the zone is our own —
// the sentence is the confirmation, and a preview that vanishes for local
// sends would make the local case the untrustworthy one.
const schedulePreview = computed(() => {
  if (!scheduleAt.value) return ''
  return t('emails.scheduleReads', { when: readableLocal(new Date(scheduleAt.value)) })
})

function readableLocal(at: Date) {
  return new Intl.DateTimeFormat(locale.value, {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(at)
}

function applyQuick(p: { wall: string }) {
  scheduleLocal.value = p.wall
}

function openSchedule() {
  if (!scheduleLocal.value) {
    applyQuick(quickPicks.value[1])
  }
  scheduleOpen.value = true
}

async function doSchedule() {
  if (!scheduleAt.value || scheduleError.value) return
  if (!(await readyToSend())) return
  scheduleOpen.value = false
  await submitSend(scheduleAt.value)
}

// Guards the whole click-to-confirm stretch, not just the network call:
// without it a double click stacks two confirm dialogs, and confirming both
// sends the mail twice.
let sendFlowBusy = false

async function doSend() {
  if (sendFlowBusy) return
  sendFlowBusy = true
  try {
    await doSendInner()
  } catch {
    /* the person cancelled the confirm — not an error */
  } finally {
    sendFlowBusy = false
  }
}

async function doSendInner() {
  if (!(await readyToSend())) return
  const headCount =
    selected.value.length +
    (form.sendMode === 'MERGED' ? ccSelected.value.length + bccSelected.value.length : 0)
  await ElMessageBox.confirm(
    form.sendMode === 'MERGED'
      ? t('emails.confirmSendMerged', { n: headCount })
      : t('emails.confirmSend', { n: headCount }),
    t('emails.confirmSendTitle'),
    { type: 'warning' },
  )
  await submitSend('')
}

// The preview-before-send rule stands — "Dear {{contact_name}}," is not
// recoverable — but the machine can run the preview itself. Only a preview
// that fails to resolve stops the send, and then the panel says why.
//
// A scheduled send needs this every bit as much as an immediate one: the mail
// goes out unattended, so nobody will be watching when the gap where the name
// should be reaches the customer.
async function readyToSend() {
  if (!preview.value) {
    await doPreview()
    if (!preview.value) return false
  }
  if (preview.value.missingVariables?.length) {
    ElMessage.warning(t('emails.missingVars', { v: preview.value.missingVariables.join('、') }))
    return false
  }
  return true
}

// One path for both buttons: an empty `at` means now. Sending and scheduling
// differ by a timestamp and nothing else — the queue holds every mail either
// way, and only the moment it becomes due changes.
async function submitSend(at: string) {
  // 立即发送会被推后一个撤回窗口，而不是零秒 —— 那个窗口就是撤回本身。
  // 使用者自己挑的时间不动：那种信可以从「已定时」里从容取消。
  //
  // 窗口设为 0 时不设 scheduled_at，而不是设成「此刻」：两者对 worker 效果
  // 一样，但一个空字段比一个刚好等于 now() 的时间戳更不容易在日后被误读成
  // 「这封信被定时过」。
  const undoable = at === '' && undoSeconds.value > 0
  if (undoable) {
    at = new Date(Date.now() + undoSeconds.value * 1000).toISOString()
  }
  sending.value = true
  try {
    // A draft that is being sent goes through its own endpoint so the row is
    // removed once the mail is queued — otherwise every sent draft would
    // linger in the folder as a duplicate of something already gone out.
    if (draftId.value !== '0') {
      await post('/email-drafts', draftPayload())
      const wrapped = await post<{ result: CreateResult }>(
        `/email-drafts/${draftId.value}/send${at ? `?scheduled_at=${encodeURIComponent(at)}` : ''}`,
      )
      reportResult(wrapped.result, at, undoable)
      emit('sent')
      close(false)
      return
    }
    const res = await post<CreateResult>('/email-campaigns', {
      subject: form.subject,
      body: fullBody(),
      bodyFormat: form.format,
      signatureId: form.signatureId,
      kind: 'MARKETING',
      sendMode: form.sendMode,
      cc: form.sendMode === 'MERGED' ? ccSelected.value.map(asProto) : [],
      bcc: form.sendMode === 'MERGED' ? bccSelected.value.map(asProto) : [],
      accountId: String(fromAccount.value || 0),
      replyToInboundId: replyCtx.replyToInboundId,
      forwardInboundId: replyCtx.forwardInboundId,
      forwardAsAttachment: replyCtx.forwardAsAttachment,
      disableTracking: !trackOpens.value,
      scheduledAt: at,
      attachments: attachments.value.map((a) => ({
        fileName: a.fileName,
        fileKey: a.fileKey,
      })),
      recipients: selected.value.map(asProto),
    })
    reportResult(res, at, undoable)
    emit('sent')
    close(false)
  } finally {
    sending.value = false
  }
}

// A caller who asked for 40 and got 37 queued is told which three did not go
// and why, rather than being left to notice the number later.
// The undo toast. A plain ElMessage whose body carries the 撤回 button, held
// open exactly as long as the mail is still cancellable — when the toast
// goes, so did the mail.
function showUndoToast(res: CreateResult) {
  const handle = ElMessage({
    type: 'success',
    duration: undoSeconds.value * 1000,
    // Inline styles, not classes: the toast mounts at the document body,
    // outside this component's scoped CSS.
    message: () =>
      h('span', { style: 'display:inline-flex;align-items:center;gap:12px' }, [
        h('span', t('emails.queuedAll', { no: res.campaignNo, n: res.queued })),
        h(
          'a',
          {
            style: 'color:var(--el-color-primary);font-weight:600;cursor:pointer;white-space:nowrap',
            onClick: () => {
              handle.close()
              undoSend(res.campaignId)
            },
          },
          t('emails.undoSend'),
        ),
      ]),
  })
}

async function undoSend(campaignId: string) {
  try {
    const d = await post<{ cancelled: number; draftId: string }>(
      `/email-scheduled/${campaignId}/cancel`,
      {},
      quietErrors,
    )
    // The server has already turned the cancelled send back into a draft;
    // opening it puts the person exactly where they were before 发送 —
    // which is the whole promise of the button.
    ElMessage.success(t('emails.undone'))
    emit('update:modelValue', true)
    await nextTick()
    await openDraft(d.draftId)
  } catch (e) {
    // Almost always the race: the worker sent it inside the window. The
    // server's message says exactly that.
    const env = e as { message?: string }
    ElMessage.warning(env.message || t('emails.undoTooLate'))
  }
}

function reportResult(res: CreateResult, at = '', undoable = false) {
  const skipped = (res.suppressed?.length ?? 0) + (res.needsReview?.length ?? 0)
  if (skipped === 0) {
    if (undoable) {
      showUndoToast(res)
      return
    }
    if (at) {
      ElMessage.success(
        t('emails.scheduledAll', { n: res.queued, when: readableLocal(new Date(at)) }),
      )
      return
    }
    ElMessage.success(t('emails.queuedAll', { no: res.campaignNo, n: res.queued }))
    return
  }
  if (undoable) {
    // Some recipients were skipped, which the alert below explains — but the
    // ones that queued are still cancellable, and the alert must not eat the
    // window silently.
    showUndoToast(res)
  }
  const lines: string[] = []
  res.suppressed?.forEach((s) =>
    lines.push(`${s.email || s.name} — ${t(`emails.skipReasons.${s.reason}`, s.reason)}`),
  )
  res.needsReview?.forEach((s) => lines.push(`${s.email || s.name} — ${s.reason}`))
  ElMessageBox.alert(lines.join('\n'), t('emails.partialTitle', { n: res.queued, s: skipped }), {
    customClass: 'pre-alert',
  })
}

// Every way out of the composer funnels through here — the footer button, the
// X, and Escape — so the guard cannot be walked around.
//
// 从前这里写着「接在 el-dialog 的 :before-close 上」。那个钩子随着 el-dialog
// 一起没了——现在关窗的每一条路（底下的取消、标题条的 ✕、Esc）都是先问
// requestClose，它拿到"确实要放弃"才调这里。
// Closing resets. Two bugs lived here: the cancel button was wired as
// `@click="close"`, so Vue handed it the MouseEvent — a truthy value — and
// the composer emitted "stay open" instead of closing. And state was only
// reset when opening, so cancelling a draft left draftId set: the next fresh
// compose skipped its reset, opened showing the previous draft, and sending
// it would have deleted that draft.
function close(v: boolean) {
  if (!v) reset()
  emit('update:modelValue', v)
}

// Cancelling bins whatever is in the composer. Ask first — but only when there
// is something to lose, because confirming an untouched form is pure friction.
async function confirmDiscard() {
  if (!isDirty()) return true
  try {
    await ElMessageBox.confirm(t('emails.discardHint'), t('emails.discardTitle'), {
      confirmButtonText: t('emails.discard'),
      cancelButtonText: t('emails.keepEditing'),
      type: 'warning',
    })
    return true
  } catch {
    // Rejects on "keep editing" and on dismissing the confirm itself.
    return false
  }
}

async function requestClose() {
  if (await confirmDiscard()) close(false)
}

// ---------------------------------------------------------- 窗口那三档 ---
//
// dock：停在右下角，后面那一页照常用。默认。大小可以拖（见下面 startResize）。
// full：最大化，铺满整个屏幕，写长信、贴大段引用时用。
// min ：只剩标题条。写到一半要回去翻另一封信时用，内容一个字都不丢。
type Pane = 'dock' | 'full' | 'min'

const PANE_KEY = 'mail.composerPane'

// 记在本地：习惯用大窗的人不该每写一封信就再点一次。收起那一档**不记**
// ——它是「我先去看一眼别的」，不是一种偏好；记下来的话下次打开是一条
// 标题条，看着像写信框坏了。
function readPane(): Pane {
  try {
    return localStorage.getItem(PANE_KEY) === 'full' ? 'full' : 'dock'
  } catch {
    // 无痕模式、被沙箱掐掉的 storage。记不住而已，不该连框都开不出来。
    return 'dock'
  }
}
const pane = ref<Pane>(readPane())
// 收起之前是哪一档。展开要回到**那一档**，不是回到默认的停靠——放大着写了
// 半天、收起去翻一封信、再展开却缩回小窗，是那种一次就够烦人的事。
const paneBeforeMin = ref<Pane>(pane.value)
function setPane(next: Pane) {
  if (next === 'min') {
    if (pane.value !== 'min') paneBeforeMin.value = pane.value
  } else {
    // 先切再记。反过来写的话，storage 一抛异常（无痕模式）按钮就成了死的，
    // 而"记不住偏好"和"点了没反应"是两码事。
    try {
      localStorage.setItem(PANE_KEY, next)
    } catch {
      /* 记不住就算了 */
    }
  }
  pane.value = next
}
// 标题条上那颗按钮：收起的时候它是「展开」，回到收起之前那一档。
function toggleMinimize() {
  setPane(pane.value === 'min' ? paneBeforeMin.value : 'min')
}

// ---- 停靠窗的大小：拖左边、上边、左上角改，记在本地 ----
//
// 算术在 lib/composerSize：窗子贴右下角，往左拖变宽、往上拖变高，夹在最小值
// 和屏幕之间。这里只管指针事件。指针捕获在把手上，拖快了指针飞出把手也不断。
function safeStorage(): Storage | null {
  try {
    return localStorage
  } catch {
    return null
  }
}
const dockSize = ref<Size>(readComposerSize(safeStorage()))
// 记的是像素，但屏幕可能比上次小（换了台笔记本）：min() 兜住，不然窗子会
// 伸到屏幕外面去。
const dockStyle = computed(() => ({
  width: `min(${dockSize.value.w}px, calc(100vw - ${COMPOSER_MARGIN}px))`,
  height: `min(${dockSize.value.h}px, calc(100vh - ${COMPOSER_MARGIN}px))`,
}))
function startResize(edge: ResizeEdge, e: PointerEvent) {
  if (e.button !== 0) return
  e.preventDefault()
  const handle = e.currentTarget as HTMLElement
  const start = { ...dockSize.value }
  const origin = { x: e.clientX, y: e.clientY }
  const move = (ev: PointerEvent) => {
    dockSize.value = resizedSize(start, edge, ev.clientX - origin.x, ev.clientY - origin.y, {
      w: window.innerWidth,
      h: window.innerHeight,
    })
  }
  const stop = () => {
    handle.removeEventListener('pointermove', move)
    handle.removeEventListener('pointerup', stop)
    handle.removeEventListener('pointercancel', stop)
    writeComposerSize(safeStorage(), dockSize.value)
  }
  handle.setPointerCapture(e.pointerId)
  handle.addEventListener('pointermove', move)
  handle.addEventListener('pointerup', stop)
  handle.addEventListener('pointercancel', stop)
}

// ---- 拖文件进窗子 = 加附件 ----
//
// 图片拖进正文那块由 MailEditor 接住插成正文里的图，它会 preventDefault，
// 事件冒到这里时 defaultPrevented 已经是 true，这里就不再当附件收一遍。
// 其余文件、以及拖到正文以外任何位置的文件，走回形针那条上传路
// （uploadAttachment）。
//
// dragDepth 是计数不是布尔：拖着经过子元素时 dragenter/dragleave 成对连发，
// 只记布尔的话罩层会闪。
const dragDepth = ref(0)
function carriesFiles(e: DragEvent): boolean {
  return !!e.dataTransfer && Array.from(e.dataTransfer.types).includes('Files')
}
function onDragEnter(e: DragEvent) {
  if (!carriesFiles(e)) return
  e.preventDefault()
  dragDepth.value++
}
function onDragOver(e: DragEvent) {
  if (carriesFiles(e)) e.preventDefault()
}
function onDragLeave(e: DragEvent) {
  if (!carriesFiles(e)) return
  dragDepth.value = Math.max(0, dragDepth.value - 1)
}
function onDropFiles(e: DragEvent) {
  dragDepth.value = 0
  if (!carriesFiles(e) || e.defaultPrevented) return
  e.preventDefault()
  for (const file of Array.from(e.dataTransfer?.files ?? [])) void uploadAttachment(file)
}
// 每次打开都从记住的那一档开始（而不是上次关窗时碰巧收起着）。
watch(
  () => props.modelValue,
  (open) => {
    if (!open) {
      document.removeEventListener('keydown', onDocumentEsc)
      restoreFocus()
      return
    }
    pane.value = readPane()
    paneBeforeMin.value = pane.value
    focusBeforeOpen.value = document.activeElement as HTMLElement | null
    document.addEventListener('keydown', onDocumentEsc)
    // 焦点送进框里。送到框本身而不是第一个输入框：第一个是收件人的远程搜索
    // 框，一聚焦就弹出下拉，而人多数时候是来回复的、收件人早就填好了。
    void nextTick(() => shell.value?.focus())
  },
)
// 组件被销毁时框可能还开着（切页面、弹窗关掉）。监听留在 document 上的话，
// 下一次 Esc 会打到一个已经不存在的框上。
onBeforeUnmount(() => document.removeEventListener('keydown', onDocumentEsc))

// 标题条上写什么。收起来之后这行字是唯一的线索，所以写收件人和主题，
// 而不是干巴巴一个「写邮件」。aria-label 用的是同一句：屏幕读出来的名字
// 和眼睛看到的标题该是一个。
const composerTitle = computed(() => {
  const subject = form.subject.trim()
  if (subject) return subject
  const to = selected.value.length
  if (to > 0) return t('emails.composeTo', { n: to })
  return t('emails.compose')
})

// ---- Esc 关窗。**必须听在 document 上。** ----
//
// 绑在写信框那个 section 上不行：从列表点「写邮件」之后焦点还留在那颗按钮上，
// 而写信框是 Teleport 到 body 的另一棵子树——按 Esc 根本传不到它身上，于是
// 「点开就按 Esc」这条最常走的路一点反应都没有。从前 el-dialog 是听在
// document 上的，换掉它就得自己补回来。
//
// 但不能见 Esc 就关：定时发送、插入变量、「要放弃这封信吗」都是 Element 自己
// 的对话框，它们各自也吃 Esc。那时该关的是它们，不是整个写信框——一次误关
// 丢的是一整封信。所以先看有没有别的浮层开着，有就让给它。
function anyElementOverlayOpen() {
  return [...document.querySelectorAll('.el-overlay')].some(
    (o) => getComputedStyle(o).display !== 'none',
  )
}
function onDocumentEsc(e: KeyboardEvent) {
  if (e.key !== 'Escape' || !props.modelValue) return
  // 收起着的时候 Esc 不算数：那时它是一条标题条，不是一个"开着的框"。
  if (pane.value === 'min' || anyElementOverlayOpen()) return
  e.stopPropagation()
  void requestClose()
}

// ---- 焦点 ----
//
// **不做 focus trap**，这是有意的：这个框是非模态的，后面那一页本来就该能用
// （能选中、能复制，这正是这次改动的理由）。把 Tab 圈死在框里，等于用键盘的
// 人回到了从前那个"外面什么都碰不了"的状态。WAI-ARIA 对非模态对话框的规矩
// 也是这样：不困住焦点，但**要**打开时把焦点送进去、关上时还回去。
const focusBeforeOpen = ref<HTMLElement | null>(null)
const shell = ref<HTMLElement | null>(null)
function restoreFocus() {
  const el = focusBeforeOpen.value
  focusBeforeOpen.value = null
  // 还在页面上才还回去：那颗按钮可能已经随着列表重绘没了。
  if (el && document.contains(el)) el.focus()
}
</script>

<style scoped>
/* ------------------------------------------------------------ 窗口本身 ---
   停靠的浮层，没有遮罩。z-index 取 1900，夹在两头之间：

   · 要压住页面本身的内容；
   · 又要**低于** Element 自己那套对话框（它从 2000 起往上发号）——定时发送、
     插入变量、「要放弃这封信吗」都是它发的号，压过它们的话，人会看到一个
     点不着的确认框。

   页面里还有两个比 1900 高的：邮件列表的右键菜单（4000）和船期提醒那个铃铛
   气泡（5000，挂在 Shell 上，每一页都在）。它们盖在写信框上面是对的——那两个
   都是"点一下弹出来、看完就走"的东西，正在写的信不该把它们压住。 */
.composer {
  position: fixed;
  z-index: 1900;
  display: flex;
  flex-direction: column;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-light);
  border-radius: 10px 10px 0 0;
  box-shadow: 0 8px 32px rgb(0 0 0 / 24%);
  overflow: hidden;
}
/* 右下角。和 Gmail 一样贴着右边、贴着底——**贴底**是关键：写信框不该
   遮住列表的上半截，那里正是人要照着抄的东西。
   宽高由行内样式给（dockStyle，人拖出来的那个大小）；这里的是兜底。 */
.composer.is-dock {
  right: 24px;
  bottom: 0;
  width: min(620px, calc(100vw - 48px));
  height: min(640px, calc(100vh - 48px));
}
/* 最大化：铺满整个屏幕。 */
.composer.is-full {
  inset: 0;
  width: 100vw;
  height: 100vh;
  border-radius: 0;
}
/* 改大小的把手：左边、上边、左上角，各一条看不见的窄带，光标一到就变。
   压在标题条上面（z-index）——上边那条本来就和标题条重叠。 */
.resize-handle {
  position: absolute;
  z-index: 2;
  touch-action: none;
}
.resize-w {
  top: 0;
  bottom: 0;
  left: 0;
  width: 6px;
  cursor: ew-resize;
}
.resize-n {
  top: 0;
  right: 0;
  left: 0;
  height: 6px;
  cursor: ns-resize;
}
.resize-nw {
  top: 0;
  left: 0;
  width: 14px;
  height: 14px;
  cursor: nwse-resize;
}
/* 拖着文件经过时的罩层。不接指针事件：drop 要落到底下的元素上。 */
.drop-files {
  position: absolute;
  inset: 0;
  z-index: 3;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgb(74 115 168 / 12%);
  border: 2px dashed var(--el-color-primary);
  border-radius: inherit;
  font-size: 15px;
  font-weight: 600;
  color: var(--el-color-primary);
  pointer-events: none;
}
/* 收起：只剩标题条。宽度收窄，免得一条空条横在屏幕下方。 */
.composer.is-min {
  right: 24px;
  bottom: 0;
  width: min(360px, calc(100vw - 48px));
  height: auto;
}
.composer-bar {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 8px 8px 8px 14px;
  background: var(--el-color-primary);
  color: #fff;
  flex: none;
}
.composer.is-min .composer-bar {
  cursor: pointer;
}
.composer-title {
  flex: 1;
  min-width: 0;
  font-size: 13px;
  font-weight: 600;
}
.ellipsis {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.composer-btn {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  padding: 0;
  border: 0;
  border-radius: 4px;
  background: transparent;
  color: inherit;
  cursor: pointer;
}
.composer-btn:hover {
  background: rgb(255 255 255 / 18%);
}
.composer-btn:focus-visible {
  outline: 2px solid #fff;
  outline-offset: -2px;
}
/* 中间那段自己滚。写信框长短不一（引用展开、附件一堆），而标题条和底下
   那排按钮必须一直在眼前——尤其是「发送」。 */
.composer-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 16px 18px 4px;
}
.composer-foot {
  flex: none;
  padding: 10px 18px 12px;
  border-top: 1px solid var(--el-border-color-lighter);
  background: var(--el-bg-color);
}
/* 窄屏上那排按钮要换行，不能被裁掉。
   外层 overflow:hidden，而那一排是 justify-content:flex-end 的——放不下时
   先被切掉的是**左边**，也就是「取消」和「存草稿」，而且不留滚动条：手机上
   点不着，也看不出少了东西。换行比挤成一行重要。 */
.composer-foot .foot {
  flex-wrap: wrap;
  row-gap: 8px;
}
/* 换行之后那个撑开的空格没意义了，反而会把按钮推成一列。 */
.composer-foot .foot-grow {
  flex: 1 0 0;
  min-width: 0;
}

/* The composer follows the same rhythm as the list it opens over. Element's
   default form spacing is built for settings pages, where every row is a
   separate decision; a compose window is one continuous act and reads better
   tightened up. */
/* 那两条提示是一句话，按一句话排：Element 给 alert 的内边距是按「页面顶上
   一条横幅」设的，在写信框里它吃掉的正是正文的高度。 */
.privacy {
  margin-bottom: 8px;
  padding: 6px 12px;
  border-radius: var(--mail-radius);
}
.privacy :deep(.el-alert__content) {
  font-size: 12px;
}
.compose-form {
  margin-bottom: 4px;
}
.compose-form :deep(.el-form-item) {
  margin-bottom: 10px;
}
/* 单选框和那句说明排一行，挤不下再折。 */
.mode-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px 10px;
  width: 100%;
}
.compose-form :deep(.el-form-item__label) {
  font-size: var(--mail-sub);
  color: var(--el-text-color-secondary);
}
/* The footer is a bar, not a row of equals: send is the act, the rest are
   ways out of it. */
.foot {
  display: flex;
  align-items: center;
  gap: 8px;
  justify-content: flex-end;
}
.foot-grow {
  flex: 1;
}
.autosaved {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  white-space: nowrap;
}
.recip-box,
.body-box {
  width: 100%;
}
.recip-bar,
.var-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.grow {
  flex: 1;
}
.count,
.var-hint {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.tpl-item-meta {
  margin-left: 8px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.tagm {
  margin-left: 6px;
}
.preview {
  margin-top: 6px;
  background: var(--el-fill-color-lighter);
}
.preview-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
  font-size: 13px;
}
.preview-subject {
  padding-bottom: 8px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  font-weight: 600;
}
.preview-body {
  margin: 10px 0 0;
  max-height: 220px;
  overflow: auto;
  white-space: pre-wrap;
  font-family: inherit;
  font-size: 13px;
  line-height: 1.6;
}
.miss {
  margin-top: 10px;
}
.attach-bar {
  display: flex;
  align-items: center;
  gap: 10px;
}
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}
/* 标签里那颗「预览」。做成文字按钮而不是图标：一排附件里图标认不出来，
   而这一颗的代价是开一个新标签页，值得说清楚是什么。 */
.att-act {
  margin-left: 6px;
  padding: 0;
  border: 0;
  background: none;
  color: inherit;
  font: inherit;
  text-decoration: underline;
  cursor: pointer;
  opacity: 0.75;
}
.att-act:hover {
  opacity: 1;
}
.att-act:disabled {
  cursor: wait;
  opacity: 0.4;
}
.egress {
  margin-top: 6px;
  font-size: 12px;
  color: var(--el-color-warning);
}
.quote-trim {
  display: inline-block;
  margin-top: 8px;
  padding: 0 10px;
  line-height: 16px;
  font-size: 14px;
  letter-spacing: 2px;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color);
  border: 1px solid var(--el-border-color);
  border-radius: 9px;
  cursor: pointer;
}
.quote-trim:hover {
  background: var(--el-fill-color-dark);
}
.quote-trim.on {
  border-color: var(--el-color-primary);
  color: var(--el-color-primary);
}
.quote-box {
  margin-top: 8px;
  padding: 8px 12px;
  max-height: 260px;
  overflow: auto;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 4px;
  background: var(--el-fill-color-lighter);
  font-size: 13px;
  line-height: 1.6;
  outline: none;
  /* 把原信关在这个框里。
     发件人的样式表在 lib/quotedMail 里就摘掉了，但**行内**的 style 属性还在
     （那正是一封信大部分的样子所在，摘了就不像它自己了），而行内也写得出
     `position: fixed`——那种元素不认 overflow，会直接飘到写信框外面盖住工具
     条，是个钓鱼面。contain 让这个框成为定位的容器并且把绘制裁掉，于是飘也
     只能在框内飘。 */
  contain: layout paint;
}
.quote-box :deep(blockquote) {
  margin: 0 0 0 8px;
  padding-left: 10px;
  border-left: 2px solid var(--el-border-color);
  color: var(--el-text-color-regular);
}
.quote-box :deep(img) {
  max-width: 100%;
}
.quote-box.plain {
  white-space: pre-wrap;
  font-family: inherit;
}
.preview-html {
  margin-top: 10px;
  max-height: 260px;
  overflow: auto;
  font-size: 13px;
  line-height: 1.6;
}
.preview-html :deep(img) {
  max-width: 100%;
}
.alt {
  margin-top: 12px;
  padding-top: 10px;
  border-top: 1px dashed var(--el-border-color);
}
.alt-head {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-bottom: 4px;
}
.var-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.foot {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
