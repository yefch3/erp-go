<template>
 <el-dialog v-model="visible" :title="$t('workflowText.importCustomerOrderLines')" width="min(900px,96vw)" append-to-body :close-on-click-modal="false">
  <el-alert :title="$t('workflowText.theFirstRowContainsHeadersProductQuantity')" :closable="false" type="info"/>
  <div class="import-tools"><el-button type="primary" :loading="loading" @click="input?.click()">{{ $t('workflowText.selectExcelFile') }}</el-button><el-button @click="downloadTemplate">{{ $t('inquiryTemplates.download') }}</el-button><input ref="input" type="file" accept=".xlsx,.xls" hidden @change="readFile"/><span>{{fileName||$t('workflowText.xlsxOrXlsUpTo5MB')}}</span></div>
  <el-select v-if="sheets.length>1" v-model="selected" :placeholder="$t('workflowText.selectWorksheet')"><el-option v-for="(s,i) in sheets" :key="i" :value="i" :label="s.name"/></el-select>
  <div v-if="result.errors.length" class="import-errors" role="alert"><strong>{{ $t('workflowText.correctTheExcelFileAndSelectIt') }}</strong><div v-for="e in result.errors.slice(0,30)" :key="e">{{e}}</div><div v-if="result.errors.length>30">{{ $t('workflowText.plus') }} {{result.errors.length-30}} {{ $t('workflowText.errors') }}</div></div>
  <template v-if="result.items.length"><p>{{ $t('workflowText.total') }} {{result.items.length}} {{ $t('workflowText.rowsShowingTheFirst20') }}</p><el-table :data="result.items.slice(0,20)" max-height="320" border><el-table-column prop="productName" :label="$t('workflowText.productName')" min-width="160"/><el-table-column prop="spec" :label="$t('quality.sourceSpec')"/><el-table-column prop="qty" :label="$t('inquiryWorkspace.offer.quantity')"/><el-table-column prop="uomCode" :label="$t('contractRepair.unit')"/><el-table-column prop="unitPrice" :label="$t('sourcingDetail.customerUnitPrice')"/></el-table></template>
  <template #footer><el-button @click="visible=false">{{ $t('masterDelete.close') }}</el-button><el-button type="primary" :disabled="loading||!result.items.length||!!result.errors.length" @click="apply">{{ $t('workflowText.confirmAddition') }} {{result.items.length||''}} {{ $t('workflowText.records') }}</el-button></template>
 </el-dialog>
</template>
<script setup lang="ts">
import { uiText } from '../i18n'
import {computed,ref,watch} from 'vue'
import {ElMessage} from 'element-plus'
import {contractImportHeaders,parseContractRows,type ContractImportLine} from '../lib/contractLineImport'
const props=defineProps<{modelValue:boolean}>();const emit=defineEmits<{'update:modelValue':[boolean];import:[ContractImportLine[]]}>()
const visible=computed({get:()=>props.modelValue,set:v=>emit('update:modelValue',v)})
const input=ref<HTMLInputElement>(),loading=ref(false),fileName=ref(''),selected=ref(0),sheets=ref<{name:string;rows:unknown[][]}[]>([])
const result=computed(()=>sheets.value.length?parseContractRows(sheets.value[selected.value]?.rows||[]):{items:[],errors:[]})
watch(()=>props.modelValue,()=>{sheets.value=[];fileName.value='';selected.value=0;if(input.value)input.value.value=''})
async function readFile(e:Event){
 const f=(e.target as HTMLInputElement).files?.[0];if(!f)return
 sheets.value=[];fileName.value='';loading.value=true
 try{
  if(!/\.(xlsx|xls)$/i.test(f.name))throw new Error(uiText('workflowText.selectAnExcelFile'))
  if(f.size>5*1024*1024)throw new Error(uiText('workflowText.maximumFileSize5MB'))
  const XLSX=await import('xlsx');const book=XLSX.read(await f.arrayBuffer(),{type:'array',sheetRows:1002})
  if(book.SheetNames.length>20)throw new Error(uiText('workflowText.maximum20Worksheets'))
  sheets.value=book.SheetNames.map(name=>{const ws=book.Sheets[name];const range=XLSX.utils.decode_range(ws['!fullref']||ws['!ref']||'A1');if(range.e.r>1000||range.e.c>49)throw new Error(uiText('workflowText.maximum1001RowsIncludingHeadersAnd'));return{name,rows:XLSX.utils.sheet_to_json<unknown[]>(ws,{header:1,range:0,raw:true,defval:'',blankrows:true})}})
  selected.value=0;fileName.value=f.name
 }catch(e){sheets.value=[];ElMessage.error(e instanceof Error?e.message:uiText('workflowText.cannotReadExcelCheckTheFile'))}
 finally{loading.value=false;if(input.value)input.value.value=''}
}
async function downloadTemplate(){try{const XLSX=await import('xlsx');const book=XLSX.utils.book_new();const ws=XLSX.utils.aoa_to_sheet([contractImportHeaders]);ws['!cols']=[{wch:28},{wch:30},{wch:16},{wch:12},{wch:16}];XLSX.utils.book_append_sheet(book,ws,uiText('workflowText.customerOrderLines'));XLSX.writeFile(book,uiText('workflowText.customerOrderTemplateXlsx'))}catch{ElMessage.error(uiText('workflowText.downloadFailedRetry'))}}
function apply(){if(loading.value||result.value.errors.length||!result.value.items.length)return;emit('import',result.value.items.map(v=>({...v})));visible.value=false}
</script>
<style scoped>
.import-tools{display:flex;align-items:center;gap:12px;flex-wrap:wrap;margin:16px 0}.import-tools span{font-size:12px;color:#64748b}.import-errors{margin:16px 0;padding:12px;background:#fef0f0;color:#b42318;line-height:1.8;max-height:220px;overflow:auto}
</style>
