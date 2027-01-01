<template>
  <section v-loading="loading">
    <div v-if="canWrite" class="toolbar">
      <span class="hint">{{ t('supplierDocuments.hint') }}</span>
      <el-button size="small" type="primary" plain @click="open()">{{ t('partyDocuments.uploadFile') }}</el-button>
    </div>
    <el-table :data="listSort.rows(current, { reminderDate: reminderOn })" @sort-change="listSort.change" size="small" class="file-list" :empty-text="t('supplierDocuments.empty')">
      <el-table-column sortable="custom" prop="fileName" :label="t('partyDocuments.file')" min-width="240">
        <template #default="{ row }">
          <el-button v-if="previewable(row)" link type="primary" class="filename" @click="preview(row)">{{ row.fileName }}</el-button>
          <span v-else>{{ row.fileName }}</span>
          <span class="size">{{ formatSize(row.sizeBytes) }}</span>
        </template>
      </el-table-column>
      <el-table-column sortable="custom" prop="reminderDate" :label="t('partyDocuments.reminderDate')" min-width="148">
        <template #default="{ row }">{{ reminderLabel(row) }}</template>
      </el-table-column>
      <el-table-column :label="t('common.actions')" width="128" align="right">
        <template #default="{ row }">
          <el-dropdown trigger="click" @command="(command: string) => action(command, row)">
            <el-button class="more-button" size="small" link type="primary">{{ t('partyDocuments.more') }} <span aria-hidden="true">▼</span></el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="download">{{ t('common.download') }}</el-dropdown-item>
                <el-dropdown-item v-if="canWrite" command="remind">{{ t('partyDocuments.setReminder') }}</el-dropdown-item>
                <el-dropdown-item v-if="canWrite" command="delete" divided>{{ t('common.delete') }}</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
      </el-table-column>
    </el-table>
    <el-dialog v-model="dialog" :title="editing ? t('partyDocuments.setReminder') : t('supplierDocuments.uploadTitle')" width="min(440px,92vw)" append-to-body>
      <el-form label-position="top" size="small">
        <el-form-item v-if="!editing" :label="t('partyDocuments.file')" required>
          <input :key="fileKey" ref="fileInput" type="file" hidden @change="selectFile" />
          <el-button @click="fileInput?.click()">{{ t('partyDocuments.chooseFile') }}</el-button>
          <span v-if="selected" class="chosen-file">{{ selected.name }}</span>
          <span class="hint upload-hint">{{ t('partyDocuments.uploadHint') }}</span>
        </el-form-item>
        <p v-else class="document-name">{{ editing.fileName }}</p>
        <el-form-item :label="t('partyDocuments.reminderOptional')">
          <el-date-picker v-model="reminderDate" type="date" value-format="YYYY-MM-DD" :placeholder="t('supplierDocuments.reminderPlaceholder')" clearable style="width:100%" />
        </el-form-item>
        <p class="hint">{{ t('supplierDocuments.reminderHint') }}</p>
      </el-form>
      <template #footer>
        <el-button @click="dialog = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="save">{{ editing ? t('common.save') : t('partyDocuments.upload') }}</el-button>
      </template>
    </el-dialog>
    <el-dialog v-model="previewOpen" :title="t('partyDocuments.preview')" width="85%" append-to-body destroy-on-close @closed="releasePreview">
      <CustomerDocumentPdf v-if="previewBlob && previewIsPDF" :source="previewBlob" />
      <img v-else-if="previewURL" :src="previewURL" :alt="t('suppliers.documents')" class="image-preview" />
    </el-dialog>
  </section>
</template>
<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import { uiText } from '../i18n'
import { useI18n } from 'vue-i18n'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { del, get, http } from '../api'
import { announceReminderChanged } from '../lib/homeReminders'
import type { CustomerDocument } from '../lib/customerDocuments'
import CustomerDocumentPdf from './CustomerDocumentPdf.vue'

const listSort = useTableSort()

const { t } = useI18n()
const fileInput = ref<HTMLInputElement | null>(null)
const props=defineProps<{supplierId:string;canWrite:boolean}>();const loading=ref(false),saving=ref(false),dialog=ref(false),fileKey=ref(0),docs=ref<CustomerDocument[]>([]),editing=ref<CustomerDocument|null>(null),selected=ref<File|null>(null),reminderDate=ref(''),now=ref(new Date()),previewOpen=ref(false),previewURL=ref(''),previewIsPDF=ref(false),previewBlob=ref<Blob|null>(null);let timer:ReturnType<typeof setInterval>|undefined
const endpoint=computed(()=>`/suppliers/${props.supplierId}/documents`),current=computed(()=>docs.value.filter(d=>d.current));async function load(){loading.value=true;try{docs.value=(await get<{documents:CustomerDocument[]}>(endpoint.value)).documents||[]}finally{loading.value=false}}
function reminderOn(d:CustomerDocument){if(!d.reminderEnabled||!d.expiresOn)return'';const date=new Date(d.expiresOn+'T00:00:00Z');date.setUTCDate(date.getUTCDate()-d.remindDays);return date.toISOString().slice(0,10)}function reminderLabel(d:CustomerDocument){const date=reminderOn(d);return !date?t('customerArchive.notSet'):date<=now.value.toISOString().slice(0,10)?t('partyDocuments.reminderDue', { date }):date}
function open(d?:CustomerDocument){editing.value=d||null;reminderDate.value=d?reminderOn(d):'';selected.value=null;fileKey.value++;dialog.value=true}function selectFile(e:Event){selected.value=(e.target as HTMLInputElement).files?.[0]||null}
async function save(){if(!editing.value&&!selected.value){ElMessage.warning(t('partyDocuments.fileRequired'));return}if(selected.value&&(!selected.value.size||selected.value.size>10*1024*1024)){ElMessage.warning(t('partyDocuments.fileSize'));return}const body=new FormData();body.set('title',selected.value?.name||editing.value?.fileName||uiText('products.files'));body.set('remark',editing.value?.remark||'');body.set('expiresOn',reminderDate.value||'');body.set('remindDays','0');body.set('reminderEnabled',String(Boolean(reminderDate.value)));if(editing.value)body.set('replacesId',editing.value.id);if(selected.value)body.set('file',selected.value);saving.value=true;try{await http.post(endpoint.value,body,{timeout:120000});dialog.value=false;ElMessage.success(t('supplierDocuments.saved'));announceReminderChanged();await load()}finally{saving.value=false}}
async function action(command:string,d:CustomerDocument){if(command==='download'){await download(d);return}if(command==='remind'){open(d);return}if(command!=='delete')return;try{await ElMessageBox.confirm(t('partyDocuments.deleteAttachmentConfirm'),t('partyDocuments.deleteAttachment'),{type:'warning',confirmButtonText:t('common.delete'),cancelButtonText:t('common.cancel')})}catch{return}await del(`${endpoint.value}/${d.id}`);ElMessage.success(t('partyDocuments.attachmentDeleted'));announceReminderChanged();await load()}
function previewable(d:CustomerDocument){return['application/pdf','image/jpeg','image/png','image/gif','image/webp'].includes(d.contentType)}async function blob(d:CustomerDocument){return(await http.get<Blob>(`${endpoint.value}/${d.id}/file`,{responseType:'blob',timeout:120000})).data}async function download(d:CustomerDocument){const b=await blob(d),url=URL.createObjectURL(b),a=document.createElement('a');a.href=url;a.download=d.fileName;a.click();setTimeout(()=>URL.revokeObjectURL(url),1000)}function releasePreview(){if(previewURL.value)URL.revokeObjectURL(previewURL.value);previewURL.value='';previewBlob.value=null}async function preview(d:CustomerDocument){const b=await blob(d);releasePreview();previewURL.value=URL.createObjectURL(b);previewBlob.value=b;previewIsPDF.value=d.contentType==='application/pdf';previewOpen.value=true}function formatSize(v:string){const n=Number(v);return n>=1048576?`${(n/1048576).toFixed(1)} MB`:`${Math.ceil(n/1024)} KB`}
onMounted(()=>{void load();timer=setInterval(()=>now.value=new Date(),60000)});onBeforeUnmount(()=>{clearInterval(timer);releasePreview()})
</script>
<style scoped>
.toolbar { display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 8px; margin-bottom: 6px; }
.hint, .size { color: #526578; font-size: 12px; }
.size { margin-inline-start: 6px; }
.upload-hint { display: block; width: 100%; margin-top: 8px; }
.chosen-file, .document-name { min-width: 0; overflow-wrap: anywhere; }
.chosen-file { margin-inline-start: 8px; }
.more-button span { margin-inline-start: 4px; font-size: 8px; }
.filename { max-width: 100%; height: auto; white-space: normal; text-align: start; }
.file-list :deep(.cell) { overflow-wrap: anywhere; }
.file-list :deep(.el-table__empty-block) { min-height: 34px; }
.file-list :deep(.el-table__empty-text) { line-height: 34px; }
.image-preview { display: block; max-width: 100%; max-height: 70vh; margin: auto; }
</style>
