<template>
  <h3>{{t('shipping.negotiationLines')}}</h3>
  <div v-if="manager && eligible.length" class="cancel-bar">
    <el-button type="danger" plain size="small" :disabled="busy || !chosen.length" @click="runBatch('cancel')">{{t('shipping.cancelChosen')}}（{{chosen.length}}）</el-button>
  </div>
  <el-table class="lines" :data="current" row-key="id" size="small"
    :empty-text="t('shipping.noCurrentNegotiations')">
    <el-table-column v-if="manager && eligible.length" width="58" align="center">
      <template #header><el-checkbox :model-value="allChecked" :indeterminate="chosen.length>0 && !allChecked"
        :disabled="busy || !eligible.length" :aria-label="t('shipping.batchAction')" @change="checked=$event ? eligible.map(n=>n.id) : []"/></template>
      <template #default="{row}"><span @click.stop><el-checkbox :model-value="checked.includes(row.id)" @change="toggle(row.id, !!$event)"
        :aria-label="specLabel(row.original.contractItemId)" :disabled="busy || !actionable(row)"/></span></template>
    </el-table-column>
    <el-table-column :label="t('shipping.specProduct')" min-width="215" align="center"><template #default="{row}">
      <div class="spec">
        <strong>{{cargoById.get(row.original.contractItemId)?.productName || specLabel(row.original.contractItemId)}}</strong>
        <span>{{cargoById.get(row.original.contractItemId)?.specification}}</span>
        <small v-if="cargoById.get(row.original.contractItemId)?.remark || cargoById.get(row.original.contractItemId)?.cargoSupplement">{{t('shipping.cargoDescription')}} · {{[cargoById.get(row.original.contractItemId)?.remark,cargoById.get(row.original.contractItemId)?.cargoSupplement].filter(Boolean).join(' · ')}}</small>
      </div>
    </template></el-table-column>
    <el-table-column :label="t('shipping.cargoQuantity')" width="116" align="center"><template #default="{row}">
      {{quantity(row)}}
    </template></el-table-column>
    <el-table-column :label="t('shipping.forwarderAndOwner')" min-width="145" align="center"><template #default="{row}">
      {{row.original.forwarderName}}<div class="secondary">{{row.assigneeName || row.assigneeId}}</div>
    </template></el-table-column>
    <el-table-column :label="t('shipping.negInstruction')" min-width="125" align="center"><template #default="{row}">{{row.instruction || '—'}}</template></el-table-column>
    <el-table-column :label="t('shipping.originalQuote')" min-width="115" align="right"><template #default="{row}">{{row.original.currency}} {{row.original.freightAmount}}</template></el-table-column>
    <el-table-column :label="t('shipping.agreedAmount')" width="164" align="center"><template #default="{row}">
      <el-input v-if="canHandle(row)" size="small"
        :model-value="amountFor(row)" :disabled="busy" :aria-label="t('shipping.agreedAmount')+' · '+specLabel(row.original.contractItemId)"
        @update:model-value="amounts[row.id]=$event">
        <template #prepend>{{row.original.currency}}</template>
      </el-input>
      <span v-else-if="row.status!=='ASSIGNED'">{{row.original.currency}} {{row.amount}}</span>
      <template v-if="row.status==='ASSIGNED' && !canHandle(row)"><span>—</span><small>{{t('shipping.negStateASSIGNED')}}</small></template>
      <el-button v-if="row.status==='GENERATED' && Number(row.draftHandoffId)>0" link type="primary" @click.stop="router.push({path:'/shipping/orders',query:{handoff:row.draftHandoffId}})">{{t('shipping.openQuoteDraft')}}</el-button>
      <small v-else-if="row.status==='GENERATED'">{{t('shipping.negStateGENERATED')}}</small>
    </template></el-table-column>
  </el-table>
  <footer v-if="editable && current.length">
    <el-button size="small" type="primary" :disabled="busy || !ready.length" @click="startDrafts">{{t('shipping.makeOrderDraft')}}（{{ready.length}}）</el-button>
  </footer>
  <el-dialog v-model="draftDialog" :title="t('shipping.makeOrderDraft')" width="min(1080px, 94vw)" append-to-body :close-on-click-modal="!busy" :close-on-press-escape="!busy" :show-close="!busy">
    <el-table :data="draftLines" size="small" row-key="id">
      <el-table-column :label="t('shipping.specProduct')" min-width="190"><template #default="{row}">{{specLabel(row.original.contractItemId)}}</template></el-table-column>
      <el-table-column :label="t('shipping.forwarderAndOwner')" min-width="145"><template #default="{row}">{{row.original.forwarderName}}<div class="secondary">{{row.assigneeName}}</div></template></el-table-column>
      <el-table-column :label="t('shipping.agreedAmount')" width="135" align="right"><template #default="{row}">{{row.original.currency}} {{row.amount}}</template></el-table-column>
      <el-table-column :label="t('shipping.optionalNote')" min-width="190"><template #default="{row}">
        <el-input v-model="row.remark" :disabled="busy" type="textarea" :autosize="{minRows:1,maxRows:4}" :aria-label="t('shipping.optionalNote')+' · '+specLabel(row.original.contractItemId)"/>
      </template></el-table-column>
    </el-table>
    <template #footer>
      <el-button type="primary" :loading="busy" @click="runBatch('generate')">{{t('shipping.confirmNegotiatedDrafts')}}（{{draftLines.length}}）</el-button>
    </template>
  </el-dialog>
  <p v-if="feedback" role="status">{{feedback}}</p>
  <details v-if="cancelled.length"><summary>{{t('shipping.negStateCANCELLED')}}（{{cancelled.length}}）</summary>
    <div v-for="n in cancelled" :key="n.id">{{specLabel(n.original.contractItemId)}} · {{n.original.forwarderName}} · {{n.assigneeName}} · {{n.original.currency}} {{n.original.freightAmount}} <span v-if="n.instruction">· {{n.instruction}}</span></div>
  </details>
</template>
<script setup lang="ts">
import {computed, ref} from 'vue'
import {useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {ElMessageBox,ElMessage} from 'element-plus'
import {useAuthStore} from '../stores/auth'
import {post} from '../api'
import {generateNegotiationDrafts,type ShippingNegotiation} from '../lib/shippingInquiryView'

const props=defineProps<{tasks:ShippingNegotiation[];cargo:{contractItemId:string;productName:string;specification:string;remark?:string;cargoSupplement?:string;quantity:string;uomCode:string}[];specLabel:(id:string)=>string;editable:boolean;delegate:boolean;manager:boolean;handoff:string}>()
const emit=defineEmits<{updated:[];generated:[]}>()
const auth=useAuthStore(), router=useRouter(), {t}=useI18n()
const checked=ref<string[]>([]), busy=ref(false), feedback=ref('')
const current=computed(()=>props.tasks.filter(n=>n.status!=='CANCELLED'))
const cancelled=computed(()=>props.tasks.filter(n=>n.status==='CANCELLED'))
const cargoById=computed(()=>new Map(props.cargo.map(item=>[item.contractItemId,item])))
const amounts=ref<Record<string,string>>({})
function amountFor(n:ShippingNegotiation){return canHandle(n) ? amounts.value[n.id] ?? n.amount : n.amount}
const ready=computed(()=>current.value.filter(canGenerate))
const draftLines=ref<ShippingNegotiation[]>([]), draftDialog=ref(false)
function startDrafts(){
  if(ready.value.some(row=>!/^\d+(\.\d{1,2})?$/.test(amountFor(row).trim()) || Number(amountFor(row))<=0)){
    ElMessage.warning(t('shipping.invalidNegotiatedFreight'))
    return
  }
  draftLines.value=ready.value.map(row=>({...row,amount:amountFor(row).trim()}))
  draftDialog.value=true
}
function toggle(id:string, value:boolean){
  checked.value=checked.value.filter(item=>item!==id)
  if(value)checked.value.push(id)
}
function quantity(n:ShippingNegotiation){
  const item=props.cargo.find(c=>c.contractItemId===n.original.contractItemId)
  return item ? Number(item.quantity)+' '+item.uomCode : '—'
}
function canHandle(n:ShippingNegotiation){
  return props.editable && ['ASSIGNED','COMPLETED'].includes(n.status) && (props.delegate || n.assigneeId===auth.employeeId)
}
function canGenerate(n:ShippingNegotiation){
  return canHandle(n) || props.editable && n.status==='COMPLETED' && (props.manager || props.delegate || n.assigneeId===auth.employeeId)
}
function actionable(n:ShippingNegotiation){
  return props.manager && ['ASSIGNED','COMPLETED'].includes(n.status)
}
const eligible=computed(()=>current.value.filter(actionable))
const chosen=computed(()=>eligible.value.filter(n=>checked.value.includes(n.id)))
const allChecked=computed(()=>eligible.value.length>0 && chosen.value.length===eligible.value.length)
async function cancelRows(rows:ShippingNegotiation[],base:string){
  const failures:string[]=[]
  for(const row of rows){
    try{await post(base+'/negotiations',{action:'cancel',task_id:row.id})}
    catch{failures.push(row.id)}
  }
  return failures
}
async function runBatch(action:'generate'|'cancel'){
  const rows=action==='generate' ? [...draftLines.value] : [...chosen.value]
  if(busy.value || !rows.length)return
  const base='/shipping/contract-handoffs/'+props.handoff
  if(action==='generate' ? !rows.every(canGenerate) : !props.manager)return
  busy.value=true
  try{
    if(action==='cancel'){
      try{await ElMessageBox.confirm(t('shipping.cancelAssignment')+'（'+rows.length+'）？',t('shipping.negTasks'))}catch{return}
    }
    const failures=action==='generate'
      ? await generateNegotiationDrafts(rows, async params=>{
          const line=rows.find(row=>row.id===params.task_id)!
          return post(base+'/negotiations',{action:'confirm_draft',...params,amount:line.amount,remark:line.remark})

        })
      : await cancelRows(rows,base)
    if(action==='generate'){
      draftLines.value=draftLines.value.filter(row=>failures.includes(row.id))
      draftDialog.value=failures.length>0
    }else checked.value=failures
    const result=t(failures.length?'shipping.batchPartial':'shipping.batchDone',{done:rows.length-failures.length,failed:failures.length})
    feedback.value=result
    if(failures.length)ElMessage.warning(result)
    else ElMessage.success(result)
    if(action==='generate' && !failures.length)emit('generated')
    else emit('updated')
  }finally{busy.value=false}
}
</script>
<style scoped>
footer, details {margin-top:8px}
footer {display:flex;align-items:center;gap:8px;font-size:13px}
.secondary {color:var(--el-text-color-secondary)}
.el-button.is-link {white-space:normal;text-align:left}
summary {cursor:pointer}
details div {margin:6px 0}
.terms-hint {padding:14px 10px;color:#526a7b;font-size:13px}
.terms-hint strong {margin-right:10px;color:#284e60}
h3 {margin:0;padding:8px 10px;border-top:1px solid #e1e8ed;color:#284e60;font-size:14px}
.cancel-bar {background:#f5f8fa;padding:6px 10px}
.draft-line {display:grid;grid-template-columns:auto minmax(0,1fr);align-items:start;gap:10px}
.spec span, small {display:block}
.lines :deep(td.el-table__cell) {padding:8px 0}
.lines :deep(.el-input-group__prepend) {padding:0 9px}
footer {justify-content:flex-end}
footer .el-button {background:#176d81;border-color:#176d81}
footer .el-button:disabled {opacity:.5}
</style>
