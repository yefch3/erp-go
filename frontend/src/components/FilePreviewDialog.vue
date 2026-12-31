<template>
  <el-dialog
    append-to-body
    :model-value="modelValue"
    :title="title || $t('workflowText.documentPreview')"
    width="min(1040px, 88vw)"
    class="file-preview-dialog"
    destroy-on-close
    @update:model-value="emit('update:modelValue', $event)"
  >
    <WordPreview v-if="source && extension === 'docx'" :key="objectUrl" :source="source" />
    <CustomerDocumentPdf v-else-if="objectUrl && source && previewKind === 'pdf'" :key="objectUrl" :source="source" />
    <div v-else-if="objectUrl && previewKind === 'image'" class="file-preview file-preview--image">
      <img :src="objectUrl" :alt="title" />
    </div>
    <video v-else-if="objectUrl && previewKind === 'video'" class="file-preview file-preview--video" :src="objectUrl" controls preload="metadata" :aria-label="title" />
    <iframe
      v-else-if="objectUrl && previewKind === 'frame'"
      class="file-preview file-preview--frame"
      :src="textUrl"
      sandbox=""
      :title="title"
    />
    <el-empty v-else :description="$t('workflowText.previewUnavailableForThisFormatDownloadThe')">
      <el-button v-if="source" type="primary" plain @click="downloadSource">{{ $t('workflowText.downloadDocument') }}</el-button>
    </el-empty>
    <template #footer>
      <el-button v-if="source" @click="downloadSource">{{ $t('quality.downloadFile') }}</el-button>
      <el-button type="primary" @click="emit('update:modelValue', false)">{{ $t('inquiryWorkspace.offer.closeSpecification') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { uiText } from '../i18n'
import { computed, onBeforeUnmount, ref, watch, defineAsyncComponent } from 'vue'
const WordPreview = defineAsyncComponent(() => import('./WordPreview.vue'))
const CustomerDocumentPdf=defineAsyncComponent(()=>import('./CustomerDocumentPdf.vue'))

const props = defineProps<{
  modelValue: boolean
  source: Blob | File | null
  title: string
  contentType?: string
}>()
const emit = defineEmits<{ (event: 'update:modelValue', value: boolean): void }>()

const objectUrl = ref('')
const textUrl = ref('')

function releaseObjectUrl() {
  if (objectUrl.value) URL.revokeObjectURL(objectUrl.value)
  if (textUrl.value) URL.revokeObjectURL(textUrl.value)
  objectUrl.value = ''
  textUrl.value = ''
}

onBeforeUnmount(releaseObjectUrl)

const normalizedType = computed(() => (props.contentType || props.source?.type || '').toLowerCase())
const extension = computed(() => props.title.split('.').pop()?.toLowerCase() || '')
const previewKind = computed<'image' | 'pdf' | 'video' | 'frame' | 'unsupported'>(() => {
  if (normalizedType.value.startsWith('image/') || ['png', 'jpg', 'jpeg', 'gif', 'webp', 'bmp', 'svg'].includes(extension.value)) return 'image'
  if (normalizedType.value === 'application/pdf' || extension.value === 'pdf') return 'pdf'
  if (normalizedType.value.startsWith('video/') || ['mp4', 'webm', 'ogv', 'mov'].includes(extension.value)) return 'video'
  if (normalizedType.value.startsWith('text/') || ['txt', 'csv', 'json', 'xml', 'md'].includes(extension.value)) return 'frame'
  return 'unsupported'
})

watch([() => props.source, previewKind], ([source, kind]) => {
  releaseObjectUrl()
  if (!source) return
  objectUrl.value = URL.createObjectURL(source)
  // Display user-supplied text as text, even if the uploaded bytes are HTML.
  if (kind === 'frame') textUrl.value = URL.createObjectURL(source.slice(0, source.size, 'text/plain;charset=utf-8'))
}, { immediate: true })

function downloadSource() {
  if (!objectUrl.value) return
  const anchor = document.createElement('a')
  anchor.href = objectUrl.value
  anchor.download = props.title || uiText('workflowText.purchaseDetails')
  anchor.click()
}
</script>

<style scoped>
.file-preview { width: 100%; border: 1px solid #dce7ed; border-radius: 8px; background: #f7fafb; }
.file-preview--frame { height: min(70vh, 760px); }
.file-preview--video { display: block; max-height: 68vh; }
.file-preview--image { display: flex; align-items: center; justify-content: center; min-height: 320px; max-height: 70vh; overflow: auto; }
.file-preview--image img { display: block; max-width: 100%; max-height: 68vh; object-fit: contain; }
</style>
