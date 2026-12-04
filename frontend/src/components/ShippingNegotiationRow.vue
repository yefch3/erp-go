<template>
  <section class="negotiation">
    <header><strong>{{specLabel}}</strong><strong>{{task.original.forwarderName}}</strong><el-tag size="small">{{t(`shipping.negState${task.status}`)}}</el-tag>
      <span>{{t('shipping.negOwner')}} · {{task.assigneeName || task.assigneeId}}</span>
      <el-button v-if="manager && ['ASSIGNED','COMPLETED'].includes(task.status)" size="small" link type="danger" @click="cancel">{{t('shipping.cancelAssignment')}}</el-button>
    </header>
    <div class="original"><strong>{{t('shipping.originalQuote')}}　{{task.original.currency}} {{task.original.freightAmount}}</strong>
      <span>{{t('shipping.laycan')}}　{{task.original.laycanStart || '—'}} – {{task.original.laycanEnd || '—'}}</span>
      <span v-if="task.original.actualCarrierName">{{t('shipping.d4Carrier')}}　{{task.original.actualCarrierName}}</span>
    </div>
    <p v-if="originalNote">{{t('shipping.offerNote')}}　{{originalNote}}</p>
    <p v-if="task.instruction">{{t('shipping.negInstruction')}}　{{task.instruction}}</p>
    <el-form v-if="canComplete" label-position="top" class="terms" @submit.prevent>
      <el-form-item :label="t('shipping.agreedAmount')" required><el-input v-model="amount"><template #prepend>{{task.original.currency}}</template></el-input></el-form-item>
      <el-form-item :label="t('shipping.laycan')" required><el-date-picker v-model="dates" type="daterange" value-format="YYYY-MM-DD"/></el-form-item>
      <el-form-item :label="t('shipping.d4Carrier')"><el-select v-model="carrierId" clearable filterable><el-option v-for="c in carrierOptions" :key="c.id" :label="c.name" :value="c.id"/></el-select></el-form-item>
      <el-form-item :label="t('shipping.negRemark')"><el-input v-model="remark" type="textarea" :autosize="{minRows:1,maxRows:5}"/></el-form-item>
      <div><el-button type="primary" :loading="busy" @click="complete">{{t('shipping.finishNegotiation')}}</el-button></div>
    </el-form>
    <template v-else-if="['COMPLETED','GENERATED'].includes(task.status)">
      <div class="original"><strong>{{t('shipping.agreedAmount')}}　{{task.original.currency}} {{task.amount}}</strong><span>{{t('shipping.laycan')}}　{{task.laycanStart}} – {{task.laycanEnd}}</span><span v-if="task.carrierName">{{t('shipping.d4Carrier')}}　{{task.carrierName}}</span></div>
      <p v-if="task.remark">{{t('shipping.negRemark')}}　{{task.remark}}</p>
      <el-button v-if="task.status==='GENERATED' && Number(task.draftHandoffId)" size="small" @click="$router.push({path:'/shipping/orders',query:{handoff:task.draftHandoffId}})">{{t('shipping.openSelectedOrder')}}</el-button>
      <el-button v-if="editable && task.status==='COMPLETED' && (manager || mine)" type="primary" :loading="busy" @click="generate">{{t('shipping.makeOrderDraft')}}</el-button>
    </template>
  </section>
</template>
<script setup lang="ts">
import {computed,ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {ElMessageBox} from 'element-plus'
import {post} from '../api'
import {useAuthStore} from '../stores/auth'
import {quoteNoteText} from '../lib/shippingInquiryView'
export interface ShippingNegotiation {
  draftHandoffId:string; id:string; status:string; assigneeId:string; assigneeName:string; instruction:string
  amount:string; laycanStart:string; laycanEnd:string; carrierId:string; carrierName:string; remark:string
  original:{contractItemId:string; id:string; forwarderName:string; currency:string; freightAmount:string; laycanStart:string; laycanEnd:string; actualCarrierName:string; serviceOption:string; remark:string}
}
const props=defineProps<{task:ShippingNegotiation;specLabel:string;editable:boolean;manager:boolean;handoff:string;carriers:{id:string;name:string}[]}>()
const emit=defineEmits<{updated:[];generated:[]}>()
const {t}=useI18n(), auth=useAuthStore(), busy=ref(false)
const mine=computed(()=>props.task.assigneeId===auth.employeeId)
const canComplete=computed(()=>props.editable && mine.value && props.task.status==='ASSIGNED')
const originalNote=computed(()=>quoteNoteText(props.task.original.serviceOption,props.task.original.remark))
const amount=ref(props.task.amount),remark=ref(props.task.remark),carrierId=ref(Number(props.task.carrierId)?props.task.carrierId:'')
const dates=ref<[string,string]|null>(props.task.laycanStart?[props.task.laycanStart,props.task.laycanEnd]:null)
const carrierOptions=computed(()=>{
  const {carrierId:id,carrierName:name}=props.task
  return Number(id) && !props.carriers.some(c=>c.id===id)?[{id,name},...props.carriers]:props.carriers
})
async function update(action:string,terms:Record<string,unknown>={}){
  if(busy.value)return
  busy.value=true
  try{
    await post(`/shipping/contract-handoffs/${props.handoff}/negotiations`,{action,task_id:props.task.id,...terms})
    emit('updated')
  }finally{busy.value=false}
}
function complete(){
  return update('complete',{amount:amount.value,laycan_start:dates.value?.[0],laycan_end:dates.value?.[1],carrier_id:carrierId.value||'0',carrier_name:carrierOptions.value.find(c=>c.id===carrierId.value)?.name||'',remark:remark.value})
}
async function cancel(){
  try{await ElMessageBox.confirm(t('shipping.cancelAssignment')+'?',props.task.original.forwarderName)}catch{return}
  await update('cancel')
}
async function generate(){
  if(busy.value)return
  busy.value=true
  try{
    await post(`/shipping/contract-handoffs/${props.handoff}/select-draft`,{option_id:props.task.original.id,task_id:props.task.id})
    emit('generated')
  }finally{busy.value=false}
}
</script>
<style scoped>
.negotiation{padding:12px 0;border-bottom:1px solid #dce7ee}
header,.original{display:flex;align-items:baseline;flex-wrap:wrap;gap:8px 18px;margin-bottom:10px}
header .el-button{margin-left:auto}
p{margin:6px 0;white-space:pre-wrap;overflow-wrap:anywhere}
.terms{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,220px),1fr));gap:0 12px;margin-top:12px}
.terms :deep(.el-date-editor){max-width:100%}
</style>
