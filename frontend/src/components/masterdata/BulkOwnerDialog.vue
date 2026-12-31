<template>
  <el-dialog :model-value="open" :title="title" width="560px" @update:model-value="emit('update:open', $event)">
    <p class="summary">{{ $t('workflowText.selected') }} <strong>{{ selectedIds.length }}</strong> {{ $t('workflowText.itemsLabelLabel') }}{{ entityLabel }}</p>
    <el-form label-position="top">
      <el-form-item :label="personLabel" required>
        <el-select
          v-model="selectedOwnerIds"
          multiple
          filterable
          collapse-tags
          collapse-tags-tooltip
          :loading="loading"
          :placeholder="$t('workflowText.searchAndSelect', { p0: personLabel })"
          style="width:100%"
        >
          <el-option v-for="employee in employees" :key="employee.id" :value="employee.id" :label="employeeLabel(employee)">
            <div class="employee-option"><span>{{ employee.name }}</span><small>{{ employee.employeeNo }}<template v-if="employee.departmentName"> · {{ employee.departmentName }}</template></small></div>
          </el-option>
        </el-select>
      </el-form-item>
    </el-form>
    <el-alert
      :title="action === 'ADD' ? $t('workflowText.newOwnersWillBeAddedAlongsideExisting') : $t('workflowText.onlySelectedOwnersWillBeRemoved')"
      type="info"
      :closable="false"
      show-icon
    />
    <template #footer>
      <el-button @click="emit('update:open', false)">{{ $t('masterDelete.close') }}</el-button>
      <el-button type="primary" :loading="saving" :disabled="!selectedOwnerIds.length" @click="submit">{{ $t('stocks.confirm') }}{{ actionLabel }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { uiText } from '../../i18n'
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { get, post } from '../../api'

interface EmployeeOption { id:number;employeeNo:string;name:string;departmentName:string }
const props = defineProps<{ open:boolean; entityType:'customer'|'supplier'; action:'ADD'|'REMOVE'; selectedIds:string[] }>()
const emit = defineEmits<{ 'update:open':[value:boolean]; saved:[] }>()
const employees=ref<EmployeeOption[]>([]),selectedOwnerIds=ref<number[]>([]),loading=ref(false),saving=ref(false)
const entityLabel=computed(()=>props.entityType==='customer'?uiText('inquiryWorkspace.customer'):uiText('menu.suppliers'))
const personLabel=computed(()=>props.entityType==='customer'?uiText('workflowText.salesOwner'):uiText('workflowText.procurementOwner'))
const actionLabel=computed(()=>props.action==='ADD'?uiText('dailyPrice.add'):uiText('quality.removeFile'))
const title=computed(()=>uiText('workflowText.ownersInBulk', { p0: actionLabel.value, p1: entityLabel.value }))
const basePath=computed(()=>props.entityType==='customer'?'/customers':'/suppliers')
function employeeLabel(employee:EmployeeOption){return `${employee.employeeNo} · ${employee.name}${employee.departmentName?` · ${employee.departmentName}`:''}`}
async function loadOptions(){loading.value=true;try{const data=await get<{employees:EmployeeOption[]}>(`${basePath.value}/owner-options`);employees.value=data.employees||[]}finally{loading.value=false}}
async function submit(){
  if(!selectedOwnerIds.value.length)return
  saving.value=true
  try{
    const idKey=props.entityType==='customer'?'customerIds':'supplierIds'
    const data=await post<{changedCount:number}>(`${basePath.value}/owners/batch`,{[idKey]:props.selectedIds,owners:selectedOwnerIds.value.map(employeeId=>({employeeId})),action:props.action})
    ElMessage.success(uiText('workflowText.ownersUpdatedLinks', { p0: props.selectedIds.length, p1: entityLabel.value, p2: actionLabel.value, p3: Number(data.changedCount||0) }))
    emit('update:open',false);emit('saved')
  }finally{saving.value=false}
}
watch(()=>props.open,(open)=>{if(!open)return;selectedOwnerIds.value=[];void loadOptions()})
</script>

<style scoped>
.summary{margin:0 0 18px;color:var(--el-text-color-regular)}.employee-option{display:flex;align-items:center;justify-content:space-between;gap:18px}.employee-option small{color:var(--el-text-color-secondary)}
</style>
