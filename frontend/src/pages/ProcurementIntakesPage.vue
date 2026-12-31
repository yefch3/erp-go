<template>
  <div class="page">
    <header class="page-head">
      <div>
        <div class="eyebrow">{{ t('procurementIntakes.eyebrow') }}</div>
        <h1>{{ t('procurementIntakes.title') }}</h1>
        <p>{{ t('procurementIntakes.subtitle') }}</p>
      </div>
      <div class="head-actions"><el-button v-if="route.query.from" @click="router.back()">{{ $t('workflowText.back') }}</el-button><el-button v-if="canWrite" type="primary" @click="openUpload">{{ t('procurementIntakes.manualUpload') }}</el-button></div>
    </header>

    <section class="panel">
      <div class="filters">
        <el-input v-model="keyword" clearable :placeholder="t('procurementIntakes.search')" @keyup.enter="load" />
        <el-button type="primary" @click="load">{{ t('common.query') }}</el-button>
      </div>
      <el-table v-loading="loading" :data="rows" stripe>
        <el-table-column prop="caseNo" :label="t('procurementIntakes.number')" width="190" />
        <el-table-column :label="t('procurementIntakes.source')" width="145">
          <template #default="{ row }"><el-tag effect="plain" :type="Number(row.sourceMailId) > 0 ? 'success' : 'info'">{{ Number(row.sourceMailId) > 0 ? t('procurementIntakes.mailAuto') : t('procurementIntakes.manual') }}</el-tag></template>
        </el-table-column>
        <el-table-column prop="title" :label="t('procurementIntakes.fileOrSubject')" min-width="220" show-overflow-tooltip />
        <el-table-column prop="customerName" :label="t('procurementIntakes.customer')" min-width="150"><template #default="{ row }">{{ row.customerName || '—' }}</template></el-table-column>
        <el-table-column :label="t('procurementIntakes.lines')" width="90" align="center"><template #default="{ row }">{{ row.lines?.length ?? 0 }}</template></el-table-column>
        <el-table-column prop="createdAt" :label="t('procurementIntakes.receivedAt')" width="185"><template #default="{ row }">{{ formatTime(row.createdAt) }}</template></el-table-column>
        <el-table-column :label="t('common.actions')" width="125" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" @click="openDetail(row)">{{ t('procurementIntakes.review') }}</el-button>
          </template>
        </el-table-column>
        <template #empty>{{ t('procurementIntakes.empty') }}</template>
      </el-table>
      <el-pagination v-model:current-page="page" :page-size="100" :total="total" layout="total, prev, pager, next" @current-change="load" />
    </section>

    <el-dialog v-model="uploadOpen" :title="t('procurementIntakes.uploadTitle')" width="620px" destroy-on-close>
      <el-alert :title="t('procurementIntakes.uploadHint')" type="info" :closable="false" show-icon />
      <el-form label-width="110px" class="upload-form">
        <el-form-item :label="t('procurementIntakes.format')">
          <div class="template-picker">
            <el-select v-model="uploadForm.templateId" filterable :loading="templatesLoading" :placeholder="t('procurementIntakes.templatePlaceholder')">
              <el-option value="" :label="t('procurementIntakes.autoRecognize')" />
              <el-option v-for="item in activeTemplates" :key="item.id" :value="String(item.id)" :label="`${item.name} · v${item.version}${item.isDefault ? ` · ${t('procurementIntakes.defaultTemplate')}` : ''}`" />
            </el-select>
            <el-button :disabled="!uploadForm.templateId" @click="downloadSelectedTemplate">{{ t('procurementIntakes.downloadSelectedTemplate') }}</el-button>
          </div>
          <div class="template-help">{{ uploadFormatHint }}</div>
        </el-form-item>
        <el-form-item :label="t('procurementIntakes.inquiryTitle')"><el-input v-model="uploadForm.title" :placeholder="t('procurementIntakes.titleAuto')" /></el-form-item>
        <el-form-item :label="t('procurementIntakes.customer')" required>
          <el-select v-model="uploadForm.customerId" filterable remote :remote-method="loadUploadCustomers" :loading="customersLoading" :no-data-text="t('procurementIntakes.customerSearchEmpty')" :placeholder="t('procurementIntakes.customerPlaceholder')" style="width:100%" @change="loadUploadContacts">
            <el-option v-for="item in customers" :key="item.id" :value="item.id" :label="customerOptionLabel(item)" />
            <template v-if="customerSearch && auth.can('masterdata:customer:read')" #footer>
              <SupplierNameCheck kind="customer" :name="customerSearch" selecting @choose="chooseExistingCustomer"/>
            </template>
          </el-select>
        </el-form-item>
        <el-form-item :label="t('procurementIntakes.contactOptional')">
          <el-select v-model="uploadForm.contactId" filterable clearable :loading="contactsLoading" :disabled="!uploadForm.customerId" :placeholder="uploadForm.customerId ? t('procurementIntakes.contactPlaceholder') : t('procurementIntakes.selectCustomerFirst')" style="width:100%">
            <el-option
              v-for="item in contacts"
              :key="item.id"
              :value="item.id"
              :label="contactOptionLabel(item)"
            />
          </el-select>
          <div v-if="uploadForm.customerId && !contactsLoading && !contacts.length" class="template-help">{{ t('procurementIntakes.noActiveContacts') }}</div>
        </el-form-item>
        <el-form-item :label="t('procurementIntakes.contactEmail')">
          <el-input :model-value="selectedContact?.email ?? ''" readonly :placeholder="t('procurementIntakes.contactEmailAuto')" />
        </el-form-item>
        <el-form-item :label="t('procurementIntakes.standardFile')" required>
          <input type="file" accept=".xlsx,.csv" @change="pickFile" />
        </el-form-item>
      </el-form>
      <template #footer><el-button @click="uploadOpen = false">{{ t('common.cancel') }}</el-button><el-button type="primary" :loading="saving" @click="upload">{{ t('procurementIntakes.uploadAndReview') }}</el-button></template>
    </el-dialog>

    <el-dialog v-model="detailOpen" :title="detail?.caseNo || t('procurementIntakes.reviewTitle')" width="min(1280px, 94vw)" top="5vh" destroy-on-close>
      <div v-if="detail" class="detail-summary">
        <div><small>{{ t('procurementIntakes.fileOrSubject') }}</small><strong>{{ detail.title }}</strong></div>
        <div><small>{{ t('procurementIntakes.customer') }}</small><strong>{{ detail.customerName || '—' }}</strong></div>
        <div><small>{{ t('procurementIntakes.contact') }}</small><strong>{{ detail.contactName ? `${detail.contactName}${detail.contactEmail ? ` · ${detail.contactEmail}` : ''}` : '—' }}</strong></div>
        <div><small>{{ t('procurementIntakes.source') }}</small><strong>{{ Number(detail.sourceMailId) > 0 ? t('procurementIntakes.mailAuto') : t('procurementIntakes.manual') }}</strong></div>
        <div><small>{{ t('procurementIntakes.boundFormat') }}</small><strong>{{ resolvedTemplate ? `${resolvedTemplate.name} · v${resolvedTemplate.version}` : t('procurementIntakes.historicalFormat') }}</strong></div>
      </div>
      <el-alert :title="t('procurementIntakes.dynamicReviewHint')" type="warning" :closable="false" show-icon class="review-alert" />
      <el-alert v-if="isSalesWithdrawn" type="warning" :closable="false" show-icon class="review-alert" :title="t('sourcing.withdraw.reviewBanner',{reason:detail?.returnReason||'—'})" />
      <div v-if="isReturned" class="resubmit-box">
        <el-alert type="error" :closable="false" show-icon>
          <template #title>{{ $t('workflowText.returnedByProcurement') }}{{ detail?.returnReason || $t('workflowText.addTheRequestedInformation') }}</template>
          <div v-if="detail?.returnFields?.length" class="return-fields">{{ $t('workflowText.requiredDetails') }}{{ detail.returnFields.join('、') }}</div>
        </el-alert>
        <label>
          <span><i>*</i> {{ $t('workflowText.revisionNotes') }}</span>
          <el-input v-model="resubmitReason" type="textarea" :rows="3" maxlength="500" show-word-limit :placeholder="$t('workflowText.describeAdditionsOrCorrectionsForTheNext')" />
        </label>
        <small>{{ $t('workflowText.resubmissionCreatesAVersionWithTheReturn') }}</small>
      </div>
      <div v-if="canWrite" class="review-toolbar">
        <span>{{ t('procurementIntakes.draftHint') }}</span>
        <el-button type="primary" plain @click="openAddLine">+ {{ t('procurementIntakes.addProduct') }}</el-button>
      </div>
      <el-table v-if="detail" :data="detail.lines" border max-height="52vh">
        <el-table-column prop="lineNo" label="#" width="54" />
        <el-table-column v-for="field in displayFields" :key="field.key" :label="field.label" min-width="145">
          <template #header>
            <span class="review-field-label">{{ field.label }}<i v-if="field.required">*</i></span>
          </template>
          <template #default="{ row }">
            <el-input
              :model-value="readTemplateField(row.extracted, field.key)"
              :disabled="row.decision === 'SKIPPED'"
              @update:model-value="(value: string) => writeTemplateField(row.extracted, field.key, String(value ?? ''))"
            />
          </template>
        </el-table-column>
        <el-table-column :label="t('procurementIntakes.completeness')" width="150" fixed="right">
          <template #default="{ row }">
            <el-tag v-if="row.decision === 'SKIPPED'" type="info">{{ t('procurementIntakes.ignored') }}</el-tag>
            <el-tooltip v-else-if="missingFieldLabels(row).length" :content="missingFieldLabels(row).join('、')" placement="top">
              <el-tag type="danger">{{ t('procurementIntakes.missingCount', { count: missingFieldLabels(row).length }) }}</el-tag>
            </el-tooltip>
            <el-tag v-else type="success">{{ t('procurementIntakes.complete') }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" width="105" fixed="right"><template #default="{ row }"><el-button link :type="row.decision === 'SKIPPED' ? 'success' : 'danger'" @click="row.decision = row.decision === 'SKIPPED' ? 'PENDING' : 'SKIPPED'">{{ row.decision === 'SKIPPED' ? t('procurementIntakes.restore') : t('procurementIntakes.ignore') }}</el-button></template></el-table-column>
      </el-table>
      <template #footer>
        <el-button @click="detailOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button v-if="canWrite" :loading="saving" @click="saveDraft">{{ t('procurementIntakes.saveDraft') }}</el-button>
        <el-tooltip v-if="canWrite" :disabled="canSubmitIntake" :content="submitBlockedReason" placement="top">
          <span><el-button type="primary" :loading="saving" :disabled="!canSubmitIntake" @click="confirmIntake">{{ $t('workflowText.submitForSourcing') }}</el-button></span>
        </el-tooltip>
      </template>
    </el-dialog>

    <el-dialog v-model="addLineOpen" :title="t('procurementIntakes.addProductTitle')" width="min(720px, 92vw)" append-to-body destroy-on-close>
      <el-form label-width="115px" class="add-line-form">
        <el-form-item v-for="field in displayFields" :key="field.key" :label="field.label" :required="field.required">
          <el-input :model-value="readTemplateField(addLineForm, field.key)" @update:model-value="(value: unknown) => writeTemplateField(addLineForm, field.key, String(value ?? ''))" />
        </el-form-item>
      </el-form>
      <template #footer><el-button @click="addLineOpen = false">{{ t('common.cancel') }}</el-button><el-button type="primary" :loading="addingLine" @click="addLine">{{ t('procurementIntakes.addAndSave') }}</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { uiText } from '../i18n'
import SupplierNameCheck from "../components/masterdata/SupplierNameCheck.vue"
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { download, get, http, post, put, saveBlob, type Envelope } from '../api'
import { isDialogDismissed } from '../lib/dialogActions'
import { customerOptionLabel } from '../lib/customerDisplay'
import type { InquiryTemplate } from '../lib/inquiryTemplates'
import { useAuthStore } from '../stores/auth'

interface Extracted { product: string; materialStandard: string; grade: string; thickness: string; width: string; quantity: string; quantityUnit: string; delivery: string; port: string; customFields?: Record<string, string> }
interface IntakeLine { id: string; lineNo: number; decision: string; extracted: Extracted }
interface Intake { id: string; caseNo: string; title: string; customerName: string; contactName: string; contactEmail: string; sourceMailId: string; sourceFileName: string; createdAt: string; inquiryTemplateId?: string; handoffStatus?: string; returnReason?: string; returnFields?: string[]; requirementVersionNo?: number; lines?: IntakeLine[] }
interface TemplateField { fieldKey: string; displayName: string; isRequired: boolean; sortOrder: number }
interface CustomerOption { id: string; code: string; name: string; shortName?: string }
interface CustomerContactOption { id: string; name: string; department: string; title: string; email: string; isPrimary: boolean }

const { t } = useI18n()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const canWrite = auth.can('sales:inquiry:write')
const loading = ref(false), saving = ref(false), addingLine = ref(false), templatesLoading = ref(false), customersLoading = ref(false), contactsLoading = ref(false), uploadOpen = ref(false), detailOpen = ref(false), addLineOpen = ref(false)
const rows = ref<Intake[]>([]), detail = ref<Intake | null>(null), keyword = ref(''), page = ref(1), total = ref(0)
const resubmitReason = ref('')
const uploadForm = reactive({ templateId: '', title: '', customerId: '', contactId: '', file: null as File | null })
const templates = ref<InquiryTemplate[]>([])
const customers = ref<CustomerOption[]>([])
let customerSearchRequest = 0
const contacts = ref<CustomerContactOption[]>([])
const resolvedTemplate = ref<InquiryTemplate | null>(null)
const activeTemplates = computed(() => templates.value.filter((item) => item.status === 'ACTIVE'))
const selectedUploadTemplate = computed(() => activeTemplates.value.find((item) => String(item.id) === uploadForm.templateId) ?? null)
const selectedContact = computed(() => contacts.value.find((item) => item.id === uploadForm.contactId) ?? null)
const uploadFormatHint = computed(() => selectedUploadTemplate.value
  ? t('procurementIntakes.selectedFormatHint', { name: selectedUploadTemplate.value.name, version: selectedUploadTemplate.value.version })
  : t('procurementIntakes.autoFormatHint'))
const emptyExtracted = (): Extracted => ({ product: '', materialStandard: '', grade: '', thickness: '', width: '', quantity: '', quantityUnit: '', delivery: '', port: '', customFields: {} })
const addLineForm = reactive<Extracted>(emptyExtracted())
const templateFields = ref<TemplateField[]>([])
const fallbackFields = ['product', 'material_standard', 'grade', 'thickness', 'width', 'quantity', 'quantity_unit', 'delivery', 'port']
const templateProperty: Record<string, string> = { material_standard: 'materialStandard', length_or_form: 'lengthOrForm', surface_requirement: 'surfaceRequirement', coil_weight: 'coilWeight', coil_id: 'coilId', payment_terms: 'paymentTerms', quantity_unit: 'quantityUnit' }
const fallbackLabels: Record<string, string> = { get product() { return uiText('inquiryWorkspace.offer.product') }, get material_standard() { return uiText('procurementIntakes.material') }, get grade() { return uiText('procurementIntakes.grade') }, get thickness() { return uiText('sourcing.reviewFields.thickness') }, get width() { return uiText('sourcing.reviewFields.width') }, get quantity() { return uiText('inquiryWorkspace.offer.quantity') }, get quantity_unit() { return uiText('contractRepair.unit') }, get delivery() { return uiText('inquiryWorkspace.offer.delivery') }, get port() { return uiText('shipping.port') } }
const displayFields = computed(() => templateFields.value.length
  ? templateFields.value.filter((field) => !['unit_price', 'total_price'].includes(field.fieldKey)).sort((a, b) => Number(a.sortOrder) - Number(b.sortOrder)).map((field) => ({ key: field.fieldKey, label: field.displayName, required: field.isRequired }))
  : fallbackFields.map((key) => ({ key, label: fallbackLabels[key] ?? key, required: ['product', 'quantity', 'quantity_unit'].includes(key) })))
const isReturned = computed(() => detail.value?.handoffStatus === 'RETURNED_FOR_SUPPLEMENT')
const isSalesWithdrawn = computed(() => detail.value?.handoffStatus === 'SALES_WITHDRAWN')

function readTemplateField(extracted: Record<string, any>, key: string) {
  if (key.startsWith('custom.')) return extracted.customFields?.[key] ?? ''
  return extracted[templateProperty[key] ?? key] ?? ''
}

function writeTemplateField(extracted: Record<string, any>, key: string, value: string) {
  if (key.startsWith('custom.')) {
    extracted.customFields ??= {}
    if (value === '') delete extracted.customFields[key]; else extracted.customFields[key] = value
    return
  }
  extracted[templateProperty[key] ?? key] = value
}

async function resolveTemplateFields(intake: Intake) {
  templateFields.value = []
  resolvedTemplate.value = null
  if (intake.inquiryTemplateId && Number(intake.inquiryTemplateId) > 0) {
    try {
      const data = await get<{ template: InquiryTemplate & { fields?: TemplateField[] } }>(`/inquiry-templates/${intake.inquiryTemplateId}`)
      resolvedTemplate.value = data.template
      templateFields.value = data.template.fields ?? []
    } catch { /* 历史询盘没有可读取模板时使用兼容字段。 */ }
  }
}

function formatTime(value: string) { return value ? new Date(value).toLocaleString() : '—' }
function pickFile(event: Event) { uploadForm.file = (event.target as HTMLInputElement).files?.[0] ?? null }

function resetUploadForm() {
  customerSearchRequest++
  Object.assign(uploadForm, { templateId: '', title: '', customerId: '', contactId: '', file: null })
  customers.value = []
  contacts.value = []
}

function contactOptionLabel(contact: CustomerContactOption) {
  const role = [contact.department, contact.title].filter(Boolean).join(' / ')
  const primary = contact.isPrimary ? ` · ${t('procurementIntakes.primaryContact')}` : ''
  const email = contact.email || t('procurementIntakes.contactEmailMissing')
  return `${contact.name}${role ? ` · ${role}` : ''} · ${email}${primary}`
}

const customerSearch=ref('')
async function chooseExistingCustomer(row:CustomerOption){
  if (!customers.value.some(item=>item.id===row.id)) customers.value.push(row)
  uploadForm.customerId=row.id
  await loadUploadContacts()
}
async function loadUploadCustomers(keyword = '') {
  customerSearch.value=keyword
  const request = ++customerSearchRequest
  customersLoading.value = true
  try {
    const data = await get<{ customers: CustomerOption[] }>('/sourcing-customer-options', { page_size: 50, keyword: keyword.trim() })
    if (request !== customerSearchRequest) return
    const selected = customers.value.find((item) => item.id === uploadForm.customerId)
    const results = data.customers ?? []
    customers.value = selected && !results.some((item) => item.id === selected.id) ? [selected, ...results] : results
  } finally {
    if (request === customerSearchRequest) customersLoading.value = false
  }
}

async function loadUploadContacts() {
  uploadForm.contactId = ''
  contacts.value = []
  if (!uploadForm.customerId) return
  contactsLoading.value = true
  try {
    const data = await get<{ contacts: CustomerContactOption[] }>(`/sourcing-customer-options/${uploadForm.customerId}/contacts`)
    contacts.value = data.contacts ?? []
  } finally { contactsLoading.value = false }
}

async function loadTemplates() {
  templatesLoading.value = true
  try {
    const data = await get<{ templates: InquiryTemplate[] }>('/inquiry-templates')
    templates.value = data.templates ?? []
    const selectedStillActive = activeTemplates.value.some((item) => String(item.id) === uploadForm.templateId)
    if (!selectedStillActive) uploadForm.templateId = ''
  } finally { templatesLoading.value = false }
}

async function openUpload() {
  resetUploadForm()
  uploadOpen.value = true
  await Promise.all([loadTemplates(), loadUploadCustomers()])
}

async function downloadSelectedTemplate() {
  if (!uploadForm.templateId) return
  const file = await download(`/inquiry-templates/${uploadForm.templateId}/download`)
  saveBlob(file.blob, file.fileName || 'standard-inquiry.csv')
}

async function load() {
  loading.value = true
  try {
    // 读走 /sales-inquiries：同一批处理函数，但挂的是 sales:inquiry:read——
    // 这页由销售录入补充，销售专员没有 procurement:sourcing:read。
    const data = await get<{ sourcingCases: Intake[]; meta: { total: number } }>('/sales-inquiries', { status: 'INTAKE_PENDING', keyword: keyword.value, page: page.value, page_size: 100 })
    rows.value = await Promise.all((data.sourcingCases ?? []).map(async (item) => {
      try { return (await get<{ sourcingCase: Intake }>(`/sales-inquiries/${item.id}`)).sourcingCase } catch { return item }
    })); total.value = Number(data.meta?.total ?? 0)
    const target = String(route.query.intake ?? '')
    if (target) { const found = rows.value.find((item) => String(item.id) === target); if (found) await openDetail(found) }
  } finally { loading.value = false }
}

async function upload() {
  if (!uploadForm.customerId) { ElMessage.warning(t('procurementIntakes.customerRequired')); return }
  if (!uploadForm.file) { ElMessage.warning(t('procurementIntakes.fileRequired')); return }
  const body = new FormData()
  body.append('file', uploadForm.file); if (uploadForm.templateId) body.append('inquiry_template_id', uploadForm.templateId); body.append('title', uploadForm.title); body.append('customer_id', uploadForm.customerId); if (uploadForm.contactId) body.append('contact_id', uploadForm.contactId)
  saving.value = true
  try {
    const response = await http.post<Envelope<{ sourcingCase: Intake }>>('/sourcing-intakes/import', body)
    uploadOpen.value = false; ElMessage.success(t('procurementIntakes.uploaded')); await load(); await openDetail(response.data.data!.sourcingCase)
  } finally { saving.value = false }
}

async function openDetail(row: Intake) {
  const data = await get<{ sourcingCase: Intake }>(`/sales-inquiries/${row.id}`)
  detail.value = data.sourcingCase; resubmitReason.value = ''; detailOpen.value = true
  await resolveTemplateFields(data.sourcingCase)
}

function missingFieldLabels(line: IntakeLine) {
  if (line.decision === 'SKIPPED') return []
  return displayFields.value
    .filter((field) => field.required && !String(readTemplateField(line.extracted, field.key)).trim())
    .map((field) => field.label)
}

const activeReviewLines = computed(() => detail.value?.lines?.filter((line) => line.decision !== 'SKIPPED') ?? [])
const submitMissingDetail = computed(() => activeReviewLines.value
  .filter((line) => missingFieldLabels(line).length > 0)
  .map((line) => `${line.lineNo}（${missingFieldLabels(line).join('、')}）`)
  .join('；'))
const submitBlockedReason = computed(() => {
  if (!activeReviewLines.value.length) return t('procurementIntakes.keepOne')
  if (submitMissingDetail.value) return t('procurementIntakes.dynamicRequiredMissing', { detail: submitMissingDetail.value })
  if (isReturned.value && !resubmitReason.value.trim()) return uiText('workflowText.addRevisionNotesBeforeSendingToProcurement')
  return ''
})
const canSubmitIntake = computed(() => !submitBlockedReason.value)

async function saveLine(line: IntakeLine) {
  // 历史退回单可能仍带着旧的 CONFIRMED；补充阶段先按草稿保存，再由整体提交重新确认。
  const decision = line.decision === 'CONFIRMED' ? 'PENDING' : line.decision
  await put(`/sourcing-cases/${detail.value!.id}/lines/${line.id}`, { extracted: line.extracted, decision, reason: resubmitReason.value.trim() })
  line.decision = decision
}

async function saveDraft() {
  if (!detail.value) return
  if (isReturned.value && !resubmitReason.value.trim()) { ElMessage.warning(uiText('workflowText.addRevisionNotesBeforeSaving')); return }
  saving.value = true
  try {
    for (const line of detail.value.lines ?? []) await saveLine(line)
    const data = await get<{ sourcingCase: Intake }>(`/sales-inquiries/${detail.value.id}`)
    detail.value = data.sourcingCase
    ElMessage.success(t('procurementIntakes.draftSaved'))
  } finally { saving.value = false }
}

function openAddLine() {
  Object.assign(addLineForm, emptyExtracted())
  addLineOpen.value = true
}

async function addLine() {
  if (!detail.value) return
  const missing = displayFields.value.filter((field) => field.required && !String(readTemplateField(addLineForm, field.key)).trim()).map((field) => field.label)
  if (missing.length) {
    ElMessage.warning(`${t('procurementIntakes.newProductRequired')}：${missing.join('、')}`)
    return
  }
  addingLine.value = true
  try {
    const extracted = { ...addLineForm, customFields: { ...(addLineForm.customFields ?? {}) } }
    const data = await post<{ sourcingCase: Intake }>(`/sourcing-cases/${detail.value.id}/lines`, { extracted })
    detail.value = data.sourcingCase
    addLineOpen.value = false
    ElMessage.success(t('procurementIntakes.productAdded'))
  } finally { addingLine.value = false }
}

async function confirmIntake() {
  if (!detail.value) return
  if (isReturned.value && !resubmitReason.value.trim()) { ElMessage.warning(uiText('workflowText.addRevisionNotesBeforeSendingToProcurement')); return }
  const active = detail.value.lines?.filter((line) => line.decision !== 'SKIPPED') ?? []
  if (!active.length) { ElMessage.warning(t('procurementIntakes.keepOne')); return }
  const incomplete = active.filter((line) => missingFieldLabels(line).length > 0)
  if (incomplete.length) {
    const detail = incomplete.map((line) => `${line.lineNo}（${missingFieldLabels(line).join('、')}）`).join('；')
    ElMessage.warning(t('procurementIntakes.dynamicRequiredMissing', { detail }))
    return
  }
  try {
    await ElMessageBox.confirm(uiText('workflowText.confirmRequirementsAreCompleteAndSendTo'), uiText('workflowText.submitForSourcing'), { type: 'warning' })
  } catch (action) {
    // 用户取消或关闭确认框时停留在复核页；真正的异常仍交给上层处理。
    if (isDialogDismissed(action)) return
    throw action
  }
  saving.value = true
  try {
    for (const line of detail.value.lines ?? []) await saveLine(line)
    await post(`/sourcing-cases/${detail.value.id}/confirm-lines`, { sourcingLineIds: active.map((line) => Number(line.id)), reason: resubmitReason.value.trim() })
    ElMessage.success(uiText('workflowText.requirementsSentToProcurement')); detailOpen.value = false; await router.push(`/sales/inquiries/${detail.value.id}`)
  } finally { saving.value = false }
}

onMounted(async () => {
  await load()
  if (route.query.upload === '1' && canWrite) await openUpload()
})
</script>

<style scoped>
.page{padding:28px;background:#f4f7f7;min-height:100%}.page-head{display:flex;justify-content:space-between;align-items:flex-start;margin-bottom:18px}.head-actions{display:flex;gap:10px}.eyebrow{color:#16766b;font-size:12px;font-weight:700;letter-spacing:.12em;text-transform:uppercase}.page-head h1{margin:5px 0 4px;font-size:26px;color:#173042}.page-head p{margin:0;color:#71808b}.panel{background:#fff;border:1px solid #dfe8e6;border-radius:12px;padding:18px}.filters{display:flex;gap:10px;width:460px;margin-bottom:14px}.row-actions{display:flex;align-items:center;gap:8px;white-space:nowrap}.el-pagination{justify-content:flex-end;margin-top:16px}.upload-form{margin-top:20px}.template-picker{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:8px;width:100%}.template-help{width:100%;margin-top:5px;color:#7b8992;font-size:12px;line-height:1.5}.detail-summary{display:grid;grid-template-columns:2fr 1fr 1fr 1.25fr;gap:14px;margin-bottom:14px}.detail-summary>div{display:flex;flex-direction:column;gap:4px;padding:11px 14px;background:#f4f7f7;border-radius:8px}.detail-summary small{color:#7b8992}.review-toolbar{display:flex;justify-content:space-between;align-items:center;gap:12px;margin-bottom:14px;padding:10px 14px;border:1px solid #dce8e5;border-radius:8px;background:#f7fbfa;color:#536873}.review-field-label i{margin-left:3px;color:#e64f4f;font-style:normal}.review-alert{margin-bottom:14px}.resubmit-box{display:grid;gap:12px;margin:0 0 14px;padding:14px;border:1px solid #f1c8c8;border-radius:9px;background:#fffafa}.resubmit-box label{display:grid;grid-template-columns:125px minmax(0,1fr);align-items:start;gap:12px;color:#455b68}.resubmit-box label span{padding-top:8px;font-weight:600}.resubmit-box label i{color:#e64f4f;font-style:normal}.resubmit-box small{padding-left:137px;color:#7b8992}.return-fields{margin-top:5px;font-weight:400}.stack-input{margin-top:6px}.qty{display:grid;grid-template-columns:1fr 70px;gap:6px}.pair-input{display:grid;grid-template-columns:1fr 1fr;gap:8px;width:100%}.custom-fields{display:grid;gap:8px}.custom-fields label{display:grid;gap:3px}.custom-fields small{color:#71808b}@media(max-width:1050px){.detail-summary{grid-template-columns:1fr 1fr}}@media(max-width:850px){.filters{width:100%}.template-picker{grid-template-columns:1fr}.detail-summary{grid-template-columns:1fr}.page-head{gap:14px;flex-direction:column}.head-actions{flex-wrap:wrap}.review-toolbar{align-items:flex-start;flex-direction:column}.resubmit-box label{grid-template-columns:1fr}.resubmit-box small{padding-left:0}.pair-input{grid-template-columns:1fr}}
</style>
