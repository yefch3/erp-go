<template>
  <el-dialog v-model="open" :title="$t('workflowText.recordActualDeparture')" width="min(520px, 94vw)" :close-on-click-modal="false">
    <el-alert
      :title="$t('workflowText.forHistoricalDeparturesOnlyUseLocalTime') + node.portName + $t('workflowText.separator') + timezone + $t('workflowText.separatorLabel')"
      type="info"
      :closable="false"
      show-icon
      class="historical-hint"
    />
    <el-form label-position="top" @submit.prevent="save">
      <el-form-item :label="$t('workflowText.actualDepartureATD')" required>
        <el-date-picker
          v-model="actualTime"
          type="datetime"
          value-format="YYYY-MM-DD HH:mm"
          format="YYYY-MM-DD HH:mm"
          style="width: 100%"
        />
      </el-form-item>
      <el-form-item :label="$t('workflowText.reasonForLateEntry')" required>
        <el-input v-model="reason" type="textarea" :rows="3" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button :disabled="saving" @click="open = false">{{ $t('masterDelete.close') }}</el-button>
      <el-button type="primary" :loading="saving" @click="save">{{ $t('workflowText.saveEntry') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { uiText } from '../i18n'
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { post } from '../api'
import { wallClockIn, zonedToInstant } from '../lib/zonedtime'
import type { ShippingRouteNode } from '../shipping'

const props = defineProps<{
  modelValue: boolean
  scheduleId: string
  routeVersion: number
  node: ShippingRouteNode
  recordedAt: string
}>()
const emit = defineEmits<{ 'update:modelValue': [boolean]; saved: [] }>()
const open = computed({ get: () => props.modelValue, set: value => emit('update:modelValue', value) })
const timezone = computed(() => props.node.timezone || 'UTC')
const actualTime = ref('')
const reason = ref('')
const saving = ref(false)

watch(open, visible => {
  if (!visible) return
  actualTime.value = props.recordedAt ? wallClockIn(new Date(props.recordedAt), timezone.value) : ''
  reason.value = ''
})

async function save() {
  if (saving.value) return
  const recorded = props.recordedAt ? new Date(props.recordedAt) : undefined
  const instant = recorded && actualTime.value === wallClockIn(recorded, timezone.value)
    ? recorded
    : zonedToInstant(actualTime.value ?? '', timezone.value)
  if (!instant || wallClockIn(instant, timezone.value) !== actualTime.value || instant.getTime() > Date.now()) {
    ElMessage.warning(uiText('workflowText.enterTheActualDepartureTimeInThe'))
    return
  }
  if (!reason.value.trim()) {
    ElMessage.warning(uiText('workflowText.enterReasonForLateEntry'))
    return
  }
  saving.value = true
  try {
    await post('/shipping/schedules/' + props.scheduleId + '/progress', {
      action: 'RECORD_HISTORICAL_ATD',
      routeNodeId: props.node.id,
      routeVersion: props.routeVersion,
      actualTime: instant.toISOString(),
      reason: reason.value.trim(),
    })
    ElMessage.success(uiText('workflowText.actualDepartureSaved'))
    open.value = false
    emit('saved')
  } catch {
    // The API displays validation errors. Keep both fields available for correction.
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.historical-hint { margin-bottom: 16px; }
</style>
