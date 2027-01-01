<template>
  <el-dialog v-model="visible" :title="$t('workflowText.importCustomers')" width="760px" destroy-on-close @closed="resetDialog">
    <el-alert type="info" :closable="false" show-icon>
      <template #title>{{ $t('workflowText.enterACustomerNameOrShortName') }}</template>
    </el-alert>

    <div class="import-tools">
      <el-upload :auto-upload="false" :show-file-list="false" accept=".xls,.xlsx" :on-change="readFile">
        <el-button type="primary" plain>{{ $t('workflowText.selectExcelFile') }}</el-button>
      </el-upload>
      <el-button text type="primary" @click="downloadTemplate">{{ $t('inquiryTemplates.download') }}</el-button>
      <span class="support-note">{{ $t('workflowText.xlsOrXlsxUpTo5000') }}</span>
    </div>

    <template v-if="workbook">
      <div class="file-summary">
        <strong>{{ fileName }}</strong>
        <span>{{ currentSheet.columns.length }} {{ $t('workflowText.columns') }} {{ currentSheet.totalRows }} {{ $t('workflowText.dataRows') }}</span>
        <el-select v-if="workbook.sheets.length > 1" v-model="sheetIndex" size="small" class="sheet-select" @change="selectSheet">
          <el-option v-for="(sheet, index) in workbook.sheets" :key="`${sheet.name}-${index}`" :label="sheet.name" :value="index" />
        </el-select>
        <span v-else>{{ $t('workflowText.worksheet') }}{{ currentSheet.name }}</span>
      </div>

      <el-alert v-if="mappingProblems.length" class="mapping-warning" type="error" :closable="false" :title="mappingProblems.join('；')" />
      <el-alert v-else class="mapping-warning" type="success" :closable="false" :title="$t('workflowText.validTemplateFieldsWillBeImportedUsing')" />

      <div v-if="rows.length" class="data-preview">
        <strong>{{ $t('workflowText.dataPreview') }} <small>{{ $t('workflowText.first8RowsOf') }} {{ rows.length }} {{ $t('import.line') }}</small></strong>
        <el-table :data="rows.slice(0, 8)" size="small" max-height="220">
          <el-table-column prop="sourceLine" :label="$t('import.line')" width="55" />
          <el-table-column prop="code" :label="$t('customerArchive.code')" width="125" show-overflow-tooltip />
          <el-table-column :label="$t('customerArchive.name')" min-width="180" show-overflow-tooltip><template #default="{ row }">{{ row.name || row.shortName }}</template></el-table-column>
          <el-table-column prop="contactName" :label="$t('inquiryWorkspace.detail.contact')" min-width="120" show-overflow-tooltip />
        </el-table>
      </div>
    </template>

    <div v-if="rows.length" class="batch-options">
      <label>{{ $t('workflowText.existingCustomerDetails') }} <el-select v-model="customerAction" :disabled="checking || saving" @change="invalidatePreview"><el-option :label="$t('workflowText.keepExistingDetails')" value="KEEP" /><el-option :label="$t('workflowText.updateNonemptyFields')" value="UPDATE" /></el-select></label>
      <label>{{ $t('workflowText.duplicateContacts') }} <el-select v-model="contactAction" :disabled="checking || saving" @change="invalidatePreview"><el-option :label="$t('ports.toSkip')" value="SKIP" /><el-option :label="$t('workflowText.updateNonemptyFields')" value="UPDATE" /><el-option :label="$t('workflowText.addAnotherContact')" value="ADD" /></el-select></label>
      <small>{{ $t('workflowText.newCustomersAndContactsWillBeAdded') }}</small>
    </div>

    <div v-if="reviewed" class="preview">
      <div class="preview-head"><strong>{{ $t('workflowText.validationResults') }}</strong><span class="ok">{{ $t('import.rowReady') }} {{ ready }} {{ $t('import.line') }}</span><span class="blocked">{{ $t('ports.errors') }} {{ blocked }} {{ $t('import.line') }}</span></div>
      <el-table v-if="blocked" :data="listSort.rows(errorRows)" @sort-change="listSort.change" max-height="260" size="small">
        <el-table-column sortable="custom" prop="line" :label="$t('import.line')" width="78" />
        <el-table-column sortable="custom" prop="code" :label="$t('customerArchive.code')" width="125" />
        <el-table-column sortable="custom" prop="name" :label="$t('customerArchive.name')" min-width="175" show-overflow-tooltip />
        <el-table-column sortable="custom" prop="reason" :label="$t('workflowText.errorDetails')" min-width="260" show-overflow-tooltip />
      </el-table>
    </div>

    <template #footer>
      <el-button @click="visible = false">{{ $t('masterDelete.close') }}</el-button>
      <el-button :disabled="saving || !rows.length || mappingProblems.length > 0" :loading="checking" @click="preview">{{ $t('workflowText.validateAll') }} {{ rows.length }} {{ $t('import.line') }}</el-button>
      <el-button type="primary" :disabled="checking || !reviewed || !preparedRows.length || ready === 0" :loading="saving" @click="commit">{{ $t('suppliers.confirmImport') }} {{ ready }} {{ $t('import.line') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import { uiText } from '../i18n'
import { computed, ref } from 'vue'
import { ElMessage, type UploadFile } from 'element-plus'
import { get, post, quietErrors } from '../api'
import { type DirectWorkbook } from '../lib/attachmentExcel'
import { parseCustomerImportWorkbook } from '../lib/customerImportWorkbook'
import {
  buildCustomerImportRows,
  fixedCustomerTemplateMapping,
  customerTemplateProblems,
  type CustomerImportEmployee,
} from '../lib/customerImport'
import { applyCustomerImportActions, type ContactImportAction, type CustomerImportAction, type CustomerImportVerdictFlags } from '../lib/customerImportDecisions'

const listSort = useTableSort()

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{ 'update:open': [value: boolean]; imported: [] }>()
const visible = computed({ get: () => props.open, set: value => emit('update:open', value) })
const workbook = ref<DirectWorkbook | null>(null)
const fileName = ref('')
const sheetIndex = ref(0)
const employees = ref<CustomerImportEmployee[]>([])
const verdicts = ref<any[]>([])
const preparedRows = ref<any[]>([])
const customerAction = ref<CustomerImportAction>('KEEP')
const contactAction = ref<ContactImportAction>('SKIP')
const reviewed = ref(false)
const checking = ref(false)
const saving = ref(false)

const currentSheet = computed(() => workbook.value?.sheets[sheetIndex.value] ?? { name: '', columns: [], rows: [], totalRows: 0 })
const mappingProblems = computed(() => customerTemplateProblems(currentSheet.value.columns))
const mapping = computed(() => fixedCustomerTemplateMapping(currentSheet.value.columns))
const rows = computed(() => mappingProblems.value.length ? [] : buildCustomerImportRows(currentSheet.value.rows, mapping.value, employees.value))
const ready = computed(() => verdicts.value.filter(v => v.ok).length)
const blocked = computed(() => verdicts.value.filter(v => !v.ok).length)
const errorRows = computed(() => verdicts.value.filter(v => !v.ok))

function invalidatePreview() {
  verdicts.value = []; preparedRows.value = []; reviewed.value = false
}

function selectSheet() {
  invalidatePreview()
}

async function loadWorkbook(name: string, data: ArrayBuffer) {
  resetDialog()
  if (!employees.value.length) {
    try {
      const response = await get<any>('/employees', { page: 1, page_size: 500, employment_status: 'ACTIVE' }, quietErrors)
      employees.value = response.employees ?? []
    } catch {
      // Users without IAM directory access can still import customers. A
      // populated owner column will fail precheck with a precise message so it
      // is never silently stored as an unrelated extension field.
    }
  }
  const parsed = await parseCustomerImportWorkbook(name, data)
  if (!parsed.sheets.length) throw new Error(uiText('inquiryWorkspace.messages.noReadableSheet'))
  const truncated = parsed.sheets.find(sheet => sheet.totalRows > sheet.rows.length)
  if (truncated) throw new Error(uiText('workflowText.splitSheetIntoBlocksOfUpTo', { p0: truncated.name }))
  workbook.value = parsed
  fileName.value = name
  sheetIndex.value = 0
  selectSheet()
}

async function readFile(file: UploadFile) {
  if (!file.raw) return
  const extension = file.name.slice(file.name.lastIndexOf('.')).toLowerCase()
  if (!['.xls', '.xlsx'].includes(extension)) {
    ElMessage.error(uiText('workflowText.chooseAnXlsOrXlsxFile')); return
  }
  try {
    await loadWorkbook(file.name, await file.raw.arrayBuffer())
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : uiText('workflowText.fileReadFailed'))
  }
}

function downloadTemplate() {
  const link = document.createElement('a'); link.href = '/templates/customer-import.xlsx'; link.download = uiText('workflowText.customerImportTemplateXlsx'); link.click()
}
async function preview() {
  if (!rows.value.length) { ElMessage.warning(uiText('workflowText.uploadAFileOrReadPastedData')); return }
  if (mappingProblems.value.length) { ElMessage.warning(mappingProblems.value[0]); return }
  invalidatePreview()
  checking.value = true
  try {
    // The first dry run discovers existing customers and duplicate contacts.
    // Apply the chosen batch rules only to those rows; applying UPDATE to a new
    // contact would make the backend correctly reject it as an ambiguous match.
    const discovery = await post<any>('/customers/import', { templateMode: true, rows: rows.value, dryRun: true })
    let flags: CustomerImportVerdictFlags[] = discovery.verdicts ?? []
    let result = discovery
    for (let attempt = 0; attempt < 3; attempt++) {
      preparedRows.value = applyCustomerImportActions(rows.value, flags, customerAction.value, contactAction.value)
      result = await post<any>('/customers/import', { templateMode: true, rows: preparedRows.value, dryRun: true })
      const next: CustomerImportVerdictFlags[] = result.verdicts ?? []
      const discoveredMore = next.some((verdict, index) =>
        (verdict.existingCustomer && !flags[index]?.existingCustomer)
        || (verdict.duplicateContact && !flags[index]?.duplicateContact))
      if (!discoveredMore) break
      flags = next.map((verdict, index) => ({
        existingCustomer: Boolean(flags[index]?.existingCustomer || verdict.existingCustomer),
        duplicateContact: Boolean(flags[index]?.duplicateContact || verdict.duplicateContact),
      }))
    }
    verdicts.value = result.verdicts ?? []; reviewed.value = true
  } finally { checking.value = false }
}

async function commit() {
  if (!reviewed.value || !preparedRows.value.length || ready.value === 0) return
  saving.value = true
  try {
    const data = await post<any>('/customers/import', { templateMode: true, rows: preparedRows.value, dryRun: false })
    verdicts.value = data.verdicts ?? verdicts.value
    const failed = Number(data.blocked ?? 0)
    if (failed > 0) { ElMessage.warning(uiText('workflowText.importedRowsSkippedReviewErrors', { p0: data.imported ?? 0, p1: failed })) }
    else { ElMessage.success(uiText('workflowText.processedCustomerAndContactRows', { p0: data.imported ?? 0 })); visible.value = false }
    preparedRows.value = []
    emit('imported')
  } finally { saving.value = false }
}

function resetDialog() {
  workbook.value = null
  fileName.value = ''
  sheetIndex.value = 0
  invalidatePreview()
  customerAction.value = 'KEEP'
  contactAction.value = 'SKIP'
}
</script>

<style scoped>
.import-tools { display:flex; align-items:center; gap:12px; margin:16px 0 12px; }
.support-note { color:var(--el-text-color-secondary); font-size:12px; }
.file-summary { display:flex; align-items:center; gap:16px; padding:12px 14px; border:1px solid var(--el-border-color-lighter); border-radius:8px; background:var(--el-fill-color-light); color:var(--el-text-color-secondary); font-size:13px; }
.file-summary strong { color:var(--el-text-color-primary); }
.sheet-select { width:180px; margin-left:auto; }
.mapping-warning { margin-top:10px; }
.data-preview { margin-top:12px; }
.data-preview strong { display:block; margin-bottom:6px; font-size:13px; }
.data-preview small { margin-left:6px; color:var(--el-text-color-secondary); font-weight:400; }
.batch-options { display:flex; align-items:end; flex-wrap:wrap; gap:10px 14px; margin-top:14px; }
.batch-options label { display:flex; flex-direction:column; gap:5px; min-width:180px; font-size:12px; color:var(--el-text-color-secondary); }
.batch-options small { width:100%; color:var(--el-text-color-secondary); }
.preview { margin-top:16px; border:1px solid var(--el-border-color-lighter); border-radius:10px; overflow:hidden; }
.preview-head { display:flex; gap:18px; padding:12px 16px; background:var(--el-fill-color-light); }
.ok { color:var(--el-color-success); }
.blocked { color:var(--el-color-danger); }
@media(max-width:600px){.import-tools,.file-summary{flex-wrap:wrap}.batch-options label{flex:1;min-width:150px}}
</style>
