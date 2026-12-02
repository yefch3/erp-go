<template>
        <div class="contact-toolbar">
          <strong>客户联系人</strong><small>{{ contacts.length }} 条</small>
          <template v-if="canWrite">
            <el-button size="small" @click="openContact()">新增联系人</el-button>
            <el-button size="small" :disabled="!selectedContact" @click="openContact(selectedContact)">编辑联系人</el-button>
            <el-button size="small" type="danger" plain :disabled="!selectedContact || deletingContact" @click="removeContact(selectedContact)">删除联系人</el-button>
          </template>
        </div>
        <div class="contact-scroll" tabindex="0" aria-label="客户联系人表格">
          <table class="contact-table" :style="{ width: tableWidth + 'px' }">
            <colgroup><col v-for="column in contactColumns" :key="column" :style="{width: columnWidth(column) + 'px'}" /></colgroup>
            <thead><tr>
              <th v-for="column in contactColumns" :key="column" scope="col">{{ column }}
                <span class="column-grip" role="separator" tabindex="0" aria-orientation="vertical" :aria-label="'调整' + column + '列宽'" :aria-valuenow="columnWidth(column)"
                  @pointerdown="beginColumnResize($event, column)" @pointermove="resizeColumn" @lostpointercapture="resizing = null"
                  @keydown.left.prevent="setColumnWidth(column, columnWidth(column) - 8)" @keydown.right.prevent="setColumnWidth(column, columnWidth(column) + 8)" />
              </th>
            </tr></thead>
            <tbody>
              <tr v-for="item in contacts" :key="item.id">
                <td v-if="canWrite"><input v-model="selectedContactId" type="radio" name="archive-contact" :value="item.id" :disabled="item.status !== 'ACTIVE' || item.saved" :aria-label="'选择联系人 ' + item.name" /></td>
                <td class="contact-name">{{ item.name || '—' }}<small v-if="item.status !== 'ACTIVE'">已停用</small></td>
                <td>{{ item.phone || '—' }}</td><td>{{ item.mobile || '—' }}</td>
                <td class="contact-email">{{ item.email || '—' }}<small v-for="email in item.additionalEmails || []" :key="email">补充邮箱：{{ email }}</small></td>
                <td v-for="channel in beforePrimary" :key="channel">{{ contactChannels.get(item)?.[channel] || '—' }}</td>
                <td>{{ item.isPrimary ? '是' : '—' }}</td>
                <td v-for="channel in afterPrimary" :key="channel">{{ contactChannels.get(item)?.[channel] || '—' }}</td>
                <td>{{ contactChannels.get(item)?.other || '—' }}</td>
                <td>{{ item.department || '—' }}</td><td>{{ item.title || '—' }}</td>
                <td>{{ emailPermissionLabel(item.emailPermission) }}</td>
                <td>{{ item.emailCategories?.length ? item.emailCategories.map(emailCategoryLabel).join('、') : (!item.emailPermission || item.emailPermission === 'ALLOWED' ? '全部邮件类型' : '—') }}</td>
                <td v-if="showContactLanguage">{{ item.language || '—' }}</td><td v-if="showContactRemark">{{ item.remark || '—' }}</td>

              </tr>
              <tr v-if="!contacts.length"><td :colspan="contactColumns.length" class="empty-state">还没有维护联系人</td></tr>
            </tbody>
          </table>
        </div>
    <el-dialog
      v-model="contactOpen"
      append-to-body
      top="5vh"
      :title="contactEditing ? '编辑联系人' : '新增联系人'"
      class="customer-contact-dialog" width="min(800px, 94vw)"
    >
      <el-form :model="contactForm" label-position="left" label-width="90px" class="two-col-form">
        <el-form-item label="姓名"><el-input v-model="contactForm.name" placeholder="姓名和邮箱至少填写一项" /></el-form-item>
        <el-form-item label="电话"><el-input v-model="contactForm.phone" /></el-form-item>
        <el-form-item label="手机"><el-input v-model="contactForm.mobile" /></el-form-item>
        <el-form-item label="邮箱"><el-input v-model="contactForm.email" /></el-form-item>
        <el-form-item v-if="contactEditing && contactForm.additionalEmails?.length" label="补充邮箱" class="full-row">{{ contactForm.additionalEmails.join('、') }}</el-form-item>
        <el-form-item v-for="channel in beforePrimary" :key="channel" :label="channel"><el-input v-model="channelDraft[channel]" /></el-form-item>
        <el-form-item label="主要联系人"><el-switch v-model="contactForm.isPrimary" /></el-form-item>
        <el-form-item v-for="channel in afterPrimary" :key="channel" :label="channel"><el-input v-model="channelDraft[channel]" /></el-form-item>
        <el-form-item label="即时通讯"><el-input v-model="channelDraft.other" /></el-form-item>
        <el-form-item label="部门"><el-input v-model="contactForm.department" /></el-form-item>
        <el-form-item label="职位"><el-input v-model="contactForm.title" /></el-form-item>
        <el-form-item label="邮件接收"><el-select v-model="contactForm.emailPermission">
          <el-option label="允许接收" value="ALLOWED" /><el-option label="已退订" value="OPTED_OUT" /><el-option label="邮箱无效" value="INVALID" />
        </el-select></el-form-item>
        <el-form-item label="邮件类型" class="full-row"
          ><el-select
            v-model="contactForm.emailCategories"
            multiple
            clearable
            placeholder="不选表示全部类型"
            ><el-option label="业务通知" value="BUSINESS" /><el-option
              label="报价/产品"
              value="QUOTATION" /><el-option
              label="船期/物流"
              value="SHIPPING" /><el-option
              label="营销活动"
              value="MARKETING" /></el-select
        ></el-form-item>
        <el-form-item label="首选语言"><el-select v-model="contactForm.language" clearable filterable allow-create default-first-option>
          <el-option label="中文" value="zh-CN" /><el-option label="英语" value="en" /><el-option label="西班牙语" value="es" />
        </el-select></el-form-item>
        <el-form-item label="备注" class="full-row"
          ><el-input v-model="contactForm.remark" type="textarea"
        /></el-form-item> </el-form
      ><template #footer
        ><el-button @click="contactOpen = false">取消</el-button
        ><el-button type="primary" :loading="saving" @click="saveContact"
          >保存</el-button
        ></template
      >
    </el-dialog>
</template>
<script setup lang="ts">
import { computed, reactive, ref, toRefs } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { customerContactInput, validateCustomerContact } from '../lib/customerForms'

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
  ...(canWrite.value ? ["选择"] : []), "姓名", "电话", "手机", "邮箱", ...beforePrimary, "主要联系人", ...afterPrimary,
  "即时通讯", "部门", "职位", "邮件接收", "邮件类型", ...(showContactLanguage.value ? ["首选语言"] : []),
  ...(showContactRemark.value ? ["备注"] : []),
]);
const widths = reactive<Record<string, number>>({ 选择: 54, 姓名: 128, 邮箱: 210, 电话: 120, 手机: 120 });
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
function emailPermissionLabel(v: string) {
  return (
    ({ ALLOWED: "允许接收", OPTED_OUT: "已退订", INVALID: "邮箱无效" } as any)[
      v
    ] || "允许接收"
  );
}
function emailCategoryLabel(v: string) {
  return (
    (
      {
        BUSINESS: "业务通知",
        QUOTATION: "报价/产品",
        SHIPPING: "船期/物流",
        MARKETING: "营销活动",
      } as any
    )[v] || v
  );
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
          nameRequired: "联系人姓名和邮箱至少填写一项",
          emailInvalid: "联系人邮箱格式不正确",
          phoneInvalid: "电话或手机格式不正确",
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
    if (!props.draft) ElMessage.success("联系人已保存");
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
      `确定删除联系人「${item.name || item.email}」吗？`,
      "删除联系人",
      { confirmButtonText: "删除", cancelButtonText: "取消", type: "warning" },
    ).then(() => true, () => false);
    if (!confirmed) return;
    await props.deleteRow(item.id);
    selectedContactId.value = null;
    ElMessage.success("联系人已删除");
  } finally {
    deletingContact.value = false;
  }
}

</script>
<style scoped>
.contact-toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 6px; }
.contact-toolbar small { color: var(--el-text-color-secondary); }
.contact-toolbar .el-button { margin: 0; }
.contact-scroll { overflow-x: auto; }
.contact-table th { position: relative; }
.column-grip { position: absolute; right: 0; top: 0; bottom: 0; width: 8px; cursor: col-resize; touch-action: none; border-right: 1px solid #dce7f4; }
.column-grip:hover, .column-grip:focus-visible { border-right-color: var(--el-color-primary); }
.contact-table { table-layout: fixed; border-collapse: collapse; font-size: 13px; }
.contact-table th, .contact-table td { text-align: left; padding: 7px 9px; border-bottom: 1px solid #dce7f4; }
.contact-table th { background: #edf5fb; color: #214461; white-space: nowrap; }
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
