<template>
 <div class="fulfillment-progress">
  <section class="fulfillment-overview" :aria-label="$t('workflowText.overallProgress')">
   <span v-for="metric in metrics" :key="metric.key" class="progress-metric">
    {{ metric.label }} <b>{{ totals.map(row => number(row[metric.key]) + ' ' + row.unit).join(' / ') || '—' }}</b>
   </span>
   <span class="progress-quality" role="status">{{ $t('workflowText.inspectionStatus') }}{{ quality.loading ? $t('workflowText.loadingLabel') : quality.failed ? $t('workflowText.loadFailed') : quality.status }}<span v-if="nextAction"> · {{ nextAction }}</span></span>
   <el-button link type="primary" size="small" :loading="loading" :title="updated ? $t('workflowText.updated') + updated + $t('workflowText.refreshesEvery15S') : undefined" @click="refreshAll">{{ $t('purchaseFulfillment.refresh') }}</el-button>
  </section>
  <slot name="supplier" />
  <PurchaseQualityPanel compact ref="qualityPanel" :order-id="orderId" :can-request="canRequest" :request-hint="requestHint" :auto-refresh="false" :show-refresh="false" @state-change="quality=$event" @request="emit('request')"/>
  <section class="progress-section delivery-section">
   <div class="delivery-heading">
    <h3>{{isWarehouse?$t('workflowText.received'):$t('workflowText.delivered')}}</h3>
    <span v-if="!deliveryError">{{deliveryStateLabel}}</span>
    <el-button v-if="canManageDelivery&&deliveryState!=='fullyDelivered'" size="small" type="primary" :disabled="!quality.passed||quality.failed||quality.loading" @click="deliveryOpen=true">{{ $t('workflowText.recordDelivery') }}</el-button>
   </div>
   <el-alert v-if="deliveryError" :title="$t('purchaseFulfillment.deliveryError')" type="error" :closable="false"/>
   <template v-else>
    <details v-if="goods.length" class="delivery-lines">
     <summary>{{ isWarehouse ? $t('workflowText.receiptDetails') : $t('workflowText.deliveryDetails') }}（{{goods.length}}）</summary>
    <el-table :data="listSort.rows(goods, { remainingQty: row => Number(row.qty) - Number(row.receivedQty) })" @sort-change="listSort.change" size="small">
     <el-table-column sortable="custom" prop="productName" :label="$t('inquiryWorkspace.offer.product')" min-width="230" show-overflow-tooltip/><el-table-column sortable="custom" prop="spec" :label="$t('quality.sourceSpec')" min-width="140" show-overflow-tooltip/>
     <el-table-column sortable="custom" prop="qty" :label="$t('purchaseFulfillment.quantity')" width="125" align="right"><template #default="{row}">{{number(row.qty)}} {{row.uomCode}}</template></el-table-column>
     <el-table-column sortable="custom" prop="receivedQty" :label="isWarehouse?$t('purchaseFulfillment.completeWarehouse'):$t('purchaseFulfillment.completeDelivery')" width="125" align="right"><template #default="{row}">{{number(row.receivedQty)}} {{row.uomCode}}</template></el-table-column>
     <el-table-column sortable="custom" prop="remainingQty" :label="isWarehouse?$t('purchaseFulfillment.warehousePending'):$t('purchaseFulfillment.remaining')" width="125" align="right"><template #default="{row}">{{number(Math.max(0,Number(row.qty)-Number(row.receivedQty)))}} {{row.uomCode}}</template></el-table-column>
    </el-table>
    </details>
    <div v-if="receipts.length" class="records-title">{{isWarehouse?$t('workflowText.receiptBatch'):$t('workflowText.deliveryBatch')}} <span>{{receipts.length}} {{ $t('workflowText.transactions') }}</span></div>
    <el-table v-if="receipts.length" :data="receiptsSort.rows(receipts, { actualDeliveryDate: row => row.actualDeliveryDate || row.receivedAt })" @sort-change="receiptsSort.change" size="small" :empty-text="$t('purchaseFulfillment.noReceipts')" class="receipt-history">
     <el-table-column sortable="custom" prop="receiptNo" :label="$t('purchaseFulfillment.receiptNo')" min-width="175" show-overflow-tooltip/><el-table-column sortable="custom" prop="actualDeliveryDate" :label="$t('orders.actualDate')" width="115"><template #default="{row}">{{row.actualDeliveryDate||row.receivedAt?.slice(0,10)||'—'}}</template></el-table-column>
     <el-table-column sortable="custom" prop="totalQty" :label="$t('inquiryWorkspace.offer.quantity')" width="130" align="right"><template #default="{row}">{{number(row.totalQty)}} {{totals.length===1?totals[0].unit:$t('workflowText.multipleUnits')}}</template></el-table-column>
     <el-table-column sortable="custom" prop="operatorName" :label="$t('purchaseFulfillment.reportedBy')" min-width="130" show-overflow-tooltip/><el-table-column sortable="custom" prop="remark" :label="$t('workflowText.handoverNotesLabel')" min-width="150" show-overflow-tooltip/>
     <el-table-column :label="$t('workflowText.supportingDocuments')" min-width="150"><template #default="{row}"><el-button v-for="file in row.proofFiles" :key="file.id" link type="primary" class="proof-link" @click="previewProof(file)">{{file.fileName}}</el-button><span v-if="!row.proofFiles?.length">—</span></template></el-table-column>
    </el-table>
    <p v-if="isWarehouse" class="progress-hint">{{ $t('workflowText.updatedFromWarehouseReceipts') }}</p>
   </template>
  </section>
  <PurchaseDeliveryDialog v-model="deliveryOpen" :order-id="orderId" @saved="deliverySaved"/>
  <FilePreviewDialog v-model="previewOpen" :source="previewBlob" :title="previewName" :content-type="previewBlob?.type"/>
 </div>
</template>
<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import { uiText } from '../i18n'
import {computed,onUnmounted,ref,watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {ElMessage} from 'element-plus'
import {get,download,quietErrors} from '../api'
import {useAuthStore} from '../stores/auth'
import PurchaseDeliveryDialog from './PurchaseDeliveryDialog.vue'
import PurchaseQualityPanel from './PurchaseQualityPanel.vue'
import FilePreviewDialog from './FilePreviewDialog.vue'
import {deliveryStatusKey} from '../lib/purchaseDelivery'
import {fulfillmentTotals,fulfillmentNumber as number} from '../lib/fulfillmentOverview'
const listSort = useTableSort()
const receiptsSort = useTableSort()

const props=defineProps<{orderId:string;canRequest?:boolean;requestHint?:string}>()
const emit=defineEmits<{(event:'request'):void;(event:'delivery-saved'):void}>()
const {t}=useI18n(),auth=useAuthStore()
type Goods={productName:string;spec:string;qty:string;receivedQty:string;uomCode:string}
type Proof={id:string;fileName:string}
type Receipt={receiptNo:string;receivedAt:string;actualDeliveryDate:string;totalQty:string;operatorName:string;remark:string;proofFiles:Proof[]}
const goods=ref<Goods[]>([]),receipts=ref<Receipt[]>([])
const loading=ref(false),deliveryError=ref(false),updated=ref('')
const qualityPanel=ref<InstanceType<typeof PurchaseQualityPanel>|null>(null),quality=ref({passed:false,status:uiText('workflowText.loadingLabel'),failed:false,loading:true})
const totals=computed(()=>deliveryError.value?[]:fulfillmentTotals(goods.value))
const isWarehouse=ref(false),deliveryOpen=ref(false),orderStatus=ref(''),closedAt=ref('')
const metrics=computed(()=>[{key:'ordered',label:uiText('workflowText.totalPurchased')},{key:'delivered',label:isWarehouse.value?uiText('purchaseFulfillment.completeWarehouse'):uiText('purchaseFulfillment.completeDelivery')},{key:'remaining',label:isWarehouse.value?uiText('purchaseFulfillment.warehousePending'):uiText('purchaseFulfillment.remaining')}] as const)
let generation=0,alive=true
const deliveryState=computed(()=>goods.value.length&&goods.value.every(row=>Number(row.qty)>0&&Number(row.receivedQty)>=Number(row.qty))?'fullyDelivered':goods.value.some(row=>Number(row.receivedQty)>0)?'partiallyDelivered':'undelivered')
const canManageDelivery=computed(()=>!deliveryError.value&&!isWarehouse.value&&auth.can('procurement:order:write')&&!closedAt.value&&['ORDERED','PARTIALLY_RECEIVED','RECEIVED'].includes(orderStatus.value))
const nextAction=computed(()=>{
 if(loading.value||quality.value.loading)return uiText('workflowText.checkingProcurementInspectionAndDelivery')
 if(deliveryError.value||quality.value.failed)return uiText('workflowText.progressIncompleteRefreshBeforeContinuing')
 if(closedAt.value||orderStatus.value==='CLOSED')return uiText('workflowText.orderClosedFulfillmentHistoryBelow')
 if(orderStatus.value==='CANCELLED')return uiText('workflowText.orderCanceledHistoryBelow')
 if(!goods.value.length)return uiText('workflowText.noPurchaseLines')
 if(!quality.value.passed)return isWarehouse.value?uiText('workflowText.warehouseReceiptAfterApproval'):uiText('workflowText.recordDeliveryAfterApproval')
 return ''
})
const deliveryStateLabel=computed(()=>deliveryState.value==='undelivered'?t('purchaseFulfillment.undelivered'):t(deliveryStatusKey({status:deliveryState.value==='fullyDelivered'?'RECEIVED':'PARTIALLY_RECEIVED',fulfillmentMode:isWarehouse.value?'WAREHOUSE':'DIRECT_SHIP'})))
async function deliverySaved(){await refreshAll();emit('delivery-saved')}
const previewOpen=ref(false),previewBlob=ref<Blob|null>(null),previewName=ref('')
async function previewProof(file:Proof){try{const result=await download(`/purchase-orders/${props.orderId}/receipt-proofs/${file.id}/download`);previewName.value=file.fileName;previewBlob.value=result.blob;previewOpen.value=true}catch{ElMessage.error(uiText('workflowText.couldNotLoadProofOfDeliveryRetry'))}}
async function refreshAll(){await Promise.all([load(),qualityPanel.value?.refresh()])}
async function load(){
 const id=props.orderId,request=++generation;loading.value=true
 try{
  const delivery=await get<{order:{fulfillmentMode:string;status:string;closedAt:string};items:Goods[];receipts:Receipt[]}>(`/purchase-orders/${id}`,{},quietErrors)
  if(!alive||request!==generation)return
  orderStatus.value=delivery.order.status;closedAt.value=delivery.order.closedAt
  isWarehouse.value=delivery.order.fulfillmentMode==='WAREHOUSE';deliveryError.value=false
  goods.value=delivery.items??[];receipts.value=delivery.receipts??[]
 }catch{
  if(!alive||request!==generation)return
  deliveryError.value=true;goods.value=[];receipts.value=[];orderStatus.value='';closedAt.value=''
 }finally{
  if(alive&&request===generation){updated.value=new Date().toLocaleTimeString('zh-CN',{hour12:false});loading.value=false}
 }
}
watch(()=>props.orderId,()=>{goods.value=[];receipts.value=[];updated.value='';quality.value={passed:false,status:uiText('workflowText.loadingLabel'),failed:false,loading:true};previewOpen.value=false;void load()},{immediate:true})
const timer=setInterval(()=>{if(!loading.value)void refreshAll()},15000)
onUnmounted(()=>{alive=false;generation++;clearInterval(timer)})
</script>
<style scoped>
.fulfillment-overview { display:flex; align-items:baseline; flex-wrap:wrap; gap:6px 18px; padding:3px 0 10px; border-bottom:1px solid var(--el-border-color-lighter); font-size:13px; }
.progress-metric { white-space:nowrap; }
.progress-metric b { font-weight:500; font-variant-numeric:tabular-nums; }
.progress-quality { color:var(--el-text-color-regular); }
.fulfillment-overview .el-button { margin-inline-start:auto; }
.progress-heading,.delivery-actions { display:flex; align-items:center; gap:12px; }
.progress-hint { font-size:12px; color:var(--el-text-color-secondary); }
.progress-section{border:1px solid var(--el-border-color-light);border-radius:8px;padding:14px;margin-top:14px}.progress-heading{justify-content:space-between;margin-bottom:10px}.progress-heading h3{font-size:16px;margin:0;color:var(--el-text-color-primary)}.progress-hint{margin:10px 0 0;line-height:1.5}.blocked-hint{font-size:13px;color:var(--el-color-warning-dark-2);margin:0 0 10px}.records-title{margin:14px 0 6px;font-size:13px;font-weight:600}.records-title span{font-weight:400;color:var(--el-text-color-secondary);margin-left:8px}.proof-link{max-width:100%;height:auto;white-space:normal;overflow-wrap:anywhere;line-height:1.5}.fulfillment-progress :deep(.el-table .cell){line-height:22px}.fulfillment-progress :deep(.el-table__cell){padding:6px 0}.fulfillment-progress :deep(.el-table th.el-table__cell){color:#294551}
.delivery-section { border:0; border-bottom:1px solid var(--el-border-color-lighter); border-radius:0; padding:8px 0; margin:0; }
.delivery-heading { display:flex; align-items:center; gap:8px; font-size:13px; color:var(--el-text-color-secondary); }
.delivery-heading h3 { margin:0; font-size:14px; color:var(--el-text-color-primary); }
.delivery-heading .el-button { margin-inline-start:auto; }
.delivery-lines { margin-top:5px; }
.delivery-lines summary { cursor:pointer; width:fit-content; font-size:12px; color:var(--el-text-color-regular); }
</style>
