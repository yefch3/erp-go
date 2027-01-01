<template>
  <section class="review-panel">
    <div class="review-heading"><div><h2>{{ $t('workflowText.pendingContractReview') }}</h2><p>{{ $t('workflowText.reviewSignedPurchaseAndShippingContractsHere') }}</p></div><el-button :loading="loading" @click="load">{{ $t('platform.dlRefresh') }}</el-button></div>
    <el-alert v-if="!canReview" :title="$t('workflowText.youCannotPerformFinancialContractReviews')" type="warning" :closable="false"/>
    <template v-else>
      <div class="review-filters"><el-select v-model="businessFilter" :placeholder="$t('workflowText.allContracts')" style="width:150px" @change="page=1"><el-option :label="$t('workflowText.allContracts')" value=""/><el-option :label="$t('orders.statuses.PENDING_CONTRACT')" value="PROCUREMENT"/><el-option :label="$t('workflowText.shippingContracts')" value="LOGISTICS"/></el-select><el-input v-model="keyword" :placeholder="$t('workflowText.searchContractsOrdersSuppliersForwardersOrFiles')" clearable @input="page=1"/><span>{{filtered.length}} {{ $t('workflowText.pendingReview') }}</span></div>
      <el-alert v-if="error" :title="error" type="error" :closable="false"/>
      <el-table v-else v-loading="loading" :data="paged" @sort-change="listSort.change" :empty-text="$t('workflowText.noMatchingContractsPendingReviewReviewedContracts')">
        <el-table-column sortable="custom" prop="businessType" :label="$t('supplierRecon.businessType')" width="100"><template #default="{row}"><el-tag :type="row.businessType==='LOGISTICS'?'success':'info'">{{row.businessType==='LOGISTICS'?$t('workflowText.shippingContracts'):$t('orders.statuses.PENDING_CONTRACT')}}</el-tag></template></el-table-column><el-table-column sortable="custom" prop="order" :label="$t('workflowText.contractRelatedDocuments')" min-width="170"><template #default="{row}"><strong>{{row.businessType==='LOGISTICS'?(row.businessDocumentNo||$t('workflowText.shippingContractNumberMissing')):row.poNo}}</strong><el-tag v-if="row.businessDocumentNoGenerated" size="small" type="info">{{ $t('shipping.systemGenerated') }}</el-tag><div class="sub">{{ $t('workflowText.sales') }}{{row.exportContractNo||'—'}}<template v-if="row.transportBatchNo"> {{ $t('workflowText.noLabel') }} {{row.transportBatchNo}} {{ $t('workflowText.batch') }}</template></div></template></el-table-column>
        <el-table-column sortable="custom" prop="supplierName" :label="$t('workflowText.supplierForwarder')" min-width="140" show-overflow-tooltip/>
        <el-table-column sortable="custom" prop="totalAmount" :label="$t('supplierRecon.entryAmount')" width="130" align="right"><template #default="{row}">{{row.currency}} {{money(row.totalAmount)}}</template></el-table-column>
        <el-table-column sortable="custom" prop="signedContractName" :label="$t('workflowText.signedContractFile')" min-width="180" show-overflow-tooltip/>
        <el-table-column sortable="custom" prop="signedContractUploadedAt" :label="$t('quality.uploadedAt')" width="145"><template #default="{row}">{{formatTime(row.signedContractUploadedAt)}}</template></el-table-column>
        <el-table-column :label="$t('purchaseFulfillment.status')" width="110"><template #default><el-tag type="warning">{{ $t('purchaseFulfillment.shippingStatuses.CONTRACT_UPLOADED') }}</el-tag></template></el-table-column>
        <el-table-column :label="$t('dailyPrice.actions')" width="120" fixed="right"><template #default="{row}"><el-button type="primary" plain size="small" @click="select(row.id)">{{ $t('workflowText.viewAndVerify') }}</el-button></template></el-table-column>
      </el-table>
      <el-pagination v-if="filtered.length>pageSize" v-model:current-page="page" :page-size="pageSize" :total="filtered.length" layout="total,prev,pager,next"/>
    </template>
    <el-dialog v-model="detailOpen" :title="order?.businessType==='LOGISTICS'?$t('workflowText.shippingContractFinancialReview'):$t('workflowText.financialContractReview')" width="min(920px, 96vw)" :close-on-click-modal="!verifying" :show-close="!verifying" :close-on-press-escape="!verifying">
      <div v-loading="detailLoading">
        <el-alert v-if="detailError" :title="detailError" type="error" :closable="false"/>
        <template v-else-if="order">
          <el-alert :title="order.contractVerifiedAt?$t('workflowText.verifiedAndRemovedFromPendingReviewsRecord'):$t('workflowText.verifyContractDetailsCostsPaymentTermsAnd')" :type="order.contractVerifiedAt?'success':'info'" :closable="false" show-icon/>
          <el-descriptions :column="2" border size="small" class="review-details">
            <el-descriptions-item :label="order.businessType==='LOGISTICS'?$t('shipping.logisticsContractNo'):$t('quality.poNo')">{{order.businessType==='LOGISTICS'?(order.businessDocumentNo||$t('shipping.unfilledTerm')):order.poNo}} <el-tag v-if="order.businessDocumentNoGenerated" size="small" type="info">{{ $t('shipping.systemGenerated') }}</el-tag></el-descriptions-item><el-descriptions-item :label="$t('workflowText.linkedSalesContract')">{{order.exportContractNo||'—'}}</el-descriptions-item>
            <el-descriptions-item :label="$t('workflowText.supplierForwarder')">{{order.supplierName}}</el-descriptions-item><el-descriptions-item :label="$t('supplierRecon.entryAmount')">{{order.currency}} {{money(order.totalAmount)}}</el-descriptions-item>
            <el-descriptions-item v-if="order.businessType==='LOGISTICS'" :label="$t('shipping.transportBatch')" :span="2">{{order.transportBatchNo?$t('workflowText.noLabelLabel')+order.transportBatchNo+$t('workflowText.batchLabelLabel'):$t('workflowText.noHistoricalRecord')}}</el-descriptions-item>
            <el-descriptions-item :label="$t('inquiryWorkspace.offer.paymentTerms')" :span="2">{{order.paymentTerms||'—'}}</el-descriptions-item>
            <el-descriptions-item :label="$t('shipping.signedFileLabel')" :span="2"><a v-if="order.signedContractUrl" :href="order.signedContractUrl" target="_blank" rel="noopener noreferrer">{{order.signedContractName}} {{ $t('workflowText.viewAttachment') }}</a><span v-else>{{order.signedContractName||$t('workflowText.notUploaded')}}{{ $t('workflowText.linkUnavailableRefreshAndRetry') }}</span></el-descriptions-item>
            <el-descriptions-item :label="$t('workflowText.reviewStatus')">{{order.contractVerifiedAt?$t('workflowText.verifiedByFinance'):reviewable?$t('purchaseFulfillment.shippingStatuses.CONTRACT_UPLOADED'):$t('workflowText.reviewUnavailable')}}</el-descriptions-item><el-descriptions-item :label="$t('quality.uploadedAt')">{{formatTime(order.signedContractUploadedAt)}}</el-descriptions-item>
            <template v-if="order.contractVerifiedAt"><el-descriptions-item :label="$t('shipping.verifiedByLabel')">{{order.contractVerifiedByName||'—'}}</el-descriptions-item><el-descriptions-item :label="$t('shipping.verifiedTime')">{{formatTime(order.contractVerifiedAt)}}</el-descriptions-item></template>
          </el-descriptions>
          <el-table v-if="items.length" :data="itemsSort.rows(items)" @sort-change="itemsSort.change" size="small"><el-table-column sortable="custom" prop="productName" :label="$t('workflowText.goods')" min-width="190"/><el-table-column sortable="custom" prop="spec" :label="$t('quality.sourceSpec')" min-width="140"/><el-table-column sortable="custom" prop="qty" :label="$t('inquiryWorkspace.offer.quantity')" width="120" align="right"><template #default="{row}">{{row.qty}} {{row.uomCode}}</template></el-table-column><el-table-column sortable="custom" prop="unitPrice" :label="$t('inquiryWorkspace.quotes.bulkFillRate')" width="120" align="right"/><el-table-column sortable="custom" prop="amount" :label="$t('supplierRecon.entryAmount')" width="130" align="right"/></el-table>
        </template>
      </div>
      <template #footer><el-button :disabled="verifying" @click="detailOpen=false">{{ $t('inquiryWorkspace.offer.closeSpecification') }}</el-button><el-button v-if="reviewable" type="success" :loading="verifying" :disabled="!order?.signedContractUrl" @click="verify">{{ $t('workflowText.confirmVerification') }}</el-button></template>
    </el-dialog>
  </section>
</template>
<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import { uiText } from '../i18n'
import {computed,ref,watch} from 'vue'
import {useRoute,useRouter} from 'vue-router'
import {ElMessage,ElMessageBox} from 'element-plus'
import {get,post,quietErrors} from '../api'
import {useAuthStore} from '../stores/auth'
const listSort = useTableSort(() => { page.value = 1 })
const itemsSort = useTableSort()

type Task={businessDocumentNoGenerated?:boolean;businessType?:string;sourceBusinessId?:string;businessDocumentNo?:string;transportBatchNo?:number;id:string;poNo:string;supplierName:string;exportContractNo:string;currency:string;totalAmount:string;signedContractName:string;signedContractUploadedAt:string}
type Order=Task&{businessType:string;sourceBusinessId:string;status:string;closedAt:string;paymentTerms:string;signedContractUrl:string;contractVerifiedAt:string;contractVerifiedByName:string}
type Item={id:string;productName:string;spec:string;qty:string;uomCode:string;unitPrice:string;amount:string}
const props=defineProps<{orderId?:string;initialKeyword?:string}>(),emit=defineEmits<{verified:[]}>()
const auth=useAuthStore(),route=useRoute(),router=useRouter()
const canReview=computed(()=>auth.can('procurement:recon:write')&&auth.can('procurement:order:read'))
const businessFilter=ref('')
const rows=ref<Task[]>([]),loading=ref(false),error=ref(''),keyword=ref(props.initialKeyword||''),page=ref(1),pageSize=100
const filtered=computed(()=>rows.value.filter(row=>(!businessFilter.value||row.businessType===businessFilter.value)&&(!keyword.value.trim()||[row.poNo,row.exportContractNo,row.businessDocumentNo,row.supplierName,row.signedContractName].some(value=>String(value||'').toLocaleLowerCase().includes(keyword.value.trim().toLocaleLowerCase())))))
const paged=computed(()=>listSort.rows(filtered.value, { order: row => row.businessDocumentNo || row.poNo }).slice((page.value-1)*pageSize,page.value*pageSize))
const detailOpen=ref(false),detailLoading=ref(false),detailError=ref(''),verifying=ref(false),order=ref<Order|null>(null),items=ref<Item[]>([])
const reviewable=computed(()=>{const current=order.value;return canReview.value&&!!current&&['PROCUREMENT','LOGISTICS'].includes(current.businessType)&&Number(current.sourceBusinessId)>0&&current.status==='ORDERED'&&!current.closedAt&&!!current.signedContractUploadedAt&&!current.contractVerifiedAt})
function money(value:string){const n=Number(value);return Number.isFinite(n)?n.toLocaleString('en-US',{minimumFractionDigits:2,maximumFractionDigits:2}):value}
function formatTime(value:string){if(!value)return '—';const date=new Date(value.replace(' ','T').replace(/([+-]\d{2})$/,'$1:00'));return Number.isNaN(date.getTime())?value:date.toLocaleString()}
async function load(){if(!canReview.value)return;loading.value=true;error.value='';try{const data=await get<{purchaseFinance:Task[];logisticsFinance:Task[]}>('/home/execution-todos',{},quietErrors);rows.value=[...(data.purchaseFinance??[]).map(row=>({...row,businessType:'PROCUREMENT'})),...(data.logisticsFinance??[])];page.value=Math.min(page.value,Math.max(1,Math.ceil(filtered.value.length/pageSize)))}catch{rows.value=[];error.value=uiText('workflowText.reviewListUnavailableRefreshAndRetry')}finally{loading.value=false}}
async function open(id:string){if(!canReview.value)return;detailOpen.value=true;detailLoading.value=true;detailError.value='';order.value=null;items.value=[];try{const data=await get<{order:Order;items:Item[]}>(`/purchase-orders/${id}`,{},quietErrors);if(id!==props.orderId)return;if(!['PROCUREMENT','LOGISTICS'].includes(data.order.businessType)||Number(data.order.sourceBusinessId)<=0){detailError.value=uiText('workflowText.thisDocumentIsOutsideFinancialReviewCheck');return}if(data.order.businessType==='LOGISTICS'){const meta=await get<{row:{transportBatchNo:number;businessDocumentNoGenerated:boolean}}>(`/shipping/contract-handoffs/${data.order.sourceBusinessId}/payment-status`,{},quietErrors);if(id!==props.orderId)return;data.order.transportBatchNo=meta.row.transportBatchNo;data.order.businessDocumentNoGenerated=meta.row.businessDocumentNoGenerated}order.value=data.order;items.value=data.items??[]}catch{detailError.value=uiText('workflowText.cannotLoadContractCheckPermissionsAndReopen')}finally{detailLoading.value=false}}
function select(id:string){if(props.orderId===id){void open(id);return}void router.push({path:'/supplier-recon',query:{...route.query,view:'contracts',order:id}})}
async function verify(){if(!reviewable.value||!order.value||verifying.value)return;const id=order.value.id;try{await ElMessageBox.confirm(uiText('workflowText.isTheContractSignedByBothParties', { p0: order.value.signedContractName }),uiText('workflowText.verifySignedContract'),{type:'warning'})}catch{return}verifying.value=true;try{await post(order.value.businessType==='LOGISTICS'?`/shipping/contract-handoffs/${order.value.sourceBusinessId}/contract/verify`:`/purchase-orders/${id}/contract/verify`,{});ElMessage.success(uiText('workflowText.signedContractVerified'));await Promise.all([load(),open(id)]);emit('verified')}finally{verifying.value=false}}
watch(()=>props.initialKeyword,value=>{keyword.value=value||'';page.value=1})
watch(()=>props.orderId,id=>{if(id)void open(id);else detailOpen.value=false},{immediate:true})
watch(canReview,()=>{void load()},{immediate:true})
</script>
<style scoped>
.review-panel{padding:18px 20px;border:1px solid #dce8ef;border-radius:10px;background:#fff}.review-heading{display:flex;justify-content:space-between;align-items:center;gap:14px}.review-heading h2{margin:0;font-size:18px}.review-heading p,.sub{color:#75818e;font-size:12px}.review-filters{display:flex;align-items:center;gap:14px;margin:14px 0}.review-filters .el-input{max-width:380px}.review-details{margin:16px 0}.review-panel :deep(.el-table :is(th,td).el-table__cell > .cell){text-align:left!important}.review-panel :deep(.el-table :is(th,td).el-table__cell.is-right > .cell){text-align:right!important}.el-pagination{margin-top:12px;justify-content:flex-end}
</style>
