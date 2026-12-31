<template>
  <el-button plain type="primary" @click="open = true">{{ msg('title') }}</el-button>
  <el-dialog v-model="open" :title="msg('title')" width="min(1140px, 96vw)" append-to-body
    :close-on-click-modal="false" :close-on-press-escape="!busy" :show-close="!busy" @closed="reset">
    <p class="instructions">{{ msg('help', { name: auth.employeeName }) }}</p>
    <div class="tools">
      <input ref="fileInput" hidden type="file" accept=".xlsx,.xls" @change="choose">
      <el-button type="primary" :disabled="busy" @click="fileInput?.click()">{{ msg('choose') }}</el-button>
      <el-button :disabled="busy" @click="download">{{ msg('template') }}</el-button>
      <span>{{ filename }}</span>
    </div>
    <el-alert v-if="error" type="error" :closable="false" :title="error" />
    <template v-if="rows.length">
      <p role="status">{{ msg('summary', { total: rows.length, ready: ready.length, done, issues }) }}</p>
      <el-table :data="rows" size="small" border max-height="390" row-key="line">
        <el-table-column prop="line" :label="msg('line')" width="68" fixed />
        <el-table-column :label="t('common.status')" width="215" fixed>
          <template #default="{ row }">
            <span v-if="row.errors.length" class="problem">{{ row.errors.join(' · ') }}</span>
            <el-tag v-else :type="row.number ? 'success' : 'info'">{{ row.number || msg('ready') }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column v-for="field in fields" :key="field" :prop="'values.' + field"
          :label="heading(field, locale)" :min-width="field === 'remark' ? 210 : 135" show-overflow-tooltip />
      </el-table>
    </template>
    <template #footer>
      <span v-if="busy">{{ msg('progress', { count: processed, total }) }}</span>
      <el-button :disabled="busy" @click="open = false">{{ t('common.close') }}</el-button>
      <el-button type="primary" :loading="busy" :disabled="!ready.length || busy" @click="submit">
        {{ msg('submit', { count: ready.length }) }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import { get, post, put, quietErrors } from '../api'
import { fields, heading, scheduleWorkbook, type ImportRow } from '../lib/scheduleImport'
import type { ShippingReminderPreference, ShippingSchedule } from '../shipping'
import { scheduleLookup } from '../lib/scheduleLookup'

type Row = ImportRow & { ids?: Record<string, string>; number?: string }
const emit = defineEmits<{ imported: [] }>()
const auth = useAuthStore()
const { t, locale } = useI18n()
const msg = (key: string, params = {}) => t('scheduleImport.' + key, params)
const open = ref(false)
const busy = ref(false)
onBeforeRouteLeave(() => !busy.value)
const fileInput = ref<HTMLInputElement>()
const filename = ref('')
const error = ref('')
const rows = ref<Row[]>([])
const total = ref(0)
const processed = ref(0)
const ready = computed(() => rows.value.filter(row => row.ids && !row.errors.length && !row.number))
const done = computed(() => rows.value.filter(row => row.number).length)
const issues = computed(() => rows.value.filter(row => row.errors.length).length)

function reset() {
  filename.value = ''
  error.value = ''
  rows.value = []
  processed.value = total.value = 0
}

async function download() {
  const x = await import('xlsx')
  const book = x.utils.book_new()
  const sheet = x.utils.aoa_to_sheet([fields.map(key => heading(key, locale.value))])
  sheet['!cols'] = fields.map(() => ({ wch: 24 }))
  x.utils.book_append_sheet(book, sheet, 'Schedules')
  x.writeFile(book, 'shipping-schedules.xlsx')
}

async function choose() {
  const input = fileInput.value
  const file = input?.files?.[0]
  if (!input || !file || busy.value) return
  input.value = ''
  reset()
  filename.value = file.name
  if (!/\.xlsx?$/i.test(file.name) || file.size > 10 * 1024 * 1024) {
    error.value = msg('limit')
    return
  }
  busy.value = true
  try {
    const parsed: Row[] = await scheduleWorkbook(await file.arrayBuffer(), locale.value, msg)
    total.value = parsed.length
    const resolve = scheduleLookup(auth, locale.value, msg)
    for (const row of parsed) {
      if (!row.errors.length) row.ids = await resolve(row)
      processed.value++
    }
    rows.value = parsed
  } catch (e) {
    error.value = (e as Error)?.message || msg('badFile')
  } finally { busy.value = false }
}

async function submit() {
  if (busy.value || !ready.value.length) return
  busy.value = true
  const pending = ready.value
  total.value = pending.length
  processed.value = 0
  error.value = ''
  try {
    const { preference } = await get<{ preference: ShippingReminderPreference }>('/shipping/reminder-preferences', undefined, quietErrors)
    for (const row of pending) {
      try {
        const { schedule } = await post<{ schedule: ShippingSchedule }>('/shipping/schedules',
          { schedule: { ...row.values, ...row.ids }, confirmDuplicate: false }, quietErrors)
        // The schedule is committed even if its reminder fails. Never re-create it.
        row.number = schedule.scheduleNo
        await put('/shipping/schedules/' + schedule.id + '/reminder-rules', { leadDays: preference.leadDays ?? [7] }, quietErrors)
      } catch (e) {
        const failure = e as { code?: string; message?: string }
        if (row.number) row.errors.push(msg('reminder', { number: row.number }))
        else if (failure?.code === 'SHIPPING_POSSIBLE_DUPLICATE' || failure?.message?.includes('SHIPPING_POSSIBLE_DUPLICATE')) {
          row.errors.push(msg('existing'))
        } else row.errors.push(failure?.message || msg('failed'))
      }
      processed.value++
    }
  } catch (e) {
    error.value = (e as Error)?.message || msg('failed')
  } finally {
    busy.value = false
    if (done.value) emit('imported')
  }
}
</script>

<style scoped>
.instructions { margin: 0 0 12px; line-height: 1.7; }
.tools { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; margin-bottom: 12px; }
.tools .el-button { margin: 0; }
.problem { color: var(--el-color-danger); overflow-wrap: anywhere; }
</style>
