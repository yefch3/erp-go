<template>
  <section v-loading="loading" class="documents">
    <div v-if="canWrite" class="toolbar">
      <el-button size="small" type="primary" plain @click="open()">{{ t('customerArchive.attach') }}</el-button>
    </div>
    <el-table v-if="current.length" :data="listSort.rows(current, { reminderDate: reminderOn })" @sort-change="listSort.change" size="small" :empty-text="t('customerArchive.noAttachments')" class="file-list">
      <el-table-column sortable="custom" prop="fileName" :label="t('partyDocuments.file')" min-width="220">
        <template #default="{row}">
          <el-button v-if="previewable(row)" size="small" link type="primary" class="filename" @click="preview(row)">{{ row.fileName }}</el-button>
          <span v-else>{{ row.fileName }}</span>
          <span class="size">{{ formatSize(row.sizeBytes) }}</span>
        </template>
      </el-table-column>
      <el-table-column sortable="custom" prop="reminderDate" :label="t('partyDocuments.reminderDate')" min-width="154">
        <template #default="{row}">{{ reminderLabel(row) }}</template>
      </el-table-column>
      <el-table-column :label="t('common.actions')" width="128" align="right">
        <template #default="{row}">
          <el-dropdown trigger="click" @command="(command: string) => handleAction(command, row)">
            <el-button size="small" link type="primary">{{ t('partyDocuments.more') }} <span class="dropdown-arrow">▼</span></el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="download">{{ t('common.download') }}</el-dropdown-item>
                <el-dropdown-item v-if="canWrite" command="remind">{{ t('partyDocuments.setReminder') }}</el-dropdown-item>
                <el-dropdown-item command="delete" divided>{{ t('common.delete') }}</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
      </el-table-column>
    </el-table>
    <el-dialog v-model="dialog" :title="editing ? t('partyDocuments.setReminder') : t('partyDocuments.uploadFile')" width="min(440px, 92vw)" :close-on-click-modal="!saving" :before-close="closeDialog">
      <el-form label-position="top" size="small" @submit.prevent="save">
        <el-form-item v-if="!editing" :label="t('partyDocuments.file')" required>
          <input :key="fileKey" ref="fileInput" type="file" hidden @change="selectFile" />
          <el-button @click="fileInput?.click()">{{ t('partyDocuments.chooseFile') }}</el-button>
          <span v-if="selected" class="selected-name chosen-file">{{ selected.name }}</span>
          <span class="hint upload-hint">{{ t('partyDocuments.uploadHint') }}</span>
        </el-form-item>
        <p v-else class="selected-name">{{ editing.fileName }}</p>
        <el-form-item :label="t('partyDocuments.reminderOptional')">
          <el-date-picker v-model="reminderDate" type="date" value-format="YYYY-MM-DD" :placeholder="t('customerArchive.reminderPlaceholder')" clearable style="width:100%" />
        </el-form-item>
        <p class="hint">{{ t('customerArchive.reminderHint') }}</p>
      </el-form>
      <template #footer>
        <el-button :disabled="saving" @click="dialog=false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="save">{{ editing ? t('common.save') : t('partyDocuments.upload') }}</el-button>
      </template>
    </el-dialog>
    <el-dialog v-model="previewOpen" :title="t('partyDocuments.preview')" width="85%" destroy-on-close @closed="releasePreview">
      <CustomerDocumentPdf v-if="previewBlob && previewIsPDF" :source="previewBlob" />
      <img v-else-if="previewURL" :src="previewURL" :alt="t('customerArchive.attachments')" class="image-preview" />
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
import CustomerDocumentPdf from './CustomerDocumentPdf.vue'
import { announceReminderChanged } from '../lib/homeReminders'
import { type CustomerDocument } from '../lib/customerDocuments'
const listSort = useTableSort()

const { t } = useI18n()
const props=defineProps<{customerId:string;canWrite:boolean}>()
const loading=ref(false),saving=ref(false),dialog=ref(false),fileKey=ref(0)
const docs=ref<CustomerDocument[]>([]),editing=ref<CustomerDocument|null>(null),selected=ref<File|null>(null)
const fileInput=ref<HTMLInputElement|null>(null)
const reminderDate=ref('')
const now=ref(new Date()), current=computed(()=>docs.value.filter(d=>d.current))
let timer:ReturnType<typeof setInterval>|undefined
const previewOpen=ref(false),previewURL=ref(''),previewIsPDF=ref(false),previewBlob=ref<Blob|null>(null)
const endpoint=computed(()=>`/customers/${props.customerId}/documents`)
async function load(){loading.value=true;try{docs.value=(await get<{documents:CustomerDocument[]}>(endpoint.value)).documents||[]}finally{loading.value=false}}
function reminderOn(doc:CustomerDocument){
 if(!doc.reminderEnabled||!doc.expiresOn)return ''
 const date=new Date(doc.expiresOn+'T00:00:00Z');date.setUTCDate(date.getUTCDate()-doc.remindDays)
 return date.toISOString().slice(0,10)
}
function reminderLabel(doc:CustomerDocument){
 const date=reminderOn(doc);if(!date)return t('customerArchive.notSet')
 return date<=now.value.toISOString().slice(0,10)?t('partyDocuments.reminderDue', { date }):date
}
function open(doc?:CustomerDocument){
 editing.value=doc||null;reminderDate.value=doc?reminderOn(doc):'';selected.value=null;fileKey.value++;dialog.value=true
}
function selectFile(event:Event){selected.value=(event.target as HTMLInputElement).files?.[0]||null}
function closeDialog(done:()=>void){if(!saving.value)done()}
async function save(){
 if(saving.value)return
 if(!editing.value&&!selected.value){ElMessage.warning(t('partyDocuments.fileRequired'));return}
 if(selected.value&&(!selected.value.size||selected.value.size>10*1024*1024)){ElMessage.warning(t('partyDocuments.fileSize'));return}
 const body=new FormData()
 body.set('title',selected.value?.name||editing.value?.fileName||uiText('products.files'))
 body.set('remark',editing.value?.remark||'')
 body.set('expiresOn',reminderDate.value||'')
 body.set('remindDays','0')
 body.set('reminderEnabled',String(Boolean(reminderDate.value)))
 if(editing.value)body.set('replacesId',editing.value.id)
 if(selected.value)body.set('file',selected.value)

 saving.value=true;try{await http.post(endpoint.value,body,{timeout:120000});dialog.value=false;ElMessage.success(t('partyDocuments.attachmentSaved'));announceReminderChanged();await load()}finally{saving.value=false}
}
async function handleAction(command:string, doc:CustomerDocument){
 if(command==='download'){await download(doc);return}
 if(command==='remind'){open(doc);return}
 if(command!=='delete')return
 try{await ElMessageBox.confirm(t('partyDocuments.deleteAttachmentConfirm'),t('partyDocuments.deleteAttachment'),{type:'warning',confirmButtonText:t('common.delete'),cancelButtonText:t('common.cancel')})}catch{return}
 await del(`${endpoint.value}/${doc.id}`)
 ElMessage.success(t('partyDocuments.attachmentDeleted'));announceReminderChanged();await load()
}
function previewable(doc:CustomerDocument){return ['application/pdf','image/jpeg','image/png','image/gif','image/webp'].includes(doc.contentType)}
async function fileBlob(doc:CustomerDocument){return (await http.get<Blob>(`${endpoint.value}/${doc.id}/file`,{responseType:'blob',timeout:120000})).data}
async function download(doc:CustomerDocument){const blob=await fileBlob(doc);const url=URL.createObjectURL(blob);const a=document.createElement('a');a.href=url;a.download=doc.fileName;a.click();setTimeout(()=>URL.revokeObjectURL(url),1000)}
function releasePreview(){if(previewURL.value)URL.revokeObjectURL(previewURL.value);previewURL.value='';previewBlob.value=null}
async function preview(doc:CustomerDocument){const blob=await fileBlob(doc);releasePreview();previewURL.value=URL.createObjectURL(blob);previewBlob.value=blob;previewIsPDF.value=doc.contentType==='application/pdf';previewOpen.value=true}
function formatSize(size:string){const n=Number(size);return n>=1048576?`${(n/1048576).toFixed(1)} MB`:`${Math.ceil(n/1024)} KB`}
onMounted(()=>{void load();timer=setInterval(()=>{now.value=new Date()},60000)})
onBeforeUnmount(()=>{clearInterval(timer);releasePreview()})
</script>
<style scoped>
.dropdown-arrow { margin-left: 5px; font-size: 10px; }
.documents { padding: 0; font-size: 13px; }
.file-list :deep(.el-table__empty-block) { min-height: 34px; }
.file-list :deep(.el-table__empty-text) { line-height: 34px; }
.file-list :deep(.cell) { overflow-wrap: anywhere; }
.toolbar { display: flex; justify-content: space-between; align-items: center; gap: 8px; margin-bottom: 6px; flex-wrap: wrap; }
.hint, .size { color: #526578; font-size: 12px; }
.size { margin-left: 6px; white-space: nowrap; }
.filename { max-width: 100%; white-space: normal; text-align: left; height: auto; }
.upload-hint { display: block; width: 100%; margin-top: 8px; }
.selected-name { overflow-wrap: anywhere; }
.chosen-file { min-width: 0; margin-inline-start: 8px; }
.image-preview { display: block; max-width: 100%; max-height: 70vh; margin: auto; }
</style>
