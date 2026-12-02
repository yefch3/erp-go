<template>
  <div class="toolbar">
    <strong>{{ t('suppliers.contacts') }}</strong><small>{{ rows.length }}</small>
    <template v-if="canWrite">
      <el-button size="small" @click="open()">{{ t('suppliers.addContact') }}</el-button>
      <el-button size="small" :disabled="!selected" @click="open(selected)">{{ t('suppliers.editContact') }}</el-button>
      <el-button size="small" type="danger" plain :disabled="!selected || busy" @click="remove">{{ t(draft ? 'suppliers.removeEntry' : 'common.deactivate') }}</el-button>
    </template>
  </div>
  <el-table :data="rows" row-key="id" border size="small" :empty-text="t('suppliers.noRecords')" @row-click="select">
    <el-table-column v-if="canWrite" :label="t('suppliers.selectContact')" width="62">
      <template #default="{ row }"><input v-model="selectedId" type="radio" :value="row.id" :disabled="row.saved" :aria-label="row.name" /></template>
    </el-table-column>
    <el-table-column v-for="field in fields" :key="field.key" :label="t('suppliers.' + field.label)" :min-width="field.width" align="left">
      <template #default="{ row }">{{ field.key === 'isPrimary' ? (row.isPrimary ? t('suppliers.primary') : '—') : row[field.key] || '—' }}</template>
    </el-table-column>
  </el-table>
  <el-dialog v-model="visible" append-to-body class="supplier-contact-dialog" width="min(680px,94vw)" :close-on-click-modal="false" :before-close="close" :title="t(editing ? 'suppliers.editContact' : 'suppliers.addContact')">
    <el-form size="small" label-position="left" label-width="80px" class="contact-form" :disabled="busy" @submit.prevent="submit">
      <el-form-item v-for="field in fields" :key="field.key" :label="t('suppliers.' + field.label)" :required="field.key === 'name'">
        <el-switch v-if="field.key === 'isPrimary'" v-model="form.isPrimary" />
        <el-input v-else v-model="form[field.key]" :type="field.key === 'remark' ? 'textarea' : 'text'" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button :disabled="busy" @click="visible = false">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="busy" @click="submit">{{ t('common.save') }}</el-button>
    </template>
  </el-dialog>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { supplierContact, type SupplierContact, type SupplierContactRow } from '../lib/supplierProfile'
const props = defineProps<{
  rows: SupplierContactRow[]; canWrite: boolean; draft?: boolean
  saveRow: (id: string | undefined, value: SupplierContact) => Promise<void> | void
  removeRow: (id: string) => Promise<void> | void
}>()
const { t } = useI18n()
const fields = [
  { key: 'name', label: 'name', width: 115 }, { key: 'phone', label: 'phone', width: 130 },
  { key: 'email', label: 'email', width: 185 }, { key: 'department', label: 'department', width: 96 },
  { key: 'title', label: 'titleField', width: 96 }, { key: 'isPrimary', label: 'primary', width: 76 },
  { key: 'remark', label: 'remark', width: 160 },
] as const
const selectedId = ref('')
const selected = computed(() => props.rows.find(row => row.id === selectedId.value && !row.saved))
const visible = ref(false), busy = ref(false)
const editing = ref<string>()
const form = ref(supplierContact())
function select(row: SupplierContactRow) { if (props.canWrite && !row.saved) selectedId.value = row.id }
function open(row?: SupplierContactRow) {
  editing.value = row?.id
  const value = supplierContact(!!props.draft && !props.rows.length)
  if (row) {
    for (const { key } of fields) {
      if (key === 'isPrimary') value.isPrimary = !!row.isPrimary
      else value[key] = row[key] || ''
    }
  }
  form.value = value
  visible.value = true
}
function close(done: () => void) { if (!busy.value) done() }
async function submit() {
  if (!props.canWrite || busy.value) return
  if (!form.value.name.trim()) { ElMessage.warning(t('suppliers.contactRequired')); return }
  busy.value = true
  try { await props.saveRow(editing.value, { ...form.value }); visible.value = false }
  finally { busy.value = false }
}
async function remove() {
  const row = selected.value
  if (!row || !props.canWrite || busy.value) return
  busy.value = true
  try {
    try { await ElMessageBox.confirm(t('suppliers.confirmDeactivate')) } catch { return }
    await props.removeRow(row.id)
    selectedId.value = ''
  } finally { busy.value = false }
}
</script>
<style scoped>
.toolbar { display:flex; align-items:center; flex-wrap:wrap; gap:8px; margin-bottom:6px; }
.toolbar small { color:var(--el-text-color-secondary); }
.toolbar .el-button { margin:0; }
.contact-form { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(240px,100%),1fr)); gap:0 14px; }
.contact-form :deep(.el-form-item__label) { justify-content:flex-start; }
:global(.supplier-contact-dialog.el-dialog) { resize:both; overflow:auto; max-height:90vh; max-width:96vw; min-width:min(320px,94vw); }
</style>
