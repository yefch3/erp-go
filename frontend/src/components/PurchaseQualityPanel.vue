<template>
  <section class="purchase-quality" :class="{ compact }" v-loading="loading">
    <div class="panel-head"><h3>{{t('purchaseFulfillment.qualityResults')}}</h3><el-tooltip v-if="compact && !failed" :content="$t('workflowText.deliveryRequiresFinalApprovalOfTheEntire')"><span class="inline-state" tabindex="0">{{status}}</span></el-tooltip><div class="panel-actions"><el-button v-if="showRefresh" :loading="loading" link @click="load">{{ $t('platform.dlRefresh') }}</el-button><el-button v-if="tasks.length" :size="compact ? 'small' : undefined" type="primary" plain @click="detailOpen=true">{{t('quality.viewProgress')}}</el-button><el-button v-else-if="canRequest&&!loading&&!failed" :size="compact ? 'small' : undefined" type="primary" plain @click="emit('request')">{{ $t('quality.apply') }}</el-button></div></div>
    <el-alert v-if="failed" type="error" :closable="false" :title="$t('workflowText.couldNotLoadInspectionResultsRefreshAnd')"/>
    <template v-else>
      <div v-if="!compact" class="quality-state"><el-tag :type="passed?'success':'warning'">{{status}}</el-tag><el-tooltip :content="$t('workflowText.uploadingAReportDoesNotApproveDelivery')"><span class="quality-explanation" tabindex="0" :aria-label="$t('workflowText.theEntireOrderMustPassInspectionBefore')">{{ $t('workflowText.deliveryRequirements') }}</span></el-tooltip></div>
      <el-table v-if="lines.length" :data="listSort.rows(lines)" @sort-change="listSort.change" size="small" class="quality-summary-table">
        <el-table-column sortable="custom" prop="productName" :label="$t('inquiryWorkspace.offer.product')" min-width="230" show-overflow-tooltip/>
        <el-table-column sortable="custom" prop="requestedQty" :label="$t('workflowText.submittedForInspection')" width="125" align="right"><template #default="{row}">{{trim(row.requestedQty)}} {{row.uomCode}}</template></el-table-column>
        <el-table-column sortable="custom" prop="qualifiedQty" :label="$t('quality.qualifiedQty')" width="125" align="right"><template #default="{row}">{{trim(row.qualifiedQty)}} {{row.uomCode}}</template></el-table-column>
        <el-table-column :label="$t('workflowText.notYetApproved')" width="125" align="right"><template #default="{row}">{{trim(Math.max(0,Number(row.requestedQty)-Number(row.qualifiedQty)))}} {{row.uomCode}}</template></el-table-column>
        <el-table-column sortable="custom" prop="unresolvedQty" :label="$t('purchaseFulfillment.unresolved')" width="135" align="right"><template #default="{row}">{{trim(row.unresolvedQty)}} {{row.uomCode}}</template></el-table-column>
      </el-table>
      <p v-if="!tasks.length && (!compact || requestHint)" class="muted">{{requestHint||$t('workflowText.noFullOrderInspectionRequested')}}</p>
    </template>
    <el-dialog v-model="detailOpen" :title="$t('workflowText.inspectionResultsAndReports')" width="min(1060px,94vw)" top="5vh" class="purchase-quality-dialog" append-to-body>
      <p class="report-note">{{ $t('workflowText.qualityControlConfirmsInspectionAndReinspectionResults') }}</p>
      <section v-for="task in tasks" :key="task.id" class="task-section">
        <div class="report-heading"><h3>{{task.taskNo}}</h3><el-tag size="small" :type="hasPassedDeliveryInspection([task])?'success':'warning'">{{taskStatus(task)}}</el-tag></div>
        <el-table :data="taskLineSort.rows(task.lines)" @sort-change="taskLineSort.change" size="small">
          <el-table-column sortable="custom" prop="productName" :label="$t('inquiryWorkspace.offer.product')" min-width="220"/>
          <el-table-column sortable="custom" prop="requestedQty" :label="$t('workflowText.submitForInspection')" width="105" align="right"><template #default="{row}">{{trim(row.requestedQty)}} {{row.uomCode}}</template></el-table-column>
          <el-table-column sortable="custom" prop="qualifiedQty" :label="$t('purchaseFulfillment.qualified')" width="110" align="right"><template #default="{row}">{{trim(row.qualifiedQty)}} {{row.uomCode}}</template></el-table-column>
          <el-table-column sortable="custom" prop="unresolvedQty" :label="$t('purchaseFulfillment.unresolved')" width="120" align="right"><template #default="{row}">{{trim(row.unresolvedQty)}} {{row.uomCode}}</template></el-table-column>
          <el-table-column sortable="custom" prop="finalResult" :label="$t('workflowText.result')" width="95"><template #default="{row}">{{resultLabel(row.finalResult)}}</template></el-table-column>
          <el-table-column sortable="custom" prop="issueDescription" :label="$t('workflowText.issueDetails')" min-width="180"/>
        </el-table>
        <h4 class="report-section-title">{{ $t('workflowText.inspectionHistory') }} <span v-if="!task.rounds.length">{{ $t('workflowText.noInspectionsYet') }}</span></h4>
        <article v-for="round in task.rounds" :key="round.id" class="round-record">
          <b>{{ $t('workflowText.no') }} {{round.roundNo}} {{ $t('workflowText.inspections') }} {{round.inspectorName}} · {{formatTime(round.inspectedAt)}}</b><p v-if="round.remark">{{round.remark}}</p>
          <div v-for="line in round.lines" :key="line.taskLineId" class="round-line">{{task.lines.find(item=>item.id===line.taskLineId)?.productName}}：{{resultLabel(line.result)}}{{ $t('workflowText.passedThisTime') }} {{trim(line.qualifiedQty)}}{{ $t('workflowText.failed') }} {{trim(line.unqualifiedQty)}}<span v-if="line.issueDescription"> · {{line.issueDescription}}</span><span v-if="line.handlingSuggestion"> {{ $t('workflowText.recommendation') }}{{line.handlingSuggestion}}</span></div>
        </article>
        <h4 class="report-section-title">{{ $t('workflowText.inspectionReportsAndAttachments') }} <span v-if="!task.files.length">{{ $t('workflowText.noReportsOrAttachments') }}</span></h4>
        <el-table v-if="task.files.length" :data="fileSort.rows(task.files)" @sort-change="fileSort.change" size="small">
          <el-table-column sortable="custom" prop="fileName" :label="$t('quality.fileName')" min-width="250"/>
          <el-table-column sortable="custom" prop="roundId" :label="$t('quality.fileRound')" width="130"><template #default="{row}">{{Number(row.roundId)?$t('workflowText.inspection', { p0: task.rounds.find(r=>r.id===row.roundId)?.roundNo||'—' }):$t('workflowText.fullOrderDetails')}}</template></el-table-column>
          <el-table-column sortable="custom" prop="uploadedByName" :label="$t('quality.uploader')" width="150"/>
          <el-table-column :label="$t('dailyPrice.actions')" width="135"><template #default="{row}"><el-button link type="primary" :loading="fileLoading===row.id" @click="readReport(task.id,row,false)">{{ $t('quality.previewFile') }}</el-button><el-button link type="primary" @click="readReport(task.id,row,true)">{{ $t('quality.downloadFile') }}</el-button></template></el-table-column>
        </el-table>
        <div v-if="canHandle && task.procurementHandlingStatus==='PENDING'" class="handling">
          <el-alert :title="$t('workflowText.recordTheSupplierResponseReworkedOrReplaced')" type="warning" :closable="false"/>
          <el-select v-model="actions[task.id]" :placeholder="$t('workflowText.resolution')"><el-option :label="$t('orders.dispositions.REWORK')" value="REWORK"/><el-option :label="$t('workflowText.replaceGoods')" value="REPLACEMENT"/><el-option :label="$t('workflowText.cancelMissingQuantity')" value="CANCEL_SHORTAGE"/></el-select><el-input v-model="notes[task.id]" :placeholder="$t('workflowText.enterSupplierResolution')"/><el-button type="primary" :loading="saving" @click="saveHandling(task)">{{ $t('workflowText.saveResolution') }}</el-button>
        </div>
        <p v-else-if="task.procurementHandlingNote" class="muted">{{task.procurementHandlingAction ? $t('workflowText.procurementAction') : $t('workflowText.systemAction')}}：<template v-if="task.procurementHandlingAction">{{actionLabel(task.procurementHandlingAction)}} · </template>{{task.procurementHandlingNote}}<template v-if="task.procurementHandledByName"> · {{task.procurementHandledByName}}</template></p>
      </section>
    </el-dialog>
    <FilePreviewDialog v-model="previewOpen" :source="previewBlob" :title="previewName" :content-type="previewBlob?.type"/>
  </section>
</template>
<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import { uiText } from '../i18n'
import {computed,onUnmounted,ref,watch,reactive} from 'vue'
import {useI18n} from 'vue-i18n'
import {ElMessage} from 'element-plus'
import {get,post,http,quietErrors,saveBlob} from '../api'
import {hasPassedDeliveryInspection,type DeliveryQualityTask} from '../lib/deliveryQuality'
import {RELAY_DOWNLOAD_TIMEOUT_MS,relayFailureReason} from '../lib/storageRelay'
import {qualityAttachmentPath} from '../lib/qualityFiles'
import {useAuthStore} from '../stores/auth'
import FilePreviewDialog from './FilePreviewDialog.vue'
const listSort = useTableSort()
const taskLineSort = useTableSort()
const fileSort = useTableSort()

const props=withDefaults(defineProps<{orderId:string;allowHandling?:boolean;canRequest?:boolean;requestHint?:string;autoRefresh?:boolean;compact?:boolean;showRefresh?:boolean}>(),{allowHandling:true,canRequest:false,autoRefresh:true,showRefresh:true})
const emit=defineEmits<{(event:'request'):void;(event:'release-change',allowed:boolean):void;(event:'state-change',state:{passed:boolean;status:string;failed:boolean;loading:boolean}):void}>(),{t}=useI18n(),auth=useAuthStore()
type Line=DeliveryQualityTask['lines'][number]&{id:string;productName:string;uomCode:string;unresolvedQty:string;issueDescription:string}
type Round={id:string;roundNo:number;inspectedAt:string;inspectorName:string;remark:string;lines:{taskLineId:string;result:string;qualifiedQty:string;unqualifiedQty:string;issueDescription:string;handlingSuggestion:string}[]}
type QualityFile={id:string;roundId:string;fileName:string;uploadedByName:string}
type Task=Omit<DeliveryQualityTask,'lines'>&{id:string;taskNo:string;lines:Line[];rounds:Round[];files:QualityFile[];procurementHandlingAction:string;procurementHandlingNote:string;procurementHandledByName:string}
const tasks=ref<Task[]>([]),loading=ref(false),failed=ref(false),detailOpen=ref(false),saving=ref(false),fileLoading=ref('')
const actions=reactive<Record<string,string>>({}),notes=reactive<Record<string,string>>({})
const previewOpen=ref(false),previewBlob=ref<Blob|null>(null),previewName=ref('')
const canHandle=computed(()=>props.allowHandling&&auth.can('procurement:order:write'))
const passed=computed(()=>hasPassedDeliveryInspection(tasks.value)),lines=computed(()=>tasks.value.flatMap(task=>task.lines))
const status=computed(()=>!tasks.value.length?uiText('purchaseFulfillment.uninspected'):passed.value?uiText('purchaseFulfillment.passed'):tasks.value.some(task=>task.status==='REINSPECTION')?uiText('purchaseFulfillment.reinspection'):tasks.value.some(task=>task.status==='IN_PROGRESS')?uiText('purchaseFulfillment.inspecting'):tasks.value.some(task=>task.status==='COMPLETED')?uiText('purchaseFulfillment.failed'):uiText('purchaseFulfillment.pending'))
const trim=(value:string|number)=>String(Number(value)||0)
const formatTime=(value:string)=>value?new Date(value.replace(' ','T').replace(/([+-]\d{2})$/,'$1:00')).toLocaleString():'—'
const resultLabel=(value:string)=>({PASS:uiText('quality.results.PASS'),FAIL:uiText('quality.results.FAIL'),PARTIAL:uiText('quality.results.PARTIAL'),PENDING:uiText('quality.remaining')}[value]||value||uiText('quality.remaining'))
const actionLabel=(value:string)=>({REWORK:uiText('orders.dispositions.REWORK'),REPLACEMENT:uiText('workflowText.replaceGoods'),CANCEL_SHORTAGE:uiText('workflowText.cancelMissingQuantity')}[value]||value)
const taskStatus=(task:Task)=>hasPassedDeliveryInspection([task])?uiText('purchaseFulfillment.passed'):({WAITING:uiText('purchaseFulfillment.pending'),IN_PROGRESS:uiText('purchaseFulfillment.inspecting'),REINSPECTION:uiText('purchaseFulfillment.reinspection'),COMPLETED:uiText('purchaseFulfillment.failed')}[task.status]||task.status)
let generation=0,alive=true
async function load(){const request=++generation;loading.value=true;try{const d=await get<{tasks:Task[]}>(`/purchase-orders/${props.orderId}/quality-inspections`,{},quietErrors);if(!alive||request!==generation)return;tasks.value=d.tasks||[];failed.value=false;emit('release-change',hasPassedDeliveryInspection(tasks.value))}catch{if(alive&&request===generation){failed.value=true;emit('release-change',false)}}finally{if(alive&&request===generation)loading.value=false}}
async function readReport(taskId:string,file:QualityFile,download:boolean){
 if(fileLoading.value)return
 const orderId=props.orderId
 fileLoading.value=file.id
 try{
  const {data:blob}=await http.get<Blob>(qualityAttachmentPath(taskId,file.id,orderId),{...quietErrors,responseType:'blob',timeout:RELAY_DOWNLOAD_TIMEOUT_MS})
  if(!alive||props.orderId!==orderId)return
  if(download)saveBlob(blob,file.fileName)
  else{previewName.value=file.fileName;previewBlob.value=blob;previewOpen.value=true}
 }catch(err){ElMessage.error(`${t('quality.openFailed')}：${relayFailureReason(err)||t('common.networkError')}`)}
 finally{fileLoading.value=''}
}
async function saveHandling(task:Task){if(!canHandle.value||saving.value)return;const action=actions[task.id],note=notes[task.id]?.trim();if(!action||!note){ElMessage.warning(uiText('workflowText.chooseAResolutionAndEnterTheSupplier'));return}saving.value=true;try{await post(`/purchase-orders/${props.orderId}/quality-inspections/handling`,{task_id:Number(task.id),action,result_note:note});ElMessage.success(uiText('workflowText.resolutionSavedAwaitingReinspection'));await load()}finally{saving.value=false}}
watch(()=>props.orderId,()=>{tasks.value=[];failed.value=false;detailOpen.value=false;void load()},{immediate:true})
watch([passed,status,failed,loading],()=>emit('state-change',{passed:passed.value,status:status.value,failed:failed.value,loading:loading.value}),{immediate:true})
defineExpose({refresh:load})
const timer=setInterval(()=>{if(props.autoRefresh&&!loading.value)void load()},15000)
onUnmounted(()=>{alive=false;generation++;clearInterval(timer)})
</script>
<style scoped>
.purchase-quality{border:1px solid var(--el-border-color-light);border-radius:8px;padding:14px;margin:16px 0}.panel-head{display:flex;justify-content:space-between;align-items:center;gap:12px}.panel-head h3{margin:0}.quality-state{display:flex;gap:12px;align-items:center;margin:14px 0;color:var(--el-text-color-secondary);font-size:13px}.quality-summary-line{display:flex;gap:20px;flex-wrap:wrap;padding:10px 0;border-top:1px solid var(--el-border-color-lighter);font-size:13px}.quality-summary-line strong{flex:1;min-width:180px;font-weight:500}.muted{font-size:13px;color:var(--el-text-color-secondary)}.task-section{margin:8px 0 0}.round-record{border-left:3px solid #d9edf7;padding:10px 14px;margin-bottom:10px;font-size:13px}.round-line{margin-top:7px}.handling{display:flex;gap:10px;flex-wrap:wrap;margin-top:14px}.handling>.el-alert{width:100%}.handling>.el-select{width:150px}.handling>.el-input{flex:1;min-width:200px}:global(.purchase-quality-dialog .el-dialog__body){max-height:calc(100vh - 170px);overflow:auto}
.report-note { margin:0 0 8px; color:var(--el-text-color-secondary); font-size:13px; }
.report-heading { display:flex; align-items:center; gap:8px; margin-bottom:4px; }
.report-heading h3,.report-section-title { margin:0; font-size:14px; font-weight:600; }
.report-section-title { display:flex; flex-wrap:wrap; align-items:baseline; gap:8px; padding:8px 0; border-bottom:1px solid var(--el-border-color-lighter); }
.report-section-title span { color:var(--el-text-color-secondary); font-size:13px; font-weight:400; }
.purchase-quality.compact { margin:0; padding:8px 0; border:0; border-bottom:1px solid var(--el-border-color-lighter); border-radius:0; }
.compact > .panel-head { justify-content:flex-start; gap:8px; }
.compact > .panel-head h3 { font-size:14px; }
.compact .panel-actions { margin-inline-start:auto; }
.inline-state { font-size:13px; color:var(--el-text-color-secondary); }
.compact .muted { margin:4px 0 0; }
</style>
<style scoped>
.purchase-quality{padding:14px;margin:14px 0}.panel-head h3{font-size:16px;color:var(--el-text-color-primary)}.quality-state{margin:10px 0}.quality-explanation{font-size:12px;cursor:help;color:var(--el-text-color-secondary)}.quality-summary-table :deep(.el-table__cell){padding:6px 0}.quality-summary-table :deep(.cell){line-height:22px}
</style>
