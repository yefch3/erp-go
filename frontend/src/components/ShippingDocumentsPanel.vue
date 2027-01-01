<template>
  <div class="documents-panel">
    <div class="documents-head">
      <div>
        <strong>{{ $t('workflowText.contractsAndShippingDocuments') }}</strong>
        <span class="hint">{{ $t('workflowText.filesArePrivateAllVersionsAreRetained') }}</span>
      </div>
      <el-button v-if="canUpload" type="primary" @click="openUpload()">{{ $t('workflowText.uploadDocument') }}</el-button>
    </div>

    <el-alert v-if="!canView" type="warning" :closable="false" :title="$t('workflowText.youCannotViewShippingDocuments')" />
    <el-table v-else v-loading="loading" :data="listSort.rows(documents)" @sort-change="listSort.change" :empty-text="$t('workflowText.noShippingDocuments')">
      <el-table-column sortable="custom" prop="category" :label="$t('products.category')" width="150">
        <template #default="{ row }">{{ categoryText(row.category) }}</template>
      </el-table-column>
      <el-table-column sortable="custom" prop="fileName" :label="$t('quality.fileName')" min-width="220" />
      <el-table-column sortable="custom" prop="version" :label="$t('inquiryWorkspace.offer.version')" width="93">
        <template #default="{ row }">v{{ row.version }}</template>
      </el-table-column>
      <el-table-column sortable="custom" prop="fileSize" :label="$t('products.fileSize')" width="90">
        <template #default="{ row }">{{ formatSize(row.fileSize) }}</template>
      </el-table-column>
      <el-table-column sortable="custom" prop="uploadedAt" :label="$t('workflowText.uploadDetails')" width="190">
        <template #default="{ row }">
          <div>{{ row.uploadedByName || '—' }}</div>
          <small class="hint">{{ formatTime(row.uploadedAt) }}</small>
        </template>
      </el-table-column>
      <el-table-column sortable="custom" prop="remark" :label="$t('customerArchive.remark')" min-width="150" show-overflow-tooltip />
      <el-table-column sortable="custom" prop="status" :label="$t('purchaseFulfillment.status')" width="90">
        <template #default="{ row }">
          <el-tooltip v-if="row.status === 'VOIDED'" :content="$t('workflowText.reason', { p0: row.voidReason || '—' })">
            <el-tag type="info">{{ $t('orders.statuses.CANCELLED') }}</el-tag>
          </el-tooltip>
          <el-tag v-else type="success">{{ $t('suppliers.certificateStatus.VALID') }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column :label="$t('dailyPrice.actions')" width="285" fixed="right">
        <template #default="{ row }">
          <el-button v-if="canPreview(row)" link type="primary" @click="access(row, 'preview')">{{ $t('quality.previewFile') }}</el-button>
          <el-button v-if="canDownload" link type="primary" @click="access(row, 'download')">{{ $t('quality.downloadFile') }}</el-button>
          <el-button v-if="canUpload" link type="primary" @click="openUpload(row)">{{ $t('workflowText.uploadNewVersion') }}</el-button>
          <el-button v-if="canInvalidate && row.status === 'ACTIVE'" link type="danger" @click="invalidate(row)">{{ $t('contracts.cancel') }}</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog
      v-model="uploadOpen"
      :title="form.replacesDocumentId ? $t('workflowText.uploadNewDocumentVersion') : $t('workflowText.uploadNewDocument')"
      width="min(560px, 94vw)"
      :close-on-click-modal="!uploading"
      :close-on-press-escape="!uploading"
      :show-close="!uploading"
      destroy-on-close
    >
      <el-form label-width="100px" :disabled="uploading || !!uploadedKey">
		<el-alert v-if="form.replacesDocumentId" type="info" :closable="false" show-icon :title="$t('workflowText.theNewFileBecomesTheNextVersion')" style="margin-bottom:16px" />
        <el-form-item :label="$t('workflowText.fileCategory')" required>
          <el-select v-model="form.category" style="width:100%">
            <el-option v-for="item in categories" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('partyDocuments.chooseFile')" required>
          <input type="file" accept=".pdf,.doc,.docx,.xls,.xlsx,.png,.jpg,.jpeg" :disabled="uploading || !!uploadedKey" @change="selectFile" />
        </el-form-item>
        <el-form-item :label="$t('customerArchive.remark')">
          <el-input v-model="form.remark" type="textarea" :rows="3" maxlength="500" show-word-limit />
        </el-form-item>
      </el-form>
      <el-alert v-if="uploadError" :title="uploadError" type="error" :closable="false" show-icon />
      <template #footer>
        <el-button :disabled="uploading" @click="uploadOpen=false">{{ $t('masterDelete.close') }}</el-button>
        <el-button type="primary" :loading="uploading" @click="upload">
          {{ stage ? uploadStageLabels[stage] : uploadedKey ? $t('workflowText.retryRegistration') : $t('workflowText.upload') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import { uiText } from '../i18n'
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { get, post, quietErrors } from '../api'
import { relayFailureReason, relayTimedOut, uploadViaRelay } from '../lib/storageRelay'
import type { ShippingDocument } from '../shipping'
import { useAuthStore } from '../stores/auth'

const listSort = useTableSort()

const props = defineProps<{ scheduleId: string }>()
const emit = defineEmits<{ changed: [] }>()
const auth = useAuthStore()
const loading = ref(false)
const uploadStageLabels = {
  get presign() { return uiText('workflowText.gettingUploadURL') },
  get transfer() { return uiText('workflowText.transferringFile') },
  get register() { return uiText('workflowText.registeringDocument') },
}
const stage = ref<keyof typeof uploadStageLabels>()
const uploading = computed(() => stage.value !== undefined)
const uploadedKey = ref('')
const uploadError = ref('')
const maxDocumentMB = 50
const registrationTimeoutMS = 60_000
const uploadOpen = ref(false)
const selectedFile = ref<File>()
const documents = ref<ShippingDocument[]>([])
const form = reactive({ category: 'OTHER', remark: '', replacesDocumentId: '' })

const canView = computed(() => auth.can('shipping:document:view'))
const canDownload = computed(() => auth.can('shipping:document:download'))
const canUpload = computed(() => auth.can('shipping:document:upload'))
const canInvalidate = computed(() => auth.can('shipping:document:invalidate'))

const categories = computed(() => [
  ['EXPORT_CONTRACT', uiText('menu.contracts')], ['BOOKING_CONFIRMATION', uiText('workflowText.bookingConfirmation')],
  ['COMMERCIAL_INVOICE', uiText('workflowText.commercialInvoice')], ['PACKING_LIST', uiText('workflowText.packingList')],
  ['CUSTOMS_DOCUMENT', uiText('workflowText.customsDocuments')], ['BILL_OF_LADING_DRAFT', uiText('workflowText.draftBillOfLading')],
  ['BILL_OF_LADING_FINAL', uiText('workflowText.finalBillOfLading')], ['ARRIVAL_NOTICE', uiText('workflowText.arrivalNotice')], ['OTHER', uiText('contracts.fileKinds.OTHER')],
].map(([value, label]) => ({ value, label })))

async function load() {
  if (!canView.value) return
  loading.value = true
  try {
    documents.value = (await get<{ documents: ShippingDocument[] }>(`/shipping/schedules/${props.scheduleId}/documents`)).documents ?? []
  } finally {
    loading.value = false
  }
}

function openUpload(previous?: ShippingDocument) {
  form.category = previous?.category ?? 'OTHER'
  form.remark = ''
  form.replacesDocumentId = previous?.id ?? ''
  selectedFile.value = undefined
  uploadedKey.value = ''
  uploadError.value = ''
  uploadOpen.value = true
}

function selectFile(event: Event) {
  selectedFile.value = (event.target as HTMLInputElement).files?.[0]
  uploadedKey.value = ''
  uploadError.value = ''
}

// These rejections mean the object is missing or was removed during validation.
const rejectedUploadCodes = new Set([
  'SHIPPING_DOCUMENT_NOT_UPLOADED',
  'SHIPPING_DOCUMENT_SIZE_INVALID',
  'SHIPPING_DOCUMENT_TYPE_INVALID',
  'SHIPPING_DOCUMENT_CONTENT_INVALID',
  'SHIPPING_DOCUMENT_CONTENT_UNREADABLE',
])

async function upload() {
  if (uploading.value) return
  const file = selectedFile.value
  if (!file) return ElMessage.warning(uiText('workflowText.selectAFileToUpload'))
  if (file.size <= 0 || file.size > maxDocumentMB * 1024 * 1024) {
    return ElMessage.warning(uiText('workflowText.fileMustBeNonemptyAndNoLarger') + maxDocumentMB + ' MB')
  }

  const endpoint = '/shipping/schedules/' + props.scheduleId + '/documents'
  const { category, remark, replacesDocumentId } = form
  uploadError.value = ''
  try {
    if (!uploadedKey.value) {
      stage.value = 'presign'
      const signed = await post<{ fileKey: string; uploadUrl: string }>(endpoint + '/presign', { fileName: file.name }, quietErrors)
      stage.value = 'transfer'
      await uploadViaRelay(signed.uploadUrl, file)
      uploadedKey.value = signed.fileKey
    }
    stage.value = 'register'
    await post(endpoint, {
      fileKey: uploadedKey.value, fileName: file.name, category, remark,
      ...(replacesDocumentId ? { replacesDocumentId } : {}),
    }, { ...quietErrors, timeout: registrationTimeoutMS })
  } catch (error) {
    const reason = relayTimedOut(error) ? uiText('workflowText.requestTimedOutRetryLater') : relayFailureReason(error) || uiText('workflowText.tryAgainLater')
    if (stage.value === 'presign') {
      uploadError.value = uiText('workflowText.couldNotGetUploadURL') + reason
    } else if (stage.value === 'transfer') {
      uploadError.value = uiText('workflowText.transferFailed') + reason
    } else {
      const code = (error as { code?: string } | null)?.code ?? ''
      if (rejectedUploadCodes.has(code)) uploadedKey.value = ''
      uploadError.value = uploadedKey.value
        ? uiText('workflowText.fileUploadedButRegistrationFailed') + reason
        : uiText('workflowText.documentRegistrationFailed') + reason
    }
    return
  } finally {
    stage.value = undefined
  }

  uploadedKey.value = ''
  ElMessage.success(replacesDocumentId ? uiText('workflowText.newVersionUploadedPreviousVersionRetained') : uiText('workflowText.documentUploaded'))
  uploadOpen.value = false
  await load()
  emit('changed')
}

function canPreview(row: ShippingDocument) {
  return canView.value && ['application/pdf', 'image/png', 'image/jpeg'].includes(row.contentType)
}

async function access(row: ShippingDocument, mode: 'preview' | 'download') {
	// Preview needs a tab reserved during the click or browsers may block it.
	// Downloads use a temporary link and therefore do not leave a blank tab.
	const target = mode === 'preview' ? window.open('about:blank', '_blank') : null
  try {
    const data = await post<{ url: string }>(`/shipping/schedules/${props.scheduleId}/documents/${row.id}/${mode}`)
		if (mode === 'download') {
			const link = document.createElement('a')
			link.href = data.url
			link.style.display = 'none'
			document.body.appendChild(link)
			link.click()
			link.remove()
			return
		}
    if (target) {
      target.opener = null
      target.location.href = data.url
      return
    }
    window.location.href = data.url
  } catch (error) {
    target?.close()
    throw error
  }
}

async function invalidate(row: ShippingDocument) {
  let reason = ''
  try {
    ({ value: reason } = await ElMessageBox.prompt(uiText('workflowText.voidingRetainsAndItsHistoryEnterA', { p0: row.fileName }), uiText('workflowText.voidDocument'), {
      type: 'warning', confirmButtonText: uiText('workflowText.confirmVoid'), inputValidator: value => !!value.trim() || uiText('workflowText.reasonRequired'),
    }))
  } catch (action) {
    if (action === 'cancel' || action === 'close') return
    throw action
  }
  await post(`/shipping/schedules/${props.scheduleId}/documents/${row.id}/invalidate`, { reason })
  ElMessage.success(uiText('workflowText.documentVoidedHistoryRetained'))
  await load()
  emit('changed')
}

function categoryText(value: string) { return categories.value.find(item => item.value === value)?.label ?? value }
function formatTime(value: string) { return value ? new Date(value).toLocaleString() : '—' }
function formatSize(value: string) {
  const size = Number(value)
  return size >= 1024 * 1024 ? `${(size / 1024 / 1024).toFixed(1)} MB` : `${Math.max(1, Math.round(size / 1024))} KB`
}

onMounted(load)
</script>

<style scoped>
.documents-head{display:flex;justify-content:space-between;align-items:center;margin-bottom:16px}.documents-head>div{display:flex;align-items:center;gap:12px}.hint{color:var(--el-text-color-secondary)}
</style>
