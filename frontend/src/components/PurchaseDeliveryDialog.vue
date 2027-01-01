<template>
  <div>
    <el-dialog v-model="opened" :title="$t('workflowText.factoryDelivery', { p0: selected?.poNo||'' })" width="min(1080px,94vw)" top="5vh" class="delivery-dialog" append-to-body>
      <template v-if="selected">
        <el-descriptions :column="2"><el-descriptions-item :label="$t('menu.suppliers')">{{selected.supplierName}}</el-descriptions-item><el-descriptions-item :label="$t('workflowText.handoverLocation')">{{deliveryDestination(selected)}}</el-descriptions-item></el-descriptions>
        <PurchaseOrderRemark :remark="selected.remark"/>
        <el-descriptions v-if="selected.historical" :column="2"><el-descriptions-item :label="t('historicalShipping.contract')">{{selected.exportContractNo || '—'}}</el-descriptions-item><el-descriptions-item :label="t('historicalShipping.port')">{{selected.destinationPort || '—'}}</el-descriptions-item></el-descriptions>
        <PurchaseQualityPanel v-if="opened" :order-id="selected.id" :allow-handling="false" @release-change="passed=$event"/>
        <el-alert v-if="!passed" :title="$t('workflowText.readOnlyUntilTheEntireOrderPasses')" type="warning" :closable="false"/>
        <el-table :data="listSort.rows(items)" @sort-change="listSort.change" size="small">
          <el-table-column sortable="custom" prop="productName" :label="$t('inquiryWorkspace.offer.product')" min-width="220"/>
          <el-table-column sortable="custom" prop="spec" :label="$t('quality.sourceSpec')" min-width="150"/>
          <el-table-column sortable="custom" prop="qty" :label="$t('purchaseFulfillment.quantity')" width="120" align="right"><template #default="{row}">{{row.qty}} {{row.uomCode}}</template></el-table-column>
          <el-table-column sortable="custom" prop="receivedQty" :label="$t('purchaseFulfillment.completeDelivery')" width="120" align="right"><template #default="{row}">{{row.receivedQty}} {{row.uomCode}}</template></el-table-column>
          <el-table-column v-if="canRegister" :label="$t('workflowText.thisDelivery')" width="150"><template #default="{row}"><el-input v-model="quantities[row.id]" :aria-label="$t('workflowText.deliveryQuantity', { p0: row.productName })" :disabled="!passed||saving||remaining(row)<=0"/></template></el-table-column>
        </el-table>
        <template v-if="canRegister">
          <div class="entry"><el-form-item :label="$t('workflowText.actualDeliveryDate')"><el-date-picker v-model="actualDate" type="date" value-format="YYYY-MM-DD" :disabled="!passed||saving"/></el-form-item><el-form-item :label="$t('workflowText.handoverNotesLabel')"><el-input v-model="remark" :disabled="!passed||saving"/></el-form-item></div>
          <div class="proof-upload"><label>{{ $t('workflowText.proofOfDeliveryOptionalUpTo5') }} <input type="file" multiple :disabled="!passed||saving" @change="pickFiles"/></label><span v-if="proofFiles.length">{{proofFiles.map(file=>file.name).join('、')}}</span></div>
          <el-button type="primary" :loading="saving" :disabled="!passed" @click="save">{{ $t('workflowText.confirmFactoryDelivery') }}</el-button>
        </template>
        <h3>{{ $t('workflowText.factoryDeliveryHistory') }}</h3>
        <el-table :data="receiptsSort.rows(receipts, { actualDeliveryDate: row => row.actualDeliveryDate || row.receivedAt })" @sort-change="receiptsSort.change" size="small" :empty-text="$t('workflowText.noDeliveriesYet')">
          <el-table-column sortable="custom" prop="receiptNo" :label="$t('purchaseFulfillment.receiptNo')" min-width="180"/><el-table-column sortable="custom" prop="actualDeliveryDate" :label="$t('workflowText.actualDeliveryDate')" width="140"><template #default="{row}">{{row.actualDeliveryDate||row.receivedAt?.slice(0,10)||'—'}}</template></el-table-column><el-table-column sortable="custom" prop="totalQty" :label="$t('inquiryWorkspace.offer.quantity')" width="95"/><el-table-column sortable="custom" prop="operatorName" :label="$t('purchaseFulfillment.reportedBy')" width="140"/><el-table-column sortable="custom" prop="remark" :label="$t('workflowText.handoverNotesLabel')" min-width="180"/><el-table-column :label="$t('workflowText.supportingDocuments')" min-width="180"><template #default="{row}"><el-button v-for="file in row.proofFiles" :key="file.id" link type="primary" @click="previewProof(file)">{{file.fileName}}</el-button></template></el-table-column>
        </el-table>
      </template>
    </el-dialog>
    <FilePreviewDialog v-model="previewOpen" :source="previewBlob" :title="previewName" :content-type="previewBlob?.type"/>
  </div>
</template>
<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import { uiText } from '../i18n'
import {computed,reactive,ref,watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {ElMessage} from 'element-plus'
import {get,post,download,quietErrors} from '../api'
import {useAuthStore} from '../stores/auth'
import {hasPassedDeliveryInspection,type DeliveryQualityTask} from '../lib/deliveryQuality'
import {deliveryDestination} from '../lib/purchaseDelivery'
import PurchaseQualityPanel from './PurchaseQualityPanel.vue'
import PurchaseOrderRemark from './PurchaseOrderRemark.vue'
import FilePreviewDialog from './FilePreviewDialog.vue'
const listSort = useTableSort()
const receiptsSort = useTableSort()

const props=defineProps<{modelValue:boolean;orderId:string;readOnly?:boolean}>()
const emit=defineEmits<{(event:'update:modelValue',value:boolean):void;(event:'saved'):void}>()
const opened=computed({get:()=>props.modelValue,set:value=>emit('update:modelValue',value)})
const auth=useAuthStore()
const {t}=useI18n()
type Order={historical?:boolean;exportContractNo?:string;destinationPort?:string;id:string;poNo:string;supplierName:string;remark?:string;expectedDate:string;status:string;fulfillmentMode:string;businessType:string;deliveryPortCode:string;deliveryPortName:string;deliveryAddress:string;closedAt:string;sourceBusinessId:string;contractVerifiedAt:string}
type Item={id:string;productName:string;spec:string;qty:string;receivedQty:string;uomCode:string}
type Proof={id:string;fileName:string}
type Receipt={id:string;receiptNo:string;actualDeliveryDate:string;receivedAt:string;totalQty:string;operatorName:string;remark:string;proofFiles:Proof[]}
const selected=ref<Order|null>(null),items=ref<Item[]>([]),receipts=ref<Receipt[]>([]),passed=ref(false),saving=ref(false),quantities=reactive<Record<string,string>>({}),actualDate=ref(''),remark=ref(''),proofFiles=ref<File[]>([])
const previewOpen=ref(false),previewBlob=ref<Blob|null>(null),previewName=ref('')
const canRegister=computed(()=>!props.readOnly&&auth.can('procurement:order:write')&&selected.value&&selected.value.fulfillmentMode!=='WAREHOUSE'&&!selected.value.closedAt&&['ORDERED','PARTIALLY_RECEIVED'].includes(selected.value.status))
let requestKey=''
const remaining=(item:Item)=>Math.max(0,Number(item.qty)-Number(item.receivedQty))
async function openOrder(order:Pick<Order,'id'>){const [d,q]=await Promise.all([get<{order:Order;items:Item[];receipts:Receipt[]}>(`/purchase-orders/${order.id}`),get<{tasks:DeliveryQualityTask[]}>(`/purchase-orders/${order.id}/quality-inspections`)]);selected.value=d.order;items.value=d.items||[];receipts.value=d.receipts||[];passed.value=hasPassedDeliveryInspection(q.tasks||[]);Object.keys(quantities).forEach(key=>delete quantities[key]);items.value.forEach(item=>quantities[item.id]=String(remaining(item)));actualDate.value=new Date().toLocaleDateString('en-CA');remark.value='';proofFiles.value=[];requestKey=crypto.randomUUID();opened.value=true}
function pickFiles(event:Event){const files=Array.from((event.target as HTMLInputElement).files||[]);if(files.length>5||files.reduce((sum,file)=>sum+file.size,0)>2*1024*1024){ElMessage.warning(uiText('workflowText.upTo5FilesAnd2MB'));(event.target as HTMLInputElement).value='';return}proofFiles.value=files}
async function encode(file:File){return new Promise<string>((resolve,reject)=>{const reader=new FileReader();reader.onload=()=>resolve(String(reader.result).split(',')[1]);reader.onerror=reject;reader.readAsDataURL(file)})}
async function save(){if(!selected.value||!passed.value||saving.value||!canRegister.value)return;if(!actualDate.value){ElMessage.warning(uiText('workflowText.selectActualDeliveryDate'));return}const lines=items.value.filter(item=>Number(quantities[item.id])>0).map(item=>({po_item_id:Number(item.id),qty:quantities[item.id]}));if(!lines.length){ElMessage.warning(uiText('workflowText.enterDeliveryQuantity'));return}saving.value=true;try{const proofs=await Promise.all(proofFiles.value.map(async file=>({file_name:file.name,content_type:file.type,file_data:await encode(file)})));const result=await post<{receiptNo:string}>(`/purchase-orders/${selected.value.id}/receive`,{warehouse_id:0,lines,remark:remark.value,actual_delivery_date:actualDate.value,proof_files:proofs,request_key:requestKey});ElMessage.success(uiText('workflowText.deliveryRecorded', { p0: result.receiptNo }));opened.value=false;emit('saved')}finally{saving.value=false}}
async function previewProof(file:Proof){if(!selected.value)return;const result=await download(`/purchase-orders/${selected.value.id}/receipt-proofs/${file.id}/download`);previewName.value=file.fileName;previewBlob.value=result.blob;previewOpen.value=true}
watch(()=>[props.modelValue,props.orderId] as const,async([open,id])=>{if(open&&id){selected.value=null;await openOrder({id})}},{immediate:true})
</script>
<style scoped>
.entry{display:grid;grid-template-columns:300px 1fr;gap:20px;margin-top:18px}.proof-upload{display:flex;gap:12px;flex-wrap:wrap;font-size:13px;margin-bottom:15px}.proof-upload input{max-width:270px}:global(.delivery-dialog .el-dialog__body){max-height:calc(100vh - 160px);overflow:auto}
@media(max-width:700px){.entry{grid-template-columns:1fr}}
</style>
