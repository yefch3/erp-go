<template>
  <el-dialog v-model="open" :title="`${dialogTitle} · ${node.portName}`" width="640px" destroy-on-close>
    <el-alert
      :title="$t('workflowText.enterTimesInOriginalEstimatesAndAll', { p0: node.timezone || $t('workflowText.localPortTime') })"
      type="info"
      :closable="false"
      show-icon
      class="hint"
    />
    <el-form :model="form" label-width="180px">
      <el-form-item v-if="showArrival" :label="$t('workflowText.originalETA')">
        <span class="original-time">{{ formatTime(node.originalEtaAt) }}</span>
      </el-form-item>
      <el-form-item v-if="showArrival" :label="$t('workflowText.latestETA')">
        <el-date-picker v-model="form.latestEtaAt" type="datetime" format="YYYY-MM-DD HH:mm" value-format="YYYY-MM-DD HH:mm" clearable style="width:100%" />
      </el-form-item>
      <el-form-item v-if="showDeparture" :label="$t('workflowText.originalETD')">
        <span class="original-time">{{ formatTime(node.originalEtdAt) }}</span>
      </el-form-item>
      <el-form-item v-if="showDeparture" :label="$t('workflowText.latestETD')">
        <el-date-picker v-model="form.latestEtdAt" type="datetime" format="YYYY-MM-DD HH:mm" value-format="YYYY-MM-DD HH:mm" clearable style="width:100%" />
      </el-form-item>
      <el-divider content-position="left">{{ actualSectionTitle }}</el-divider>
      <el-alert
        :title="actualHint"
        type="warning"
        :closable="false"
        class="hint"
      />
      <el-form-item v-if="showArrival" :label="$t('workflowText.actualArrivalATA')">
        <el-date-picker v-model="form.actualArrivalAt" type="datetime" format="YYYY-MM-DD HH:mm" value-format="YYYY-MM-DD HH:mm" clearable style="width:100%" />
      </el-form-item>
      <el-form-item v-if="showDeparture" :label="$t('workflowText.actualDepartureATDLabel')">
        <el-date-picker v-model="form.actualDepartureAt" type="datetime" format="YYYY-MM-DD HH:mm" value-format="YYYY-MM-DD HH:mm" clearable style="width:100%" />
      </el-form-item>
      <el-form-item :label="$t('customerArchive.remark')">
        <el-input v-model="form.note" type="textarea" :rows="2" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="open=false">{{ $t('masterDelete.close') }}</el-button>
      <el-button type="primary" :loading="saving" @click="save">{{ $t('emails.savedAt') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { uiText } from '../i18n'
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { post } from '../api'
import { wallClockIn, zonedToInstant } from '../lib/zonedtime'
import type { ShippingRouteNode } from '../shipping'

const props = defineProps<{
  modelValue: boolean
  scheduleId: string
  routeVersion: number
  node: ShippingRouteNode
}>()
const emit = defineEmits<{ 'update:modelValue': [boolean]; saved: [] }>()
const open = computed({ get: () => props.modelValue, set: value => emit('update:modelValue', value) })
const saving = ref(false)
const showArrival = computed(() => true)
const showDeparture = computed(() => props.node.nodeType !== 'DESTINATION')
const dialogTitle = computed(() => props.node.nodeType === 'ORIGIN' ? uiText('workflowText.editOriginTimes') : props.node.nodeType === 'DESTINATION' ? uiText('workflowText.editDestinationArrival') : uiText('workflowText.editTransshipmentTimes'))
const actualSectionTitle = computed(() => props.node.nodeType === 'DESTINATION' ? uiText('purchaseFulfillment.ata') : uiText('workflowText.actualArrivalAndDeparture'))
const actualHint = computed(() => props.node.nodeType === 'ORIGIN'
  ? uiText('workflowText.recordArrivalAndDepartureAtOriginActual')
  : props.node.nodeType === 'DESTINATION'
    ? uiText('workflowText.actualArrivalMarksTheShipmentAsArrived')
    : uiText('workflowText.enterActualArrivalAndDepartureAtTransshipment'))
const form = reactive({ latestEtaAt: '', latestEtdAt: '', actualArrivalAt: '', actualDepartureAt: '', note: '' })

function formatTime(value: string) {
  if (!value) return '—'
  const instant = new Date(value)
  return Number.isNaN(instant.getTime()) ? value : wallClockIn(instant, props.node.timezone || 'UTC')
}

function toWall(value: string) {
  if (!value) return ''
  const instant = new Date(value)
  return Number.isNaN(instant.getTime()) ? '' : wallClockIn(instant, props.node.timezone || 'UTC')
}

function toInstant(value: string) {
  if (!value) return ''
  return zonedToInstant(value, props.node.timezone || 'UTC')?.toISOString() || ''
}

function resetForm() {
  Object.assign(form, {
    latestEtaAt: toWall(props.node.latestEtaAt),
    latestEtdAt: toWall(props.node.latestEtdAt),
    actualArrivalAt: toWall(props.node.actualArrivalAt),
    actualDepartureAt: toWall(props.node.actualDepartureAt),
    note: '',
  })
}

watch(open, value => { if (value) resetForm() }, { immediate: true })

async function save() {
  saving.value = true
  try {
    await post(`/shipping/schedules/${props.scheduleId}/progress`, {
      routeNodeId: props.node.id,
      routeVersion: props.routeVersion,
      action: 'UPDATE_TIMES',
      latestEtaAt: showArrival.value ? toInstant(form.latestEtaAt) : props.node.latestEtaAt,
      latestEtdAt: showDeparture.value ? toInstant(form.latestEtdAt) : props.node.latestEtdAt,
      actualArrivalAt: showArrival.value ? toInstant(form.actualArrivalAt) : props.node.actualArrivalAt,
      actualDepartureAt: showDeparture.value ? toInstant(form.actualDepartureAt) : props.node.actualDepartureAt,
      reason: uiText('workflowText.systemRecord', { p0: dialogTitle.value }),
      note: form.note,
    })
    ElMessage.success(uiText('workflowText.portTimesUpdatedAndChangesSaved'))
    open.value = false
    emit('saved')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.hint { margin-bottom: 18px; }
.original-time { color: var(--el-text-color-secondary); }
</style>
