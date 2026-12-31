<template>
  <el-dialog :model-value="modelValue" :title="orderId ? $t('workflowText.completeHistoricalPurchaseOrder') : $t('workflowText.recordHistoricalPurchaseOrder')" width="min(1100px, 96vw)" top="5vh" class="historical-order-dialog" :close-on-click-modal="false" @update:model-value="emit('update:modelValue', $event)">
    <el-alert :closable="false" type="info" :title="$t('workflowText.recordAPreviousPurchaseOrderThatIs')" />
    <el-form label-position="top" size="small" class="history-form" v-loading="loading">
      <el-form-item :label="$t('historicalShipping.poNo')"><el-input v-model="form.poNo" :disabled="!!savedId" maxlength="50" :placeholder="$t('orders.autoCode')" /></el-form-item>
      <el-form-item :label="$t('workflowText.supplierOptional')">
        <SupplierSelect
          v-if="props.modelValue"
          :model-value="form.supplierId"
          :pinned-option="pinnedSupplier"
          :disabled="loading || !canReadSuppliers || (confirmed && !!savedSupplierId)"
          :placeholder="$t('workflowText.canBeAddedLater')"
          :aria-label="$t('workflowText.supplierOptional')"
          @update:model-value="form.supplierId = String($event || '')"
        />
      </el-form-item>
      <el-form-item :label="$t('workflowText.factoryContractNoOptional')"><el-input v-model="form.factoryContractNo" clearable /></el-form-item>
      <el-form-item :label="$t('workflowText.originalOrderDate')" required><el-date-picker v-model="form.originalDate" type="date" value-format="YYYY-MM-DD" style="width:100%" /></el-form-item>
      <el-form-item :label="$t('bankTransactions.currency')"><el-select v-model="form.currency" filterable allow-create style="width:100%"><el-option v-for="c in ['CNY','USD','EUR','GBP','JPY']" :key="c" :value="c" /></el-select></el-form-item>
      <el-form-item :label="$t('workflowText.expectedArrival')"><el-date-picker v-model="form.expectedDate" type="date" value-format="YYYY-MM-DD" style="width:100%" /></el-form-item>
      <el-form-item :label="$t('supplierRecon.buyer')"><el-select v-if="buyerChoices.length" v-model="buyerId" filterable :disabled="saving" style="width:100%"><el-option v-for="o in buyerChoices" :key="o.value" :value="o.value" :label="o.label" /></el-select><el-input v-else :model-value="buyerName" disabled /></el-form-item>
      <el-form-item :label="$t('workflowText.totalAmount')"><el-input :model-value="totalAmount" disabled /></el-form-item>
      <el-form-item :label="t('historicalShipping.optionalContract')" class="history-trade-field"><el-input v-model="form.exportContractNo" maxlength="50" :placeholder="t('historicalShipping.contractPlaceholder')" /></el-form-item>
      <el-form-item :label="t('historicalShipping.optionalPort')" class="history-trade-field"><el-input v-model="form.destinationPort" maxlength="200" :placeholder="t('historicalShipping.portPlaceholder')" /></el-form-item>
    </el-form>
    <div v-if="!confirmed" class="history-tools">
      <el-button size="small" :disabled="saving || importing" @click="downloadTemplate">{{ $t('workflowText.downloadExcelTemplate') }}</el-button>
      <el-button size="small" :loading="importing" :disabled="saving || loading" @click="excelInput?.click()">{{ $t('workflowText.importExcel') }}</el-button>
      <input ref="excelInput" type="file" accept=".xlsx,.xls" hidden @change="importExcel" />
      <span>{{ $t('workflowText.importedLinesWillBeAppendedReviewBefore') }}</span>
    </div>
    <el-alert v-if="importMessage" :title="importMessage" :type="importErrors.length ? 'warning' : 'success'" :closable="true" @close="importMessage=''" />
    <details v-if="importMessage && importErrors.length" class="history-tools"><summary>{{ $t('workflowText.viewSkippedRows') }}{{importErrors.length}}）</summary><div><div v-for="error in importErrors" :key="error">{{error}}</div></div></details>
    <ColumnFillRegion :rows="form.lines" :fields="[{key:'spec',column:1},{key:'qty',column:2},{key:'uom',column:3},{key:'unitPrice',column:4}]" :editable="!confirmed">
    <el-table :data="form.lines" class="history-lines" size="small" max-height="380">
      <el-table-column :label="$t('workflowText.productNameLabel')" min-width="165"><template #default="{row}"><el-select  :model-value="row.productId !== '0' ? row.productId : row.productName" filterable allow-create default-first-option :disabled="confirmed" size="small" :placeholder="$t('workflowText.selectAProductOrEnterItsFormer')" @change="(value:string)=>chooseProduct(row,value)"><el-option v-if="row.productId!=='0' && !products.some(p=>p.id===row.productId)" :value="row.productId" :label="row.productName" /><el-option v-for="p in products" :key="p.id" :value="p.id" :label="`${p.code} · ${p.name}`" /></el-select></template></el-table-column>
      <el-table-column :label="$t('quality.sourceSpec')" min-width="170"><template #default="{row}"><el-input v-model="row.spec" :disabled="confirmed" size="small" maxlength="300" /></template></el-table-column>
      <el-table-column :label="$t('workflowText.orderQuantity')" width="110"><template #default="{row}"><el-input v-model="row.qty" :disabled="confirmed" size="small" /></template></el-table-column>
      <el-table-column :label="$t('workflowText.unit')" width="95"><template #default="{row}"><el-input v-model="row.uom" :disabled="confirmed" size="small" maxlength="32" placeholder="MT/PCS" /></template></el-table-column>
      <el-table-column :label="$t('inquiryWorkspace.quotes.bulkFillRate')" width="120"><template #default="{row}"><el-input v-model="row.unitPrice" size="small" :placeholder="$t('shipping.unfilledTerm')" /></template></el-table-column>
      <el-table-column :label="$t('supplierRecon.entryAmount')" width="120"><template #default="{row}">{{ amount(row) }}</template></el-table-column>
      <el-table-column v-if="!confirmed" width="65"><template #default="{$index}"><el-button link type="danger" @click="form.lines.splice($index,1)">{{ $t('quality.removeFile') }}</el-button></template></el-table-column>
    </el-table>
    </ColumnFillRegion>
    <div class="history-tools"><el-button v-if="!confirmed" size="small" @click="form.lines.push(blankLine())">{{ $t('inquiryWorkspace.detail.addProduct') }}</el-button><span>{{ $t('workflowText.addTheSupplierAndPricesBeforeRecording') }}</span></div>
    <el-input v-model="form.remark" type="textarea" :rows="2" :placeholder="$t('receivableDue.closeNote')" />
    <div class="history-tools"><label>{{ $t('workflowText.originalContractOrderFilesUpTo10') }} <input type="file" multiple @change="selectFiles" /></label></div>
    <div v-for="f in files" :key="f.id" class="history-file">{{f.fileName}} <el-button link type="primary" @click="downloadFile(f)">{{ $t('quality.downloadFile') }}</el-button></div>
    <template #footer><el-button :disabled="saving" @click="emit('update:modelValue',false)">{{ $t('masterDelete.close') }}</el-button><el-button v-if="!confirmed" :loading="saving" @click="save(false)">{{ $t('inquiryWorkspace.detail.saveDraft') }}</el-button><el-button type="primary" :loading="saving" :disabled="loading" @click="save(true)">{{ confirmed ? $t('workflowText.saveDetails') : $t('workflowText.confirmEntry') }}</el-button></template>
  </el-dialog>
</template>
<script setup lang="ts">
import { uiText } from '../i18n'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { get, post, put, download, saveBlob, quietErrors } from '../api'
import { buyerChangeFailure, buyerOptions, isBuyerChange, type BuyerCandidate } from '../lib/orderBuyer'
import { historicalLineHeaders, parseHistoricalLines } from '../lib/historicalLineImport'
import { useAuthStore } from '../stores/auth'
import ColumnFillRegion from './ColumnFillRegion.vue'
import SupplierSelect from './masterdata/SupplierSelect.vue'
import { hasId } from '../lib/protoId'
const excelInput=ref<HTMLInputElement>(),importing=ref(false),importMessage=ref(''),importErrors=ref<string[]>([])
const auth=useAuthStore(),buyerName=ref(auth.employeeName)
const canReadSuppliers = auth.can('masterdata:supplier:read')
// 采购员可选（#643）：补录常常是一个人统一录、再分给真正负责的采购。单子先照旧存在录入人名下——
// 后面传附件、确认都要用到她对这张单的权限——全部存好之后，最后一步才换给选中的同事。
// savedBuyerId 是单子上现在写着的那位；buyerId 是下拉里选的。候选名单取不到就退回原来的只读框。
const buyers=ref<BuyerCandidate[]>([]),buyerId=ref(''),savedBuyerId=ref('')
const buyerChoices=computed(()=>buyers.value.length?buyerOptions(buyers.value,{id:savedBuyerId.value,name:buyerName.value}):[])
const { t } = useI18n()
const products=ref<{id:string;code:string;name:string;baseUomCode:string}[]>([])
const props=defineProps<{modelValue:boolean;orderId?:string}>()
const emit=defineEmits<{ 'update:modelValue':[boolean];saved:[string] }>()
type Line={id:string;productId:string;productName:string;spec:string;uom:string;qty:string;unitPrice:string}
const blankLine=():Line=>({id:'0',productId:'0',productName:'',spec:'',uom:'',qty:'',unitPrice:''})
const empty=()=>({supplierId:'',factoryContractNo:'',poNo:'',originalDate:'',currency:'CNY',expectedDate:'',payableDueDate:'',remark:'',exportContractNo:'',destinationPort:'',lines:[blankLine()]})
const form=reactive(empty())
const files=ref<{id:string;fileName:string}[]>([]),pendingFiles=ref<File[]>([]),savedId=ref(''),confirmed=ref(false),loading=ref(false),saving=ref(false)
const savedSupplierId=ref(''),savedSupplierName=ref('')
const pinnedSupplier = computed(() => savedSupplierId.value
  ? { id: savedSupplierId.value, code: '', name: savedSupplierName.value }
  : undefined)
watch(()=>props.modelValue,async open=>{if(!open)return;importMessage.value='';importErrors.value=[];loading.value=true;Object.assign(form,empty());files.value=[];pendingFiles.value=[];savedId.value=props.orderId||'';confirmed.value=false;savedSupplierId.value='';savedSupplierName.value=''
 // 采购员这几项和表单一起、在任何请求之前就归位：下面哪一步加载失败，都不能把上一次打开时选的人留在下拉里——
 // 那样一保存，这张单就悄悄交给了上一张单选的那位。
 buyerName.value=auth.employeeName;savedBuyerId.value=String(auth.employeeId||'');buyerId.value=savedBuyerId.value;buyers.value=[]
 try{buyers.value=(await get<{candidates:BuyerCandidate[]}>('/purchase-orders/buyer-candidates',undefined,quietErrors).catch(()=>({candidates:[] as BuyerCandidate[]}))).candidates||[];if(auth.can('product:product:read'))products.value=(await get<{products:typeof products.value}>('/products',{page_size:200,status:'ACTIVE'})).products||[]
 if(props.orderId){const d=await get<{order:any;items:any[]}>(`/purchase-orders/${props.orderId}`);for(const key of Object.keys(empty()) as (keyof ReturnType<typeof empty>)[]){if(key!=='lines')form[key]=d.order[key]||''}form.supplierId=hasId(d.order.supplierId)?String(d.order.supplierId):'';savedSupplierId.value=form.supplierId;savedSupplierName.value=d.order.supplierName||'';buyerName.value=d.order.buyerName||auth.employeeName;savedBuyerId.value=hasId(d.order.buyerId)?String(d.order.buyerId):'';form.lines=d.items.map(l=>({id:l.id,productId:String(l.productId||'0'),productName:l.productName,spec:l.spec,uom:l.uomCode,qty:l.qty,unitPrice:l.unitPrice}));confirmed.value=d.order.status!=='DRAFT';files.value=(await get<{files:typeof files.value}>(`/purchase-orders/${savedId.value}/draft-files`)).files||[]}
 buyerId.value=savedBuyerId.value
 }finally{loading.value=false}})
function chooseProduct(l:Line,value:string){const p=products.value.find(p=>p.id===value);l.productId=p?.id||'0';l.productName=p?.name||value;if(p?.baseUomCode)l.uom=p.baseUomCode}
const totalAmount=computed(()=>form.lines.some(l=>l.unitPrice.trim()===""||!Number.isFinite(Number(l.qty)*Number(l.unitPrice)))?"":form.currency+" "+form.lines.reduce((sum,l)=>sum+Number(l.qty)*Number(l.unitPrice),0).toFixed(2))
function amount(l:Line){return l.unitPrice.trim()===''||!Number.isFinite(Number(l.qty)*Number(l.unitPrice))?uiText('shipping.unfilledTerm'):(Number(l.qty)*Number(l.unitPrice)).toFixed(2)}
function selectFiles(e:Event){const selected=Array.from((e.target as HTMLInputElement).files||[]);if(selected.some(f=>f.size>10*1024*1024)){ElMessage.warning(uiText('workflowText.maximum10MBPerFile'));return}pendingFiles.value=selected}
async function downloadFile(f:{id:string;fileName:string}){const r=await download(`/purchase-orders/${savedId.value}/draft-files/${f.id}/download`);saveBlob(r.blob,r.fileName||f.fileName)}
async function base64(f:File){const bytes=new Uint8Array(await f.arrayBuffer());let text='';for(let i=0;i<bytes.length;i+=8192)text+=String.fromCharCode(...bytes.subarray(i,i+8192));return btoa(text)}
async function downloadTemplate(){
 const XLSX=await import('xlsx')
 const sheet=XLSX.utils.aoa_to_sheet([historicalLineHeaders])
 sheet['!cols']=[{wch:22},{wch:25},{wch:35},{wch:18},{wch:12},{wch:18}]
 const book=XLSX.utils.book_new();XLSX.utils.book_append_sheet(book,sheet,uiText('inquiryWorkspace.list.productDetails'))
 saveBlob(new Blob([XLSX.write(book,{type:'array',bookType:'xlsx'})],{type:'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'}),uiText('workflowText.historicalPurchaseLinesXlsx'))
}
async function importExcel(e:Event){
 const input=e.target as HTMLInputElement,file=input.files?.[0];input.value=''
 if(!file||confirmed.value||saving.value)return
 if(!/\.(xlsx|xls)$/i.test(file.name)||file.size>10*1024*1024){ElMessage.warning(uiText('workflowText.selectAnExcelFileUpTo10'));return}
 importing.value=true;importErrors.value=[];importMessage.value=''
 try{
 const XLSX=await import('xlsx'),book=XLSX.read(await file.arrayBuffer(),{type:'array',sheetRows:502})
 const sheet=book.Sheets[book.SheetNames[0]];if(!sheet)throw new Error(uiText('workflowText.noReadableWorksheets'))
 const result=parseHistoricalLines(XLSX.utils.sheet_to_json<unknown[]>(sheet,{header:1,defval:'',raw:true}))
 const existing=form.lines.filter(l=>l.productName.trim()||l.spec.trim()||l.qty.trim()||l.uom.trim()||l.unitPrice.trim())
 const range=sheet['!fullref']||sheet['!ref']||'A1'
 if(XLSX.utils.decode_range(range).e.r>500||existing.length+result.lines.length>500)throw new Error(uiText('workflowText.limitOf500LinesPerOrderSplit'))
 const added:Line[]=[]
 result.lines.forEach(l=>{
 const matches=products.value.filter(p=>l.productCode?p.code===l.productCode:p.name===l.productName)
 // Only an unambiguous match binds to a product; historical names remain usable.
 const p=matches.length===1?matches[0]:undefined
 added.push({id:'0',productId:p?.id||'0',productName:p?.name||l.productName,spec:l.spec,qty:l.qty,uom:l.uom,unitPrice:l.unitPrice})
 })
 if(added.length)form.lines=[...existing,...added]
 importErrors.value=result.errors
 importMessage.value=uiText('workflowText.importedRowsReviewAndSave', { p0: added.length, p1: result.errors.length ? uiText('workflowText.skipped', { p0: result.errors.length }) : '' })
 }catch(error){ElMessage.error(error instanceof Error?error.message:uiText('workflowText.cannotReadExcelCheckTheFormat'))}finally{importing.value=false}
}
async function save(confirm:boolean){
 if(importing.value)return
 if(!form.originalDate||!form.lines.length||form.lines.some(l=>!l.productName.trim()||!l.uom.trim()||!(Number(l.qty)>0))){ElMessage.warning(uiText('workflowText.enterOriginalOrderDateProductQuantityAnd'));return}
 if(confirm&&!confirmed.value){try{await ElMessageBox.confirm(uiText('workflowText.confirmThisPriorOrderAndMarkIt'),uiText('workflowText.confirmEntry'),{type:'warning'})}catch{return}}
 saving.value=true
 try{
 // Save first so failed uploads can be retried against this same draft.
 const payload=()=>({...form,supplierId:form.supplierId||'0',id:savedId.value||'0',confirm:false})
 let r=await post<{id:string;poNo:string;status:string}>('/purchase-orders/historical',payload());savedId.value=r.id;form.poNo=r.poNo
 while(pendingFiles.value.length){const f=pendingFiles.value[0];await post(`/purchase-orders/${r.id}/draft-files`,{file_name:f.name,content_type:f.type,file_data:await base64(f)});pendingFiles.value.shift()}
 if(confirm&&!confirmed.value)r=await post('/purchase-orders/historical',{...payload(),confirm:true})
 // 最后一步才换采购员：换出去之后，录入人可能就看不到这张单了，前面几步都做不了。
 // 没换成不算保存失败——单子已经存好，说清楚哪一步没成、去哪儿再试。
 let handedTo='',handoverFailed=false
 if(isBuyerChange(buyerId.value,savedBuyerId.value)){try{handedTo=(await put<{buyerName:string}>(`/purchase-orders/${r.id}/buyer`,{buyerId:buyerId.value},quietErrors)).buyerName;savedBuyerId.value=buyerId.value}catch(err){handoverFailed=true;ElMessage.warning({message:t('orderBuyer.assignFailed',{reason:buyerChangeFailure(err,t('orderBuyer.failed'))}),duration:9000})}}
 // 草稿交出去之后，录入人多半就看不到它了：提示里明说「之后由对方继续补录」，免得回头找不到自己的草稿。
 if(!handoverFailed)ElMessage.success(handedTo?t(r.status==='DRAFT'?'orderBuyer.draftAssignedAfterSave':'orderBuyer.assignedAfterSave',{name:handedTo}):(confirm?uiText('workflowText.purchaseOrderSaved'):uiText('emails.draftSaved')))
 emit('saved',r.status);emit('update:modelValue',false)
 }finally{saving.value=false}
}
</script>
<style scoped>
.history-trade-field{grid-column:span 2}
:global(.historical-order-dialog .el-dialog__body){max-height:calc(90vh - 130px);overflow:auto}
.history-form{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:0 14px;margin-top:14px}.history-tools{display:flex;gap:16px;align-items:center;margin:12px 0;font-size:12px;color:#64748b}.history-file{font-size:13px} :deep(.el-table){font-size:13px}@media(max-width:750px){.history-form{grid-template-columns:repeat(2,minmax(0,1fr))}}
/* Compact ledger rows: separators belong to rows, not each input. */
.history-lines :deep(.el-table__cell) { padding: 3px 0; }
.history-lines :deep(.cell) { padding: 0 8px; line-height: 26px; }
.history-lines :deep(td.el-table__cell) { border-bottom: 1px solid #e2e8f0; }
.history-lines :deep(.el-input__wrapper),
.history-lines :deep(.el-select__wrapper) {
  min-height: 26px;
  padding: 0 4px;
  background: transparent;
  border: 0;
  border-radius: 0;
  box-shadow: none !important;
}
.history-lines :deep(.el-input__wrapper:focus-within),
.history-lines :deep(.el-select__wrapper.is-focused) {
  background: #f0f9ff;
  box-shadow: inset 0 -2px 0 #409eff !important;
}
.history-lines :deep(.el-input__inner) { height: 26px; font-size: 13px; }
.history-lines :deep(.el-select__wrapper) { font-size: 13px; }
.history-lines :deep(.el-select) { width: 100%; }
.history-lines :deep(.el-input.is-disabled .el-input__inner),
.history-lines :deep(.el-select__wrapper.is-disabled) { color: #64748b; -webkit-text-fill-color: #64748b; }
</style>
