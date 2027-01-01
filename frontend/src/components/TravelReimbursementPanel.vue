<template>
  <section class="claim-panel">
    <el-table v-loading="loading" :data="listSort.rows(rows)" @sort-change="listSort.change" row-key="id" class="claim-table">
      <el-table-column type="expand" width="32">
        <template #default="{ row }">
          <div class="details">
            <el-alert v-if="row.rejectionReason" type="error" :closable="false" :title="$t('workflowText.returnReason', { p0: row.rejectionReason })" />
            <dl class="detail-grid">
              <div><dt>{{ t('reimbursementExpense.month') }}</dt><dd>{{ row.reimbursementMonth || '—' }}</dd></div>
              <div><dt>{{ t('reimbursementExpense.type') }}</dt><dd>{{ expenseLabel(row.expenseType) }}</dd></div>
              <template v-if="claimExpenseType(row.expenseType) === 'TRAVEL'">
                <div><dt>{{ $t('reimbursementExpense.TRAVEL') }}</dt><dd>{{ row.tripStart }} {{ $t('workflowText.to') }} {{ row.tripEnd }}</dd></div>
                <div><dt>{{ $t('purchaseFulfillment.route') }}</dt><dd>{{ row.origin }} → {{ row.destination }}</dd></div>
              </template>
              <div v-else><dt>{{ t('reimbursementExpense.date') }}</dt><dd>{{ row.expenseDate }}</dd></div>
              <div class="detail-wide"><dt>{{ t('reimbursementExpense.purpose') }}</dt><dd>{{ row.purpose }}</dd></div>
              <div><dt>{{ $t('bankTransactions.accounts') }}</dt><dd>{{ row.paymentAccount }}</dd></div>
              <div v-if="row.note" class="detail-wide"><dt>{{ $t('customerArchive.remark') }}</dt><dd>{{ row.note }}</dd></div>
            </dl>
            <ClaimLines v-if="row.lines?.length" :type="row.expenseType" :lines="row.lines" :files="row.files" @open="openFile" />
            <h4>{{ $t('workflowText.expenseReceipts') }}</h4>
            <div class="files">
              <a v-for="f in row.files" :key="f.id" href="#" @click.prevent="openFile(f)">{{ fileType[f.category] || f.category }} · {{ f.fileName }}</a>
              <span v-if="!row.files?.length" class="sub">{{ $t('workflowText.noReceipts') }}</span>
            </div>
          </div>
        </template>
      </el-table-column>
      <el-table-column sortable="custom" prop="claimNo" :label="$t('todos.summaryKeys.claim_no')" width="150" align="left" class-name="claim-number" />
      <el-table-column sortable="custom" prop="claimantName" :label="$t('todos.summaryKeys.claimant')" min-width="128" align="left" show-overflow-tooltip />
      <el-table-column sortable="custom" prop="departmentName" :label="$t('customerArchive.department')" width="88" align="left" show-overflow-tooltip />
      <el-table-column sortable="custom" prop="expenseType" :label="t('reimbursementExpense.type')" width="96" align="left">
        <template #default="{ row }">{{ expenseLabel(row.expenseType) }}</template>
      </el-table-column>
      <el-table-column sortable="custom" prop="reimbursementMonth" :label="t('reimbursementExpense.month')" width="110" align="center" />
      <el-table-column sortable="custom" prop="purpose" :label="t('reimbursementExpense.purpose')" min-width="250" align="left">
        <template #default="{ row }">
          <div class="claim-purpose">{{ row.purpose }}</div>
          <div v-if="row.lines?.length" class="sub">{{ t('reimbursementExpense.count',{n:row.lines.length}) }}</div>
          <div v-else class="sub">{{ claimExpenseType(row.expenseType) === 'TRAVEL' ? row.destination : row.expenseDate }}</div>
        </template>
      </el-table-column>
      <el-table-column sortable="custom" prop="amount" :label="$t('supplierRecon.entryAmount')" width="100" align="right" class-name="claim-amount">
        <template #default="{ row }"><strong>{{ row.currency }} {{ row.amount }}</strong></template>
      </el-table-column>
      <el-table-column sortable="custom" prop="status" :label="$t('purchaseFulfillment.status')" width="126" align="center">
        <template #default="{ row }">
          <el-tag class="claim-status" size="small" :type="statusType(row.status)" effect="plain">{{ statusLabel[row.status] || row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column :label="t('common.actions')" width="115" align="center" fixed="right">
        <template #default="{ row }">
          <div class="row-actions">
            <el-dropdown
              v-if="canEdit(row) || taskFor(row) || canPay(row) || canReversePayment(row)"
              trigger="click"
              @command="handleClaimMenu(row, $event)"
            >
              <el-button class="more-actions-trigger" :disabled="deletingId === row.id" size="small" type="primary" plain>
                {{ t('orders.moreActions') }}<span class="drop-arrow" aria-hidden="true">▼</span>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item v-if="canSubmit(row)" command="submit">{{ $t('shipping.d4SubmitApproval') }}</el-dropdown-item>
                  <el-dropdown-item v-if="taskFor(row)" command="approve">{{ $t('workflowText.agree') }}</el-dropdown-item>
                  <el-dropdown-item v-if="canPay(row)" command="pay">{{ $t('workflowText.recordPayment') }}</el-dropdown-item>
                  <el-dropdown-item v-if="canEdit(row)" command="edit">{{ $t('common.edit') }}</el-dropdown-item>
                  <el-dropdown-item v-if="taskFor(row)" command="return"><span class="menu-danger">{{ $t('todos.return') }}</span></el-dropdown-item>
                  <el-dropdown-item v-if="canSubmit(row)" command="delete" divided><span class="menu-danger">{{ t('common.delete') }}</span></el-dropdown-item>
                  <el-dropdown-item v-if="canReversePayment(row)" command="reverse"><span class="menu-danger">{{ $t('workflowText.reversePayment') }}</span></el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </template>
      </el-table-column>
      <template #empty>{{t('reimbursementExpense.empty')}}</template>
    </el-table>
  </section>

  <el-dialog v-model="formOpen" :title="t(editing?'reimbursementExpense.edit':'reimbursementExpense.create')" class="expense-dialog" top="5vh" width="min(1200px, 95vw)" :close-on-click-modal="false" :close-on-press-escape="!saving" :show-close="!saving">
    <el-form class="expense-form" label-position="left" label-width="auto" :disabled="saving">
      <div class="expense-row">
        <el-form-item :label="t('reimbursementExpense.type')" required>
          <el-select v-model="form.expenseType">
            <el-option v-for="kind in expenseTypes" :key="kind" :value="kind" :label="expenseLabel(kind)" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('reimbursementExpense.month')" required>
          <el-date-picker v-model="form.reimbursementMonth" type="month" format="YYYY-MM" value-format="YYYY-MM"
            :placeholder="t('reimbursementExpense.chooseMonth')" :aria-label="t('reimbursementExpense.month')" style="width:100%" />
        </el-form-item>
        <el-form-item :label="t('reimbursementExpense.purpose')" required><el-input v-model="form.purpose" :placeholder="t('reimbursementExpense.purposeHint.'+form.expenseType)" /></el-form-item>
        <el-form-item :label="t('reimbursementExpense.currency')" required>
          <el-select v-model="form.currency"><el-option v-for="c in currencies" :key="c" :value="c" /></el-select>
        </el-form-item>
        <el-form-item class="claim-account" :label="$t('bankTransactions.accounts')" required><el-input v-model="form.paymentAccount" type="textarea" :autosize="{ minRows: 1 }" :placeholder="$t('workflowText.bankCardOrCompanyAccountDetails')" /></el-form-item>
      </div>
      <div class="line-head">
        <strong>{{ t('reimbursementExpense.lines') }} <small>{{ t('reimbursementExpense.shortCount',{n:lines.length}) }}</small></strong>
        <el-button type="primary" plain size="small" :disabled="lines.length>=500" @click="addLine">＋ {{ t('reimbursementExpense.add') }}</el-button>
      </div>
      <ClaimLines ref="editor" @duplicate="insertCopy" :type="form.expenseType" :lines="lines" editable :disabled="saving" :files="editing?.files" @remove="removeLine" />
      <el-form-item :label="$t('customerArchive.remark')"><el-input v-model="form.note" type="textarea" :autosize="{ minRows: 1 }" /></el-form-item>
      <el-form-item :label="$t('workflowText.expenseReceipts')">
        <div class="claim-files">
          <PendingUploadList v-model="picked" :categories="fileType" default-category="INVOICE" :taken-names="uploadedNames" :disabled="saving">
            <template #assignment="{item}">
              <select v-model="assignments[item.id]" :disabled="saving" :aria-label="item.file.name">
                <option :value="undefined">{{ t('reimbursementExpense.common') }}</option>
                <option v-for="(line,i) in lines" :key="line.key" :value="line.key">{{ t('reimbursementExpense.line',{n:i+1}) }} · {{ line.item || line.destination || line.date }}</option>
              </select>
            </template>
            <template #hint>{{ t('reimbursementExpense.hint') }} · </template>
          </PendingUploadList>
          <div v-if="editing?.files?.length" class="uploaded-files">
            <span>{{ $t('workflowText.uploaded') }} {{ editing.files.length }} {{ $t('workflowText.copies') }}</span>
            <a v-for="f in editing.files" :key="f.id" href="#" @click.prevent="openFile(f)">{{ fileAssignment(f) }} · {{ fileType[f.category] || f.category }} · {{ f.fileName }}</a>
          </div>
        </div>
      </el-form-item>
    </el-form>
    <template #footer>
      <span class="claim-sum">{{ t('workflowText.reimbursementAmount') }} <strong>{{ form.currency }} {{ amount }}</strong></span>
      <el-button :disabled="saving" @click="formOpen=false">{{ $t('masterDelete.close') }}</el-button>
      <el-button :loading="saving" @click="save(false)">{{ $t('inquiryWorkspace.detail.saveDraft') }}</el-button>
      <el-button v-if="!editing || ['DRAFT','REJECTED'].includes(editing.status)" type="primary" :loading="saving" @click="save(true)">{{ $t('workflowText.saveAndSubmitForApproval') }}</el-button>
    </template>
  </el-dialog>
  <el-dialog v-model="payOpen" :title="$t('workflowText.recordReimbursementPayment')" width="min(480px,94vw)"><el-form label-position="top"><el-form-item :label="$t('supplierRecon.manualDate')" required><el-date-picker v-model="pay.paidAt" type="date" value-format="YYYY-MM-DD" style="width:100%" /></el-form-item><el-form-item :label="$t('workflowText.paymentAccount')" required><el-input v-model="pay.paymentAccount" /></el-form-item><el-form-item :label="$t('workflowText.paymentReference')"><el-input v-model="pay.paymentReference" /></el-form-item></el-form><template #footer><el-button @click="payOpen=false">{{ $t('masterDelete.close') }}</el-button><el-button type="primary" :loading="saving" @click="savePay">{{ $t('workflowText.confirmPayment') }}</el-button></template></el-dialog>
</template>
<script setup lang="ts">
import ClaimLines from './ClaimLines.vue'
import {businessMonth,validMonth,duplicateLine,newLine,lineTotal,validLine,type ClaimLine} from '../lib/claimLines'
import { useTableSort } from '../lib/tableSort'
import { uiText } from '../i18n'
import {nextTick,computed,onMounted,onUnmounted,reactive,ref} from 'vue'
import { onLive } from '../live'
import {useI18n} from 'vue-i18n'
import {claimExpenseType,expenseTypes} from '../lib/reimbursementExpense'
import {ElMessage,ElMessageBox} from 'element-plus'
import {del,get,patch,post,quietErrors} from '../api'
import {useAuthStore} from '../stores/auth'
import {getActionableApproval} from '../lib/approvalAction'
import {relayFailureReason,relayTimedOut,saveViaRelay,uploadViaRelay} from '../lib/storageRelay'
import {dropRegistered,uploadPending,type PendingUpload} from '../lib/pendingUploads'
import PendingUploadList from './PendingUploadList.vue'
const listSort = useTableSort()

type Claim=Record<string,any>
const {t}=useI18n()
const expenseLabel=(value:unknown)=>{const kind=claimExpenseType(value);return expenseTypes.includes(kind as typeof expenseTypes[number])?t(`reimbursementExpense.${kind}`):kind}
const auth=useAuthStore(),rows=ref<Claim[]>([]),approvalTasks=ref<Record<string,string>>({}),approvalOverrides=ref<Record<string,boolean>>({}),loading=ref(false),saving=ref(false),formOpen=ref(false),payOpen=ref(false),editing=ref<Claim|null>(null),paying=ref<Claim|null>(null),picked=ref<PendingUpload[]>([])
const myID=computed(()=>String(auth.employeeId||localStorage.getItem('employeeId')||'')),canManage=auth.can('procurement:reimbursement:manage'),currencies=['CNY','USD','EUR','GBP','JPY','HKD','CAD','AUD']
const form=reactive({reimbursementMonth:businessMonth(),expenseType:'TRAVEL',expenseDate:'',tripStart:'',tripEnd:'',origin:'',destination:'',purpose:'',amount:'',currency:'CNY',paymentAccount:'',note:''}),pay=reactive({paidAt:new Date().toISOString().slice(0,10),paymentAccount:'',paymentReference:''})
const statusLabel:Record<string,string>={get DRAFT() { return uiText('shipping.orderTabs.draft') },get PENDING_DEPARTMENT_CONFIRMATION() { return uiText('workflowText.pendingDepartmentApproval') },get PENDING_FINANCE_APPROVAL() { return uiText('workflowText.pendingFinanceApproval') },get REJECTED() { return uiText('orders.statuses.REJECTED') },get PENDING_PAYMENT() { return uiText('workflowText.awaitingPayment') },get PAID() { return uiText('workflowText.paid') }}
const fileType:Record<string,string>={get INVOICE() { return uiText('workflowText.invoice') },get RECEIPT() { return uiText('workflowText.receipt') },get ITINERARY() { return uiText('workflowText.itinerary') },get PAYMENT_PROOF() { return uiText('workflowText.proofOfPayment') },get OTHER() { return uiText('customerArchive.customerTypeOptions.OTHER') }}
const deletingId = ref<string | null>(null)
const canSubmit = (row: Claim) => row.claimantId === myID.value && ['DRAFT', 'REJECTED'].includes(row.status)
const canEdit = (row: Claim) => canSubmit(row) || (row.claimantId === myID.value && row.status === 'PENDING_PAYMENT')
const canPay = (row: Claim) => canManage && row.status === 'PENDING_PAYMENT'
const canReversePayment = (row: Claim) => canManage && row.status === 'PAID'

function handleClaimMenu(row: Claim, command: string) {
  switch (command) {
    case 'submit': void submit(row); break
    case 'approve': void act(row, 'APPROVE'); break
    case 'pay': openPay(row); break
    case 'edit': openEdit(row); break
    case 'return': void act(row, 'RETURN'); break
    case 'delete': void deleteClaim(row); break
    case 'reverse': void reverse(row); break
  }
}

async function deleteClaim(row: Claim) {
  if (deletingId.value !== null) return
  deletingId.value = row.id
  try {
    const confirmed = await ElMessageBox.confirm(
      t('reimbursementExpense.deleteConfirm', { claimNo: row.claimNo }),
      t('reimbursementExpense.deleteTitle'),
      {
        type: 'warning',
        confirmButtonText: t('common.delete'),
        confirmButtonClass: 'el-button--danger',
        cancelButtonText: t('common.cancel'),
      },
    ).then(() => true, () => false)
    if (!confirmed) return

    await del(`/travel-reimbursements/${row.id}`)
    ElMessage.success(t('reimbursementExpense.deleted'))
    await load()
  } finally {
    deletingId.value = null
  }
}
const statusType=(s:string):'success'|'danger'|'warning'|'info'|undefined=>s==='PAID'?'success':s==='REJECTED'?'danger':s==='PENDING_PAYMENT'?'warning':s==='DRAFT'?'info':undefined
async function load(){loading.value=true;try{const claims=await get<{items:Claim[]}>('/travel-reimbursements');rows.value=claims.items||[];approvalTasks.value={};approvalOverrides.value={};const pending=rows.value.filter(row=>['PENDING_DEPARTMENT_CONFIRMATION','PENDING_FINANCE_APPROVAL'].includes(row.status));const resolved=await Promise.all(pending.map(async row=>[String(row.id),await getActionableApproval('TRAVEL_REIMBURSEMENT',row.id)] as const));for(const [id,action] of resolved){if(action){approvalTasks.value[id]=action.taskId;approvalOverrides.value[id]=action.override}}}finally{loading.value=false}}
const taskFor=(row:Claim)=>approvalTasks.value[String(row.id)]||''
const overrideFor=(row:Claim)=>Boolean(approvalOverrides.value[String(row.id)])
const delay=(ms:number)=>new Promise(resolve=>setTimeout(resolve,ms))
async function reloadUntilStatusChanges(id:string,previousStatus:string){for(let attempt=0;attempt<8;attempt++){await load();if(rows.value.find(item=>String(item.id)===String(id))?.status!==previousStatus)return;await delay(300)}}
async function act(row:Claim,action:'APPROVE'|'RETURN'){let comment='';if(!overrideFor(row)&&action==='RETURN'){const answer=await ElMessageBox.prompt(uiText('workflowText.enterReasonForReturn'),uiText('workflowText.returnReimbursement')).catch(()=>({value:''}));comment=answer.value;if(!comment)return}await post(`/approvals/tasks/${taskFor(row)}/act`,{action,comment});ElMessage.success(action==='APPROVE'?uiText('sourcing.decisions.CONFIRMED'):uiText('workflowText.returnedToApplicant'));await reloadUntilStatusChanges(row.id,row.status)}
const lines=ref<ClaimLine[]>([])
const assignments=ref<Record<string,string|undefined>>({})
const amount=computed(()=>lineTotal(form.expenseType,lines.value))
const editor=ref<InstanceType<typeof ClaimLines>>()
async function insertLine(index:number,line:ClaimLine,field:keyof ClaimLine){
  if(saving.value || lines.value.length>=500)return
  lines.value.splice(index,0,line)
  await nextTick()
  editor.value?.focusCell(index,field)
}
function addLine(){
  const previous=lines.value.at(-1)
  const date=previous?.endDate || previous?.date || ''
  void insertLine(lines.value.length,{...newLine(),date},'date')
}
function insertCopy(index:number,roundTrip:boolean){
  const source=lines.value[index]
  const reason=t(source.reason.trim()==='验货'?'reimbursementExpense.inspectionDone':'reimbursementExpense.returnReason')
  void insertLine(index+1,duplicateLine(source,roundTrip?reason:undefined),roundTrip?'toll':'date')
}
function fileAssignment(f:Claim){
  const index=lines.value.findIndex(l=>l.key===f.lineKey)
  return index<0?t('reimbursementExpense.common'):t('reimbursementExpense.line',{n:index+1})
}
function removeLine(i:number){
  const key=lines.value[i].key
  for(const id in assignments.value) if(assignments.value[id]===key) delete assignments.value[id]
  lines.value.splice(i,1)
}
function openCreate(){lines.value=[newLine()];assignments.value={};editing.value=null;picked.value=[];Object.assign(form,{reimbursementMonth:businessMonth(),expenseType:'TRAVEL',expenseDate:'',tripStart:'',tripEnd:'',origin:'',destination:'',purpose:'',amount:'',currency:'CNY',paymentAccount:'',note:''});formOpen.value=true}
defineExpose({ openCreate })
function openEdit(row:Claim){
  assignments.value={}
  lines.value=row.lines?.length ? row.lines.map((line:ClaimLine)=>({...newLine(),...line,endDate:line.endDate===line.date?'':line.endDate})) : [{
    ...newLine(), date:row.tripStart||row.expenseDate, endDate:row.tripEnd||'',origin:row.origin||'',destination:row.destination||'',
    item:row.purpose,other:row.amount,price:row.amount,quantity:'1',
  }]
  editing.value=row;picked.value=[];Object.assign(form,{reimbursementMonth:row.reimbursementMonth||businessMonth(),expenseType:claimExpenseType(row.expenseType),expenseDate:row.expenseDate||'',tripStart:row.tripStart||'',tripEnd:row.tripEnd||'',origin:row.origin||'',destination:row.destination||'',purpose:row.purpose,amount:row.amount,currency:row.currency,paymentAccount:row.paymentAccount,note:row.note});formOpen.value=true}
// 一趟差常有好几张发票（#591）：待传的文件是一张清单（PendingUploadList），一份一行、各选各的类型，
// 每次「添加文件」是往后加。原来是一个选择框配一个类型，再选一次就把上一次的换掉。
//
// 交的顺序和规矩在 lib/pendingUploads.ts 的 uploadPending（那里有测试）：一份一份经网关中转进存储
// （国内直连存储会连接超时，见 lib/storageRelay.ts）；送文件失败只记在那一份上、接着传下一份；
// 要地址或登记失败、或者等到超时，就整批停下。交上去的从清单里拿掉，清单里剩下的就是没交上去的，
// 再点一次保存只补它们——已经进了存储的不重传，已经登记的不重复登记（登记了的凭证删不掉）。
// 三步都 quiet：失败写在那一行上，不让通用 toast 再说一遍。
// 这里只把三步对上报销的接口。claim 是刚保存完拿回来的那张单子，上面的 files 就是「已登记的」。
async function uploadFiles(claim:Claim){picked.value=await uploadPending(picked.value,{registeredKeys:new Set<string>((claim.files||[]).map((f:Claim)=>String(f.objectKey||''))),presign:async item=>{const signed=await post<{objectKey:string;uploadUrl:string}>(`/travel-reimbursements/${claim.id}/files/presign`,{file_name:item.file.name,category:item.category},quietErrors);return{key:signed.objectKey,uploadUrl:signed.uploadUrl}},send:(uploadUrl,file)=>uploadViaRelay(uploadUrl,file),register:async(item,key)=>{const attached=await post<{reimbursement:Claim}>(`/travel-reimbursements/${claim.id}/files`,{object_key:key,line_key:assignments.value[item.id]||'',file_name:item.file.name,category:item.category},quietErrors);
// 登记的回答里带着整张单子：对话框里的「已上传 N 份」跟着每一份往上走。
if(attached?.reimbursement)editing.value=attached.reimbursement},reason:uploadFailureReason,timedOut:relayTimedOut},list=>{picked.value=list})}
// 失败那一行上写给人看的话。服务端说了原因就用它的；没等到回音和断网是浏览器这头的事，axios 给的是
// 英文原话（timeout of 15000ms exceeded / Network Error），换成人话。超时那句不说「失败」：很可能已经
// 成功了，下一次保存会自己核对（见 uploadPending 里的 registeredKeys）。
function uploadFailureReason(err:unknown){if(relayTimedOut(err))return uiText('workflowText.connectionTimedOutSaveAgainToResume');if((err as {code?:unknown}|null)?.code==='ERR_NETWORK')return uiText('workflowText.checkYourConnectionAndSaveAgain');return relayFailureReason(err)||uiText('orderBuyer.failed')}
// 已经交过的文件名：清单里再出现同名的，提醒一句（不拦——两家酒店的发票都叫「发票.pdf」是正常的）。
const uploadedNames=computed<string[]>(()=>(editing.value?.files||[]).map((f:Claim)=>String(f.fileName)))
async function openFile(f:Claim){try{await saveViaRelay(f.url,f.fileName)}catch(err){ElMessage.error(uiText('workflowText.cannotOpenReceipt', { p0: relayFailureReason(err)||uiText('orderBuyer.failed') }))}}
async function save(submitAfterSave=false){
if(saving.value)return
if(!validMonth(form.reimbursementMonth)){ElMessage.warning(t('reimbursementExpense.chooseMonth'));return}
if(!form.purpose.trim()||!form.paymentAccount.trim()){ElMessage.warning(uiText('workflowText.completeRequiredFields'));return}
const invalid=lines.value.findIndex(l=>!validLine(form.expenseType,l))
if(invalid>=0){ElMessage.warning(t('reimbursementExpense.invalid',{n:invalid+1}));return}
if(submitAfterSave && !picked.value.length && !editing.value?.files?.length){ElMessage.warning(t('reimbursementExpense.hint'));return}
saving.value=true
try{
const payload={...form,amount:amount.value,lines:lines.value}
const result=editing.value?await patch<{reimbursement:Claim}>(`/travel-reimbursements/${editing.value.id}`,payload):await post<{reimbursement:Claim}>('/travel-reimbursements',payload);
// 单子已经落库：从这里起再点保存就是改这一张，不是再建一张。
editing.value=result.reimbursement;
// 有没传上去的就不关对话框、也不提交：单子留着（草稿），清单里剩下的就是没传上去的，标红的那一行
// 写着原因。以前这里什么都不说，员工只能一遍遍点。保存期间对话框关不掉（取消、Esc、右上角都停用）：
// 一批文件要传一阵子，中途关掉再开一张，传完的这一头会把新开的那张关掉。
await uploadFiles(result.reimbursement)
// 清单里还有东西：先以服务器上的单子为准对一遍——登记那一步没等到回音的，多半其实已经记上了。
if(picked.value.length){await load();const fresh=rows.value.find(row=>String(row.id)===String(result.reimbursement.id));if(fresh){editing.value=fresh;picked.value=dropRegistered(picked.value,new Set<string>((fresh.files||[]).map((f:Claim)=>String(f.objectKey||''))))}}
if(picked.value.length){const failed=picked.value.some(item=>item.status==='failed');ElMessage.error({message:uiText('workflowText.filesPendingDraftSavedSaveAgainTo', { p0: picked.value.length, p1: failed?uiText('workflowText.seeTheHighlightedLine'):uiText('workflowText.slowConnectionInterruptedTheUpload'), p2: submitAfterSave?uiText('workflowText.approvalNotRequestedYet'):'' }),duration:8000});return}
if(submitAfterSave){await submitClaim(result.reimbursement.id)}else{ElMessage.success(uiText('workflowText.expenseDraftSaved'))}formOpen.value=false;await load()}finally{saving.value=false}}
async function submitClaim(id: string){
  const { reimbursement } = await post<{reimbursement:Claim}>(`/travel-reimbursements/${id}/submit`,{})
  ElMessage.success(uiText('workflowText.expenseSubmitted', { p0: statusLabel[reimbursement.status] || uiText('workflowText.awaitingApproval') }))
}
async function submit(row:Claim){await submitClaim(row.id);await load()}
function openPay(row:Claim){paying.value=row;Object.assign(pay,{paidAt:new Date().toISOString().slice(0,10),paymentAccount:row.paymentAccount,paymentReference:''});payOpen.value=true}
async function savePay(){if(!paying.value||!pay.paidAt||!pay.paymentAccount.trim()){ElMessage.warning(uiText('workflowText.enterPaymentDateAndAccount'));return}saving.value=true;try{await post(`/travel-reimbursements/${paying.value.id}/pay`,pay);payOpen.value=false;ElMessage.success(uiText('workflowText.paymentRecorded'));await load()}finally{saving.value=false}}
async function reverse(row:Claim){const {value}=await ElMessageBox.prompt(uiText('workflowText.enterReversalReason'),uiText('workflowText.reverseReimbursementPayment')).catch(()=>({value:''}));if(!value)return;await post(`/travel-reimbursements/${row.id}/payment/reverse`,{reason:value});ElMessage.success(uiText('workflowText.paymentReversed'));await load()}
onMounted(load)
const stopListening = onLive((event) => {
  if ((event.type === 'todo.changed' || event.type === 'doc.changed') && event.subject?.startsWith('TRAVEL_REIMBURSEMENT:')) void load()
})
onUnmounted(stopListening)
</script>
<style scoped>
:global(.expense-dialog.el-dialog) {
  display: flex;
  flex-direction: column;
  resize: both;
  overflow: hidden;
  min-width: min(660px, 95vw);
  max-width: 99vw;
  min-height: min(345px, 90dvh);
  max-height: 92dvh;
  margin-bottom: 3vh;
  border-radius: 8px;
  --el-font-size-base: 12px;
  --el-border-color: #c3d3df;
}
:global(.expense-dialog .el-dialog__header) { padding-bottom: 10px; }
:global(.expense-dialog .el-dialog__title) { font-size: 16px; font-weight: 600; color: #183f54; }
:global(.expense-dialog .el-dialog__body) {
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
  scroll-padding-block: 40px;
}
:global(.expense-dialog .el-dialog__footer) {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 8px;
  border-top: 1px solid #e5edf2;
  margin-top: 10px;
  padding-top: 10px;
}
:global(.expense-dialog .el-dialog__footer .el-button) { margin: 0; font-size: 12px; }
:global(.expense-dialog.el-dialog::-webkit-resizer) {
  background: repeating-linear-gradient(135deg,transparent 0 3px,#85a5ba 3px 5px);
  clip-path: polygon(100% 0,100% 100%,0 100%);
}
.expense-form {
  container-type: inline-size;
  display: grid;
  grid-template-columns: minmax(0,1fr);
  gap: 10px;
  padding: 2px;
  font-size: 12px;
}
.expense-row {
  display: grid;
  grid-template-columns: minmax(215px, 24%) minmax(235px, 25%) minmax(0,1fr);
  gap: 10px 20px;
  padding-bottom: 12px;
  border-bottom: 1px solid #e5edf2;
}
.claim-account { grid-column: span 2; }
@container (max-width: 880px) {
  .expense-row { grid-template-columns: repeat(2,minmax(0,1fr)); }
}
@container (max-width: 690px) {
  .expense-row { grid-template-columns: minmax(0, 1fr); }
  .claim-account { grid-column: auto; }
}
.expense-form :deep(.el-form-item) { min-width: 0; margin-bottom: 0; }
.expense-form :deep(.el-form-item__label) { font-size: 12px; color: #435b6d; padding-right: 9px; }
.expense-form :deep(.el-select__wrapper),
.expense-form :deep(.el-input__inner),
.expense-form :deep(.el-textarea__inner) { font-size: 12px; }
.expense-form :deep(.el-textarea__inner) { line-height: 22px; overflow-wrap: anywhere; }
.line-head { display: flex; align-items: center; justify-content: space-between; color: #183f54; font-size: 14px; }
.line-head small { margin-left: 6px; color: #70828d; font-size: 12px; font-weight: 400; }
.claim-sum { display: flex; align-items: center; gap: 10px; margin-right: auto; font-size: 12px; color: #435b6d; }
.claim-sum strong { color: #156396; font-size: 16px; font-variant-numeric: tabular-nums; }
.claim-files :deep(.pending-add) { grid-row: 1; }
.claim-files :deep(.pending-pick) { font-size: 12px; }
.claim-files select { max-width:100%; border:1px solid var(--el-border-color); border-radius:4px; background:white; padding:4px 8px; color:#255072; font-size:12px; }
.claim-table :deep(:is(.el-table__header, .el-table__body) .el-table__cell.is-left > .cell) {
  text-align: left;
}
.claim-table :deep(:is(.el-table__header, .el-table__body) .el-table__cell.is-right > .cell) {
  text-align: right;
}
.claim-table :deep(.el-table__body td.el-table__cell:not(.el-table__expanded-cell)) {
  padding: 3px 0;
}
.claim-table .claim-purpose + .sub { line-height: 16px; }
.claim-table :deep(.el-table__body :is(.claim-number, .claim-amount) > .cell) {
  font-variant-numeric: tabular-nums;
}
.claim-purpose { color: var(--el-text-color-primary); }
.claim-status {
  height: auto;
  min-height: 20px;
  line-height: 1.35;
  white-space: normal;
}
.row-actions {
  display: flex;
  justify-content: center;
  align-items: center;
  white-space: nowrap;
}
.more-actions-trigger { min-width: 92px; font-weight: 500; }
.drop-arrow { margin-inline-start: 5px; font-size: 9px; }
.menu-danger { color: var(--el-color-danger-dark-2); }
.details {
  padding: 12px 20px 14px;
  background: #f6fafc;
  text-align: left;
}
.detail-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px 24px;
  margin: 0;
}
.details .el-alert + .detail-grid { margin-top: 10px; }
.detail-wide { grid-column: 1 / -1; }
.detail-grid dt { color: var(--el-text-color-secondary); font-size: 12px; }
.detail-grid dd { margin: 2px 0 0; overflow-wrap: anywhere; }
.details h4 { margin: 12px 0 6px; }
.files { display: flex; gap: 8px 14px; flex-wrap: wrap; }
.files a { color: #08769d; overflow-wrap: anywhere; }
.sub{font-size:12px;color:#80909f}.claim-files{display:grid;gap:8px;width:100%}.uploaded-files{display:flex;flex-wrap:wrap;gap:2px 12px;color:#52646f;font-size:11px;line-height:1.7}.uploaded-files a{color:#159fdc}
@media(max-width:700px){.detail-grid{grid-template-columns:1fr}}
</style>
