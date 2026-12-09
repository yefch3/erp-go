<template>
  <section class="correspondence" :aria-label="t('counterpartyMail.title')" v-loading="loading">
    <div class="mail-meta" aria-live="polite">
      <span v-if="!error && !loading">{{ t('counterpartyMail.count', { count: total }) }}</span>
      <span v-if="!error && !loading">{{ t(`counterpartyMail.scope.${scope}`) }}</span>
    </div>
    <div v-if="error" class="mail-feedback" role="alert">
      {{ t('counterpartyMail.loadError') }}
      <el-button link type="primary" @click="load">{{ t('counterpartyMail.retry') }}</el-button>
    </div>
    <div v-else-if="!loading && rows.length === 0" class="mail-feedback">{{ t('counterpartyMail.empty') }}</div>
    <div v-else-if="rows.length" class="mail-table-wrap">
      <table class="mail-table">
        <colgroup><col class="direction-col" /><col /><col class="employee-col" /><col class="time-col" /><col class="expand-col" /></colgroup>
        <thead><tr>
          <th scope="col">{{ t('counterpartyMail.direction') }}</th>
          <th scope="col">{{ t('counterpartyMail.subjectContact') }}</th>
          <th scope="col">{{ t('counterpartyMail.employee') }}</th>
          <th scope="col">{{ t('counterpartyMail.time') }}</th>
          <th scope="col"><span class="sr-only">{{ t('counterpartyMail.message') }}</span></th>
        </tr></thead>
        <tbody>
          <template v-for="row in rows" :key="keyOf(row)">
            <tr class="mail-row" :class="{ expanded: active === keyOf(row) }" @click="toggle(row)">
              <td><span :class="{ incoming: !row.outgoing }">{{ t(row.outgoing ? 'counterpartyMail.sent' : 'counterpartyMail.received') }}</span></td>
              <td>
                <button type="button" class="mail-subject" :aria-expanded="active === keyOf(row)" @click.stop="toggle(row)">
                  {{ row.subject || t('counterpartyMail.noSubject') }}
                </button>
                <span v-if="row.contactEmail || row.contactName" class="mail-contact">
                  {{ [row.contactName, row.contactEmail].filter(Boolean).join(' · ') }}
                </span>
              </td>
              <td>{{ row.employeeName || row.employeeId || '—' }}</td>
              <td><time :datetime="row.occurredAt">{{ formatDate(row.occurredAt) }}</time></td>
              <td aria-hidden="true" class="mail-chevron">{{ active === keyOf(row) ? '⌄' : '›' }}</td>
            </tr>
            <tr v-if="active === keyOf(row)" class="mail-detail">
              <td colspan="5" :aria-busy="detailLoading">
                <span v-if="detailLoading" role="status">{{ t('counterpartyMail.loading') }}</span>
                <div v-else-if="detailError" role="alert">
                  {{ t('counterpartyMail.detailError') }}
                  <el-button link type="primary" @click="loadDetail(row)">{{ t('counterpartyMail.retry') }}</el-button>
                </div>
                <template v-else-if="detail">
                  <div class="mail-body">{{ detail.bodyText || t('counterpartyMail.noBody') }}</div>
                  <div v-if="detail.attachments?.length" class="mail-files">
                    <el-button v-for="file in detail.attachments" :key="file.id" link type="primary" :disabled="downloading !== ''" @click="download(row, file)">
                      {{ file.name }}
                    </el-button>
                  </div>
                </template>
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>
    <el-pagination v-if="total > PAGE_SIZE" v-model:current-page="page" :total="total" :page-size="PAGE_SIZE" small layout="prev, pager, next" />
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { get, quietErrors, saveBlob } from '../api'
import { fetchViaRelay } from '../lib/storageRelay'

const props = defineProps<{ kind: 'customers' | 'suppliers'; partyId: string }>()
const { t, locale } = useI18n()
const PAGE_SIZE = 100
interface Attachment { id: string; name: string; url?: string }
interface Message {
  id: string; source: 'mailbox' | 'delivery'; outgoing?: boolean; subject?: string
  contactName?: string; contactEmail?: string; employeeName?: string; employeeId?: string
  occurredAt: string; bodyText?: string; attachments?: Attachment[]
}
interface Correspondence { messages?: Message[]; total?: string; scopeType?: string }

const endpoint = computed(() => `/${props.kind}/${encodeURIComponent(props.partyId)}/correspondence`)
const page = ref(1)
const rows = ref<Message[]>([])
const total = ref(0)
const scope = ref('SELF')
const loading = ref(false)
const error = ref(false)
const active = ref('')
const detail = ref<Message>()
const detailLoading = ref(false)
const detailError = ref(false)
const downloading = ref('')
let listRequest: AbortController | undefined
let detailRequest: AbortController | undefined
let downloadRequest: AbortController | undefined
const dateFormat = computed(() => new Intl.DateTimeFormat(locale.value, { dateStyle: 'short', timeStyle: 'short' }))

const keyOf = (row: Message) => `${row.source}:${row.id}`
function formatDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '—' : dateFormat.value.format(date)
}

async function load() {
  listRequest?.abort()
  detailRequest?.abort()
  downloadRequest?.abort()
  const request = new AbortController()
  listRequest = request
  active.value = ''
  detail.value = undefined
  error.value = false
  loading.value = true
  try {
    const response = await get<Correspondence>(endpoint.value, { page: page.value }, { ...quietErrors, signal: request.signal })
    if (request.signal.aborted) return
    rows.value = response.messages ?? []
    total.value = Number(response.total ?? 0)
    scope.value = response.scopeType ?? 'SELF'
  } catch {
    if (!request.signal.aborted) {
      rows.value = []
      total.value = 0
      error.value = true
    }
  } finally {
    if (!request.signal.aborted) loading.value = false
  }
}

function toggle(row: Message) {
  if (active.value === keyOf(row)) {
    detailRequest?.abort()
    downloadRequest?.abort()
    active.value = ''
    detail.value = undefined
  } else {
    void loadDetail(row)
  }
}

async function loadDetail(row: Message) {
  detailRequest?.abort()
  downloadRequest?.abort()
  const request = new AbortController()
  detailRequest = request
  active.value = keyOf(row)
  detail.value = undefined
  detailLoading.value = true
  detailError.value = false
  try {
    const response = await get<Correspondence>(endpoint.value, { source: row.source, mail_id: row.id }, { ...quietErrors, signal: request.signal })
    if (!request.signal.aborted) {
      detail.value = response.messages?.[0]
      detailError.value = !detail.value
    }
  } catch {
    if (!request.signal.aborted) detailError.value = true
  } finally {
    if (!request.signal.aborted) detailLoading.value = false
  }
}

async function download(row: Message, file: Attachment) {
  const request = new AbortController()
  downloadRequest = request
  downloading.value = file.id
  try {
    const response = await get<Attachment>(endpoint.value, { source: row.source, mail_id: row.id, attachment_id: file.id }, { ...quietErrors, signal: request.signal })
    if (request.signal.aborted) return
    const blob = await fetchViaRelay(response.url ?? '', undefined, request.signal)
    if (request.signal.aborted) return
    saveBlob(blob, response.name || file.name)
  } catch {
    if (!request.signal.aborted) ElMessage.error(t('counterpartyMail.downloadError'))
  } finally {
    if (downloadRequest === request) downloading.value = ''
  }
}

watch(endpoint, () => {
  rows.value = []
  total.value = 0
  if (page.value !== 1) page.value = 1
  else void load()
})
watch(page, load, { immediate: true })
onBeforeUnmount(() => {
  listRequest?.abort()
  detailRequest?.abort()
  downloadRequest?.abort()
})
</script>

<style scoped>
.correspondence { padding: 0 12px 20px; min-width: 0; }
.mail-meta { min-height: 38px; display: flex; justify-content: space-between; flex-wrap: wrap; align-items: center; gap: 6px; color: var(--el-text-color-secondary); font-size: 12px; }
.mail-table-wrap { overflow-x: auto; }
.mail-table { width: 100%; min-width: 470px; border-collapse: collapse; table-layout: fixed; font-size: 13px; }
.direction-col { width: 72px; }
.employee-col { width: 122px; }
.time-col { width: 164px; }
.expand-col { width: 30px; }
.mail-table th { text-align: left; padding: 6px 8px; color: var(--el-text-color-secondary); background: var(--el-fill-color-light); font-weight: 500; }
.mail-table td { padding: 6px 8px; border-bottom: 1px solid var(--el-border-color-lighter); overflow-wrap: anywhere; }
.mail-row { cursor: pointer; }
.mail-row:hover, .mail-row.expanded, .mail-detail { background: var(--el-fill-color-light); }
.mail-subject { display: block; background: transparent; border: 0; color: var(--el-text-color-primary); text-align: left; padding: 0; font: inherit; font-weight: 600; cursor: pointer; }
.mail-contact, .mail-row time { color: var(--el-text-color-secondary); font-size: 12px; }
.incoming { color: var(--el-color-success-dark-2); }
.mail-chevron { text-align: center; color: var(--el-text-color-secondary); }
.mail-detail td { padding: 10px 16px; }
.mail-body { white-space: pre-wrap; overflow-wrap: anywhere; }
.mail-files { display: flex; flex-wrap: wrap; gap: 4px 12px; margin-top: 6px; }
.mail-files .el-button + .el-button { margin-left: 0; }
.mail-feedback { padding: 16px 0; color: var(--el-text-color-secondary); }
.el-pagination { margin-top: 8px; justify-content: flex-end; }
.sr-only { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
</style>
