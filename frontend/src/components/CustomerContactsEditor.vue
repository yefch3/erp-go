<template>
        <div class="contact-toolbar">
          <strong>{{ t('customerArchive.contacts') }}</strong><small>{{ t('customerArchive.contactCount', { count: contacts.length }) }}</small>
          <template v-if="canWrite">
            <el-button size="small" @click="openContact()">{{ t('customerArchive.addContact') }}</el-button>
            <el-button size="small" :disabled="!selectedContact" @click="openContact(selectedContact)">{{ t('customerArchive.editContact') }}</el-button>
            <el-button size="small" type="danger" plain :disabled="!selectedContact || deletingContact" @click="removeContact(selectedContact)">{{ t('customerArchive.deleteContact') }}</el-button>
          </template>
        </div>
        <div class="contact-scroll" tabindex="0" :aria-label="t('customerArchive.contacts')">
          <table class="contact-table" :style="{ width: tableWidth + 'px' }">
            <colgroup><col v-for="column in contactColumns" :key="column" :style="{width: columnWidth(column) + 'px'}" /></colgroup>
            <thead><tr>
              <th v-for="column in contactColumns" :key="column" scope="col">{{ columnLabel(column) }}
                <span class="column-grip" role="separator" tabindex="0" aria-orientation="vertical" :aria-label="t('customerArchive.resizeColumn', { column: columnLabel(column) })" :aria-valuenow="columnWidth(column)"
                  @pointerdown="beginColumnResize($event, column)" @pointermove="resizeColumn" @lostpointercapture="resizing = null"
                  @keydown.left.prevent="setColumnWidth(column, columnWidth(column) - 8)" @keydown.right.prevent="setColumnWidth(column, columnWidth(column) + 8)" />
              </th>
            </tr></thead>
            <tbody>
              <tr v-for="item in contacts" :key="item.id">
                <td v-if="canWrite"><input v-model="selectedContactId" type="radio" name="archive-contact" :value="item.id" :disabled="item.status !== 'ACTIVE' || item.saved" :aria-label="t('customerArchive.selectContact', { name: item.name })" /></td>
                <td class="contact-name">{{ item.name || '—' }}<small v-if="item.status !== 'ACTIVE'">{{ t('customerArchive.INACTIVE') }}</small></td>
                <td>{{ item.phone || '—' }}</td><td>{{ item.mobile || '—' }}</td>
                <td class="contact-email">{{ item.email || '—' }}<small v-for="email in item.additionalEmails || []" :key="email">{{ t('customerArchive.additionalEmailValue', { email }) }}</small></td>
                <td v-for="channel in beforePrimary" :key="channel">{{ contactChannels.get(item)?.[channel] || '—' }}</td>
                <td>{{ item.isPrimary ? t('customerArchive.yes') : '—' }}</td>
                <td v-for="channel in afterPrimary" :key="channel">{{ contactChannels.get(item)?.[channel] || '—' }}</td>
                <td>{{ contactChannels.get(item)?.other || '—' }}</td>
                <td>{{ item.department || '—' }}</td><td>{{ item.title || '—' }}</td>
                <td>{{ emailPermissionLabel(item.emailPermission) }}</td>
                <td>{{ item.emailCategories?.length ? item.emailCategories.map(emailCategoryLabel).join('、') : (!item.emailPermission || item.emailPermission === 'ALLOWED' ? t('customerArchive.allEmailCategories') : '—') }}</td>
                <td v-if="showContactLanguage">{{ item.language || '—' }}</td><td v-if="showContactRemark">{{ item.remark || '—' }}</td>

              </tr>
              <tr v-if="!contacts.length"><td :colspan="contactColumns.length" class="empty-state">{{ t('customerArchive.noContacts') }}</td></tr>
            </tbody>
          </table>
        </div>
    <el-dialog
      v-model="contactOpen"
      append-to-body
      top="5vh"
      :title="t(contactEditing ? 'customerArchive.editContact' : 'customerArchive.addContact')"
      class="customer-contact-dialog" width="min(800px, 94vw)"
    >
      <el-form :model="contactForm" :label-position="locale === 'zh' ? 'left' : 'top'" :label-width="locale === 'zh' ? '90px' : undefined" class="two-col-form">
        <el-form-item :label="t('customerArchive.contactName')"><el-input v-model="contactForm.name" :placeholder="t('customerArchive.contactRequired')" /></el-form-item>
        <el-form-item :label="t('customerArchive.phone')"><el-input v-model="contactForm.phone" /></el-form-item>
        <el-form-item :label="t('customerArchive.mobile')"><el-input v-model="contactForm.mobile" /></el-form-item>
        <el-form-item :label="t('customerArchive.email')"><el-input v-model="contactForm.email" /></el-form-item>
        <el-form-item v-if="contactEditing && contactForm.additionalEmails?.length" :label="t('customerArchive.additionalEmail')" class="full-row">{{ contactForm.additionalEmails.join('、') }}</el-form-item>
        <el-form-item v-for="channel in beforePrimary" :key="channel" :label="columnLabel(channel)"><el-input v-model="channelDraft[channel]" /></el-form-item>
        <el-form-item :label="t('customerArchive.primaryContact')"><el-switch v-model="contactForm.isPrimary" /></el-form-item>
        <el-form-item v-for="channel in afterPrimary" :key="channel" :label="columnLabel(channel)"><el-input v-model="channelDraft[channel]" /></el-form-item>
        <el-form-item :label="t('customerArchive.messaging')"><el-input v-model="channelDraft.other" /></el-form-item>
        <el-form-item :label="t('customerArchive.department')"><el-input v-model="contactForm.department" /></el-form-item>
        <el-form-item :label="t('customerArchive.jobTitle')"><el-input v-model="contactForm.title" /></el-form-item>
        <el-form-item :label="t('customerArchive.emailPermission')"><el-select v-model="contactForm.emailPermission">
          <el-option :label="t('customerArchive.ALLOWED')" value="ALLOWED" /><el-option :label="t('customerArchive.OPTED_OUT')" value="OPTED_OUT" /><el-option :label="t('customerArchive.INVALID')" value="INVALID" />
        </el-select></el-form-item>
        <el-form-item :label="t('customerArchive.emailCategories')" class="full-row"
          ><el-select
            v-model="contactForm.emailCategories"
            multiple
            clearable
            :placeholder="t('customerArchive.emailCategoriesHint')"
            ><el-option :label="t('customerArchive.BUSINESS')" value="BUSINESS" /><el-option
              :label="t('customerArchive.QUOTATION')"
              value="QUOTATION" /><el-option
              :label="t('customerArchive.SHIPPING')"
              value="SHIPPING" /><el-option
              :label="t('customerArchive.MARKETING')"
              value="MARKETING" /></el-select
        ></el-form-item>
        <el-form-item :label="t('customerArchive.language')"><el-select v-model="contactForm.language" clearable filterable allow-create default-first-option :placeholder="t('customerArchive.select')">
          <el-option :label="t('customerArchive.chinese')" value="zh-CN" /><el-option :label="t('customerArchive.english')" value="en" /><el-option :label="t('customerArchive.spanish')" value="es" />
        </el-select></el-form-item>
        <el-form-item :label="t('customerArchive.remark')" class="full-row"
          ><el-input v-model="contactForm.remark" type="textarea"
        /></el-form-item> </el-form
      ><template #footer
        ><el-button @click="contactOpen = false">{{ t('common.cancel') }}</el-button
        ><el-button type="primary" :loading="saving" @click="saveContact"
          >{{ t('common.save') }}</el-button
        ></template
      >
    </el-dialog>
</template>
<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { computed, reactive, ref, toRefs } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { customerContactInput, validateCustomerContact } from '../lib/customerForms'

const { t, locale } = useI18n()
const props = defineProps<{
  contacts: any[]
  canWrite: boolean
  draft?: boolean
  saveRow: (id: string | null, contact: ReturnType<typeof customerContactInput>) => Promise<void> | void
  deleteRow: (id: string) => Promise<void> | void
}>()
const { contacts, canWrite } = toRefs(props)
const saving = ref(false)
const contactOpen = ref(false)
const contactEditing = ref<string | null>(null)
const contactForm = reactive<any>({})
const selectedContactId = ref<string | null>(null);
const selectedContact = computed(() => contacts.value.find(contact => contact.id === selectedContactId.value && contact.status === "ACTIVE" && !contact.saved));
const beforePrimary = ["QQ", "Skype", "旺旺"];
const afterPrimary = ["微信", "Twitter", "LinkedIn", "Facebook", "WhatsApp"];
const contactChannels = computed(() => new Map(contacts.value.map(contact => {
  const values: Record<string, string> = {};
  for (const part of String(contact.instantMessaging || "").split(/[;；\n]+/).map(text => text.trim()).filter(Boolean)) {
    const match = part.match(/^(QQ|Skype|旺旺|微信|WeChat|Twitter|LinkedIn|Facebook|WhatsApp)\s*[:：]\s*(.+)$/i);
    const channel = match && [...beforePrimary, ...afterPrimary].find(name =>
      name.toLowerCase() === match[1].toLowerCase() || (name === "微信" && /^wechat$/i.test(match[1])));
    const key = channel || "other";
    values[key] = [values[key], channel && match ? match[2] : part].filter(Boolean).join("；");
  }
  return [contact, values] as const;
})));
const showContactLanguage = computed(() => contacts.value.some(contact => contact.language));
const showContactRemark = computed(() => contacts.value.some(contact => contact.remark));
const channelKeys = [...beforePrimary, ...afterPrimary, "other"];
const channelDraft = reactive<Record<string, string>>({});
const originalChannels = ref<Record<string, string>>({});
const contactColumns = computed(() => [
  ...(canWrite.value ? ["selectColumn"] : []), "contactName", "phone", "mobile", "email", ...beforePrimary, "primaryContact", ...afterPrimary,
  "messaging", "department", "jobTitle", "emailPermission", "emailCategories", ...(showContactLanguage.value ? ["language"] : []),
  ...(showContactRemark.value ? ["remark"] : []),
]);
function columnLabel(column: string) {
  if (column === '旺旺') return t('customerArchive.wangwang');
  if (column === '微信') return t('customerArchive.wechat');
  if (beforePrimary.includes(column) || afterPrimary.includes(column)) return column;
  return t('customerArchive.' + column);
}
const widths = reactive<Record<string, number>>({ selectColumn: 76, contactName: 128, email: 210, phone: 120, mobile: 100 });
const columnWidth = (key: string) => widths[key] || 100;
const tableWidth = computed(() => contactColumns.value.reduce((sum, key) => sum + columnWidth(key), 0));
const resizing = ref<{key: string; x: number; width: number} | null>(null);
function setColumnWidth(key: string, width: number) { widths[key] = Math.max(48, Math.round(width)); }
function beginColumnResize(event: PointerEvent, key: string) {
  if (event.button !== 0) return;
  (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
  resizing.value = {key, x: event.clientX, width: columnWidth(key)};
  event.preventDefault();
}
function resizeColumn(event: PointerEvent) {
  const drag = resizing.value;
  if (drag) setColumnWidth(drag.key, drag.width + event.clientX - drag.x);
}
function emailPermissionLabel(value: string) {
  const permission = ['OPTED_OUT', 'INVALID'].includes(value) ? value : 'ALLOWED';
  return t('customerArchive.' + permission);
}
function emailCategoryLabel(value: string) {
  return ['BUSINESS', 'QUOTATION', 'SHIPPING', 'MARKETING'].includes(value) ? t('customerArchive.' + value) : value;
}
function openContact(item?: any) {
  contactEditing.value = item?.id || null;
  Object.assign(
    contactForm,
    item
      ? {
          ...item,
          emailPermission: item.emailPermission || "ALLOWED",
          emailCategories: [...(item.emailCategories || [])],
        }
      : {
          name: "",
          department: "",
          title: "",
          email: "",
          phone: "",
          mobile: "",
          instantMessaging: "",
          language: "",
          remark: "",
          isPrimary: props.draft && !contacts.value.length,
          sortOrder: 0,
          emailPermission: "ALLOWED",
          emailCategories: [],
        },
  );
  const values = contactChannels.value.get(item) || {};
  for (const key of channelKeys) channelDraft[key] = values[key] || "";
  originalChannels.value = { ...channelDraft };
  contactOpen.value = true;
}
async function saveContact() {
  const error = validateCustomerContact(contactForm);
  if (error) {
    ElMessage.warning(
      (
        {
          nameRequired: t('customerArchive.contactRequired'),
          emailInvalid: t('customerArchive.contactEmailInvalid'),
          phoneInvalid: t('customerArchive.contactPhoneInvalid'),
        } as any
      )[error],
    );
    return;
  }
  saving.value = true;
  try {
    // 仅提交接口允许的联系人字段。
    const messaging = channelKeys.some(key => channelDraft[key] !== originalChannels.value[key])
      ? channelKeys.flatMap(key => channelDraft[key].split(/[;；\n]+/).map(value => value.trim()).filter(Boolean)
          .map(value => key === "other" ? value : key + "：" + value)).join("；")
      : contactForm.instantMessaging;
    const body = { contact: customerContactInput({ ...contactForm, instantMessaging: messaging }) };
    await props.saveRow(contactEditing.value, body.contact);
    contactOpen.value = false;
    if (!props.draft) ElMessage.success(t('customerArchive.contactSaved'));
  } finally {
    saving.value = false;
  }
}
const deletingContact = ref(false);
async function removeContact(item: any) {
  if (!item || !canWrite.value || deletingContact.value) return;
  deletingContact.value = true;
  try {
    const confirmed = await ElMessageBox.confirm(
      t('customerArchive.deleteContactConfirm', { name: item.name || item.email }),
      t('customerArchive.deleteContact'),
      { confirmButtonText: t('common.delete'), cancelButtonText: t('common.cancel'), type: "warning" },
    ).then(() => true, () => false);
    if (!confirmed) return;
    await props.deleteRow(item.id);
    selectedContactId.value = null;
    ElMessage.success(t('customerArchive.contactDeleted'));
  } finally {
    deletingContact.value = false;
  }
}

</script>
<style scoped>
.contact-toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin-bottom: 6px; }
.contact-toolbar small { color: var(--el-text-color-secondary); }
.contact-toolbar .el-button { margin: 0; }
.contact-scroll { overflow-x: auto; }
.contact-table th { position: relative; }
.column-grip { position: absolute; right: 0; top: 0; bottom: 0; width: 8px; cursor: col-resize; touch-action: none; border-right: 1px solid #dce7f4; }
.column-grip:hover, .column-grip:focus-visible { border-right-color: var(--el-color-primary); }
.contact-table { table-layout: fixed; border-collapse: collapse; font-size: 13px; }
.contact-table th, .contact-table td { text-align: left; padding: 7px 9px; border-bottom: 1px solid #dce7f4; }
.contact-table th { background: #edf5fb; color: #214461; padding-inline-end: 14px; overflow-wrap: anywhere; }
.contact-table small { display: block; color: #526578; }
.contact-table td { max-width: 280px; overflow-wrap: anywhere; min-width: 64px; }
.contact-table .contact-name { min-width: 8em; }
.contact-table .contact-email { min-width: 22ch; }
.two-col-form { display: grid; gap: 0 18px; }
.full-row { grid-column: 1 / -1; }
</style>
<style>
.customer-contact-dialog.el-dialog { resize: both; overflow: hidden; display: flex; flex-direction: column; min-width: min(360px, 94vw); max-width: 96vw; min-height: min(260px, 88vh); max-height: 90vh; text-align: left; }
.customer-contact-dialog .el-dialog__body { overflow: auto; flex: 1 1 auto; min-height: 0; }
.customer-contact-dialog .el-dialog__header, .customer-contact-dialog .el-dialog__footer { flex: none; }
.customer-contact-dialog .el-form-item__label, .customer-contact-dialog .el-form-item__content { justify-content: flex-start; text-align: left; }
.customer-contact-dialog .two-col-form { grid-template-columns: repeat(auto-fit, minmax(min(100%, 255px), 1fr)); }
</style>
