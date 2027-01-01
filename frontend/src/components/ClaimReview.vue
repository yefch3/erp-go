<template>
  <el-dialog v-model="visible" width="min(1220px,96vw)" top="6vh" :title="title"
    :close-on-click-modal="false" :show-close="!busy" :close-on-press-escape="!busy">
    <div class="review-body" v-loading="loading">
      <el-alert v-if="unavailable" type="warning" :closable="false" :title="tr('changed')" />
      <div v-if="entries.length" class="summary">
        {{ tr('claims',{n:entries.length}) }} · {{ tr('count',{n:lineCount}) }}
        <strong>{{ total(entries) }}</strong>
      </div>
      <el-table v-if="entries.length" :data="entries" row-key="id" @selection-change="selection=$event">
        <el-table-column type="selection" width="44" :selectable="()=>!busy"/>
        <el-table-column type="expand" width="40">
          <template #default="{row}">
            <div class="detail">
              <p>{{ t('bankTransactions.accounts') }} · {{ row.paymentAccount }}　{{ row.note }}</p>
              <ClaimLines v-if="row.lines?.length" :type="row.expenseType" :lines="row.lines" :files="row.files" @open="openFile"/>
              <p v-else>{{ row.expenseDate || [row.tripStart,row.tripEnd,row.origin,row.destination].join(' → ') }}</p>
              <div v-for="file in commonFiles(row)" :key="file.id">
                {{ tr('common') }} · <a href="#" @click.prevent="openFile(file)">{{ file.fileName }}</a>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="claimNo" :label="t('todos.summaryKeys.claim_no')" width="185"/>
        <el-table-column :label="tr('type')" width="146">
          <template #default="{row}">{{ tr(row.expenseType||'TRAVEL') }}</template>
        </el-table-column>
        <el-table-column prop="purpose" :label="tr('purpose')" min-width="200"/>
        <el-table-column :label="tr('lines')" width="120">
          <template #default="{row}">{{ tr('count',{n:row.lines?.length||1}) }}</template>
        </el-table-column>
        <el-table-column :label="t('supplierRecon.entryAmount')" align="right" width="160">
          <template #default="{row}">{{ row.currency }} {{ row.amount }}</template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="175">
          <template #default="{row}">
            <el-button link type="primary" :disabled="busy" @click="decide([row],'APPROVE')">{{ t('workflowText.agree') }}</el-button>
            <el-button link type="danger" :disabled="busy" @click="decide([row],'RETURN')">{{ t('todos.return') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>
    <template #footer>
      <span v-if="selection.length" class="selected">{{ tr('selected',{n:selection.length}) }} · {{ total(selection) }}</span>
      <el-button :disabled="busy||!selection.length" type="danger" plain @click="decide(selection,'RETURN')">{{ tr('back') }}</el-button>
      <el-button :disabled="busy||!selection.length" type="primary" plain @click="decide(selection,'APPROVE')">{{ tr('approve') }}</el-button>
      <el-button :disabled="busy||!entries.length||unavailable" type="primary" @click="decide(entries,'APPROVE')">{{ tr('all') }}</el-button>
    </template>
  </el-dialog>
</template>
<script setup lang="ts">
import {ref,computed} from 'vue'
import {useI18n} from 'vue-i18n'
import {ElMessageBox,ElMessage} from 'element-plus'
import {get,post,quietErrors} from '../api'
import {approvalMonth,totals, type ApprovalRow} from '../lib/claimLines'
import {saveViaRelay,relayFailureReason} from '../lib/storageRelay'
import ClaimLines from './ClaimLines.vue'
type Claim=Record<string,any> & {id:string;amount:string;currency:string;taskId:string;claimNo:string}
const emit=defineEmits<{refresh:[]}>()
const {t}=useI18n()
const tr=(key:string,params:Record<string,any>={})=>t('reimbursementExpense.'+key,params)
const visible=ref(false),loading=ref(false),busy=ref(false),unavailable=ref(false)
const title=ref(''),entries=ref<Claim[]>([]),selection=ref<Claim[]>([])
const lineCount=computed(()=>entries.value.reduce((sum,row)=>sum+(row.lines?.length||1),0))
const total=(rows:Claim[])=>totals(rows)
function commonFiles(row:Claim){
  return row.files?.filter((file:Record<string,any>)=>!row.lines?.some((l:{key:string})=>l.key===file.lineKey))
}
async function openFile(f:Record<string,any>){
  try{await saveViaRelay(f.url,f.fileName)}
  catch(err){ElMessage.error(t('workflowText.cannotOpenReceipt',{p0:relayFailureReason(err)||t('orderBuyer.failed')}))}
}
let request=0
async function open(rows:ApprovalRow[]){
  const id=++request
  const month=approvalMonth(rows[0])
  const owner=rows[0].instance.submitterId
  title.value=rows[0].instance.submitterName+' · '+t('supplierRecon.travelTitle')+' · '+tr('month')+' '+(month||'—')
  entries.value=[]
  selection.value=[]
  unavailable.value=false
  visible.value=true
  loading.value=true
  try {
    const {items}=await get<{items:Claim[]}>('/travel-reimbursements')
    if(id!==request)return
    const claims=new Map((items||[]).map(c=>[c.id,c]))
    for(const {instance,task} of rows){
      const c=claims.get(instance.bizId)
      if(!c || instance.submitterId!==owner || (c.reimbursementMonth||approvalMonth({instance,task}))!==month || c.approvalInstanceId!==instance.id || c.claimantId!==instance.submitterId ||
         !['PENDING_DEPARTMENT_CONFIRMATION','PENDING_FINANCE_APPROVAL'].includes(c.status)){
        unavailable.value=true
        continue
      }
      entries.value.push({...c,taskId:task.id})
    }
  }catch{if(id===request)unavailable.value=true}
  finally{if(id===request)loading.value=false}
}
defineExpose({open})

async function decide(rows:Claim[],action:'RETURN'|'APPROVE'){
  if(busy.value||!rows.length)return
  busy.value=true
  const targets=[...rows]
  try{
    const prompt=tr('confirm',{action:action==='RETURN'?t('todos.return'):t('workflowText.agree'),n:targets.length,amount:total(targets)})+' · '+targets.map(row=>row.claimNo).join(', ')
    let comment=''
    if(action==='RETURN'){
      const answer=await ElMessageBox.prompt(prompt,title.value,{
        inputPlaceholder:t('workflowText.enterReasonForReturn'),
        inputValidator:v=>!!v?.trim()||t('workflowText.enterReasonForReturn')
      }).catch(()=>null)
      if(!answer)return
      comment=answer.value.trim()
    }else if(!await ElMessageBox.confirm(prompt,title.value).catch(()=>false))return
    // Each approval keeps its own actor, task, authority checks and audit trail.
    const failed:string[]=[]
    for(const row of targets){
      try{await post('/approvals/tasks/'+row.taskId+'/act',{action,comment},quietErrors)}
      catch{failed.push(row.claimNo)}
    }
    visible.value=false
    emit('refresh')
    if(failed.length)await ElMessageBox.alert(tr('partial',{ok:targets.length-failed.length,failed:failed.join(', ')}),title.value,{type:'warning'}).catch(()=>{})
    else ElMessage.success(action==='RETURN'?t('workflowText.returnedToApplicant'):t('sourcing.decisions.CONFIRMED'))
  }finally{busy.value=false}
}
</script>
<style scoped>
.review-body{max-height:62vh;min-height:80px;overflow:auto}
.summary,.detail{padding:12px 16px;background:#f2f8fd;color:#244666}
.summary strong{float:right;font-size:17px;color:#126792}
.detail p{margin:0 0 8px;white-space:pre-wrap}
.selected{float:left;line-height:32px;font-weight:600}
</style>
