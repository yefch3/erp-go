<template>
  <section v-if="error && visible" role="alert">{{ error }} <el-button link @click="reload">{{ $t('counterpartyMail.retry') }}</el-button></section>
  <section v-if="visible && rows.length">
    <h3>{{ label }}{{ $t('workflowText.sharedOwnershipRequest') }}</h3>
    <el-table :data="listSort.rows(rows)" @sort-change="listSort.change" size="small">
      <el-table-column sortable="custom" prop="name" :label="$t('workflowText.companyName')"/>
      <el-table-column sortable="custom" prop="applicant" :label="$t('quality.requestedBy')"/>
      <el-table-column sortable="custom" v-if="rows.some(row=>row.reason)" prop="reason" :label="$t('workflowText.requestReason')"/>
      <el-table-column sortable="custom" prop="createdAt" :label="$t('workflowText.requestedOn')"><template #default="{row}">{{ new Date(row.createdAt).toLocaleString() }}</template></el-table-column>
      <el-table-column sortable="custom" prop="status" :label="$t('orders.resolution')"><template #default="{row}">
        {{ labels[row.status] }} {{ row.decisionReason }}
        <router-link v-if="row.status==='APPROVED' && Number(selectedId(row))>0" :to="`/basic/${kind}s/${selectedId(row)}`">{{ $t('workflowText.open') }}{{ label }}</router-link>
      </template></el-table-column>
      <el-table-column v-if="tab==='pending'" :label="$t('dailyPrice.actions')"><template #default="{row}">
        <el-button link type="primary" @click="open(row)">{{ $t('workflowText.processRequest') }}</el-button>
      </template></el-table-column>
    </el-table>
  </section>
  <el-dialog :model-value="!!current" append-to-body :title="$t('workflowText.reviewSharedOwnershipRequestFor', { p0: label })" width="min(560px,95vw)" @close="current=undefined">
    <template v-if="current">
      <p>{{ current.applicant }} {{ $t('workflowText.requestSharedOwnershipOf') }}{{current.name}}」</p>
      <p v-if="current.reason">{{current.reason}}</p>
      <el-form label-position="top">
        <el-form-item :label="$t('workflowText.recordsSharedWithMe', { p0: label })"><el-select v-model="supplier" :placeholder="$t('workflowText.selectMatchingRecord')">
          <el-option v-for="s in current.candidates" :key="s.id" :value="s.id" :disabled="s.status!=='ACTIVE'" :label="[s.code,s.name,s.country,s.owners].filter(Boolean).join(' · ')"/>
        </el-select></el-form-item>
        <el-form-item :label="$t('workflowText.notesRequiredForRejection')"><el-input v-model="reason" type="textarea" maxlength="1000"/></el-form-item>
      </el-form>
    </template>
    <template #footer>
      <el-button :disabled="busy || !reason.trim()" @click="decide(false)">{{ $t('todos.reject') }}</el-button>
      <el-button type="primary" :disabled="busy || !supplier" @click="decide(true)">{{ $t('workflowText.approveAccess') }}</el-button>
    </template>
  </el-dialog>
</template>
<script setup lang="ts">
import { useTableSort } from '../../lib/tableSort'
import { uiText } from '../../i18n'
import { computed,onMounted,onUnmounted,ref,watch } from 'vue'
import { get,post,quietErrors } from '../../api'
import { useAuthStore } from '../../stores/auth'
const listSort = useTableSort()

interface Candidate {id:string;code:string;name:string;country:string;status:string;owners?:string}
interface Item {requestId:string;name:string;applicant:string;reason:string;status:string;decisionReason:string;createdAt:string;selectedCustomerId?:string;selectedSupplierId?:string;candidates?:Candidate[]}
const props=withDefaults(defineProps<{kind?:'customer'|'supplier';tab:string;version:number;keyword:string;moduleFilter:string;statusFilter:string}>(), {kind:"supplier"})
const label=computed(()=>props.kind==="customer"?uiText('inquiryWorkspace.customer'):uiText('menu.suppliers'))
const endpoint=computed(()=>`/${props.kind}-ownership`)
function selectedId(row:Item){return props.kind==="customer"?row.selectedCustomerId:row.selectedSupplierId}
const emit=defineEmits<{count:[number]}>()
const auth=useAuthStore()
const reviewer=computed(()=>auth.can( `masterdata:${props.kind}:approve_shared_owner`))
const pending=ref<Item[]>([]),mine=ref<Item[]>([]),current=ref<Item>()
const error=ref(''),supplier=ref(''),reason=ref(''),busy=ref(false)
const labels:Record<string,string>={get PENDING() { return uiText('procurementWorkbench.ordersPendingApproval') },get APPROVED() { return uiText('contracts.versionStatuses.APPROVED') },get REJECTED() { return uiText('contracts.statuses.REJECTED') }}
const visible=computed(()=>!props.moduleFilter && (props.tab==='submitted'||props.tab==='pending'&&reviewer.value))
const rows=computed(()=>(props.tab==='pending'?pending.value:mine.value).filter(row=>
 (!props.statusFilter||props.tab==='pending'||props.statusFilter===row.status) && [row.name,row.applicant,row.reason].some(v=>v.includes(props.keyword.trim()))))
let version=0
async function reload(){
  const id=++version
  try {
    const [queue,submitted]=await Promise.all([
      reviewer.value?get<{requests?:Item[]}>(endpoint.value,{review:true},quietErrors):undefined,
      props.tab==='submitted'?get<{requests?:Item[]}>(endpoint.value,{},quietErrors):undefined
    ])
    if(version!==id)return
    pending.value=queue?.requests||[]
    mine.value=submitted?.requests||[]
    emit('count',pending.value.length)
    error.value=''
  } catch {if(version===id)error.value=label.value+uiText('workflowText.couldNotLoadSharedOwnershipRequests')}
}
function open(row:Item){
  current.value=row
  const active=row.candidates?.filter(s=>s.status==='ACTIVE') || []
  supplier.value=active.length===1?active[0].id:''
  reason.value=''
}
async function decide(approve:boolean){
  if(!current.value||busy.value)return
  busy.value=true
  try{
    await post(endpoint.value+"/decision",{requestId:current.value.requestId,[props.kind==="customer"?"selectedCustomerId":"selectedSupplierId"]:supplier.value||'0',approve,reason:reason.value})
    current.value=undefined
  }finally{busy.value=false;await reload()}
}
watch(()=>[props.tab,props.version,reviewer.value],reload,{immediate:true})
let timer:ReturnType<typeof setInterval>
onMounted(()=>{timer=setInterval(()=>{if(!document.hidden)void reload()},30000)})
onUnmounted(()=>{clearInterval(timer);version++})
</script>
