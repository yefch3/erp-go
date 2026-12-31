<template>
  <el-dialog v-model="visible" :title="$t('suppliers.changeMessages.supplierImported')" width="760px" @closed="reset">
    <el-alert :title="$t('workflowText.provideAChineseEnglishOrShortName')" type="info" :closable="false" show-icon />
    <div class="toolbar">
      <el-button @click="downloadTemplate">{{ $t('workflowText.downloadStandardExcelTemplate') }}</el-button>
      <input type="file" accept=".xlsx,.xls" @change="chooseFile" />
    </div>
    <el-table v-if="rows.length" :data="rows.slice(0,8)" max-height="280">
      <el-table-column prop="rowNumber" :label="$t('bankTransactions.rowNo')" width="70" />
      <el-table-column prop="code" :label="$t('suppliers.code')" width="140" />
      <el-table-column :label="$t('suppliers.nameZh')"><template #default="{row}">{{row.nameZh||row.nameEn}}</template></el-table-column>
      <el-table-column prop="contactName" :label="$t('inquiryWorkspace.detail.contact')" />
    </el-table>
    <el-alert v-if="preview" class="result" :type="preview.issues?.length?'error':'success'" :closable="false">
      <template #title>{{ $t('import.rowReady') }} {{preview.readyCount||0}} {{ $t('workflowText.suppliersFailed') }} {{preview.issues?.length||0}} {{ $t('import.line') }}</template>
      <ul v-if="preview.issues?.length"><li v-for="issue in preview.issues" :key="`${issue.rowNumber}-${issue.code}`">{{ $t('workflowText.no') }} {{issue.rowNumber}} {{ $t('workflowText.row') }}{{issue.message}}</li></ul>
    </el-alert>
    <template #footer><el-button @click="visible=false">{{ $t('masterDelete.close') }}</el-button><el-button :disabled="!rows.length" :loading="loading" @click="request(false)">{{ $t('workflowText.validate') }}</el-button><el-button type="primary" :disabled="!preview||!preview.readyCount" :loading="loading" @click="request(true)">{{ $t('suppliers.confirmImport') }} {{preview?.readyCount||0}} {{ $t('workflowText.companies') }}</el-button></template>
  </el-dialog>
</template>
<script setup lang="ts">
import { uiText } from '../i18n'
import{computed,ref}from'vue';import{ElMessage}from'element-plus';import{post}from'../api';import{parseSupplierImportWorkbook}from'../lib/supplierImportWorkbook'
const props=defineProps<{modelValue:boolean}>(),emit=defineEmits<{'update:modelValue':[boolean];imported:[]}>();const visible=computed({get:()=>props.modelValue,set:value=>emit('update:modelValue',value)}),rows=ref<Record<string,unknown>[]>([]),preview=ref<any>(null),loading=ref(false)
function reset(){rows.value=[];preview.value=null}function downloadTemplate(){const a=document.createElement('a');a.href='/templates/supplier-import.xlsx';a.download=uiText('workflowText.supplierImportTemplateXlsx');a.click()}
async function chooseFile(event:Event){const file=(event.target as HTMLInputElement).files?.[0];if(!file)return;try{rows.value=await parseSupplierImportWorkbook(file.name,await file.arrayBuffer());preview.value=null;if(!rows.value.length)throw new Error(uiText('workflowText.noDataToImport'))}catch(error){rows.value=[];preview.value=null;ElMessage.error(error instanceof Error?error.message:uiText('workflowText.couldNotReadExcelFile'))}}
async function request(confirm:boolean){loading.value=true;try{const result=await post<any>('/suppliers/import',{rows:rows.value,confirm});preview.value=result;if(confirm&&result.importedCount>0){const failed=Number(result.issues?.length||0);if(failed){preview.value={...result,readyCount:0};ElMessage.warning(uiText('workflowText.importedSuppliersAndSkippedRowsReviewErrors', { p0: result.importedCount, p1: failed }))}else{ElMessage.success(uiText('workflowText.importedSuppliersWithContacts', { p0: result.importedCount }));visible.value=false}emit('imported')}}finally{loading.value=false}}
</script>
<style scoped>.toolbar{display:flex;align-items:center;gap:16px;margin:18px 0}.result{margin-top:16px}.result ul{margin:8px 0 0;padding-left:20px;max-height:120px;overflow:auto}</style>
