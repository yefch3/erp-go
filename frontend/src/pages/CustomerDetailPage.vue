<template>
  <div v-loading="loading" class="customer-detail">
    <header v-if="customer" class="hero">
      <h1>客户档案 <el-tag size="small" :type="customer.status === 'ACTIVE' ? 'success' : 'info'">{{ customer.status === 'ACTIVE' ? '已启用' : '已停用' }}</el-tag></h1>
      <div class="archive-actions">
        <template v-if="canWrite && !mailPage">
          <el-button size="small" type="primary" :disabled="!archiveDirty || archiveSaving || saving || basicSaving" @click="saveArchive">保存</el-button>
          <el-button v-if="archiveDirty" size="small" :disabled="archiveSaving || saving || basicSaving" @click="cancelArchive">撤销修改</el-button>
        </template>
        <el-button class="hero-back" size="small" @click="router.push('/basic/customers')">
        ← 返回客户列表
      </el-button>
      </div>
    </header>

    <nav v-if="customer" class="archive-nav" aria-label="客户档案页面">
      <router-link v-for="page in archivePages" :key="page.label" :to="page.to" custom v-slot="{ href, navigate }">
        <a :href="href" :aria-current="page.active ? 'page' : undefined" @click="navigate">{{ page.label }}</a>
      </router-link>
    </nav>
    <CustomerMailPage v-if="customer && mailPage" />
    <div v-if="customer" v-show="!mailPage" class="detail-sections">
      <section id="customer-basic" class="detail-section">
        <CustomerBasicInfo
          ref="templateBasic"
          :customer-id="id"
          :customer-types="types"
          :sources="sources"
          :can-write="canWrite"
          :busy="saving"
          @saving-change="basicSaving = $event"
          @submit="saveArchive"
        >
          <el-form-item label="负责人" style="grid-area: owner">
            <el-popover v-if="owners.length || canChooseEmployees" trigger="click" placement="bottom-start" width="min(340px, calc(100vw - 24px))">
              <template #reference>
                <button ref="ownerPicker" type="button" class="owner-picker" aria-label="选择或管理负责人" :title="assignedPeople.join('、')">
                  <span class="owner-summary">{{ assignedPeople[0] || '选择负责人' }}</span>
                  <span v-if="assignedPeople.length > 1" class="owner-count">+{{ assignedPeople.length - 1 }}</span>
                  <el-icon><ArrowDown /></el-icon>
                </button>
              </template>
              <header class="owner-heading">
                <strong>负责人</strong>
                <el-button v-if="canChooseEmployees" size="small" type="primary" plain @click="openOwner()">添加负责人</el-button>
              </header>
              <ul v-if="owners.length" class="owner-list">
                <li v-for="owner in owners" :key="owner.id" class="owner-option">
                  <div class="owner-details">
                    <div class="owner-name"><strong>{{ owner.employeeName }}</strong>
                      <el-tag v-if="owner.status !== 'ACTIVE'" type="info" size="small">已停用</el-tag>
                      <el-tag v-else-if="owner.isPrimary" size="small">主要负责人</el-tag>
                    </div>
                    <small>{{ optionLabel(responsibilities, owner.responsibilityCode) }}<template v-if="owner.startDate || owner.endDate"> · {{ owner.startDate || '立即生效' }} 至 {{ owner.endDate || '长期' }}</template></small>
                  </div>
                  <el-dropdown v-if="canWrite && owner.status === 'ACTIVE'" trigger="click" @command="(action: string) => action === 'edit' ? openOwner(owner) : removeOwner(owner)">
                    <el-button class="owner-more" text size="small" :aria-label="'管理' + owner.employeeName"><el-icon><MoreFilled /></el-icon></el-button>
                    <template #dropdown><el-dropdown-menu>
                      <el-dropdown-item command="edit">编辑</el-dropdown-item>
                      <el-dropdown-item command="remove" divided><span class="owner-remove">移除</span></el-dropdown-item>
                    </el-dropdown-menu></template>
                  </el-dropdown>
                </li>
              </ul>
              <p v-else class="owner-empty">尚未分配负责人</p>
            </el-popover>
            <span v-else class="archive-value">—</span>
          </el-form-item>
          <el-form-item label="官网" style="grid-area: website" :error="websiteInvalid ? '请填写完整网址' : ''">
            <el-input v-if="canWrite" v-model="profileForm.website" @input="websiteInvalid = false" />
            <span v-else class="archive-value">{{ customer.website || '—' }}</span>
          </el-form-item>
          <el-form-item label="所属行业" style="grid-area: industry">
            <el-input v-if="canWrite" v-model="profileForm.industry" /><span v-else class="archive-value">{{ customer.industry || '—' }}</span>
          </el-form-item>
          <el-form-item label="税号" style="grid-area: taxId">
            <el-input v-if="canWrite" v-model="taxForm.taxId" @blur="checkTaxDuplicates" /><span v-else class="archive-value">{{ customer.taxId || '—' }}</span>
          </el-form-item>
          <el-form-item label="英文名称" style="grid-area: englishName">
            <el-input v-if="canWrite" v-model="profileForm.englishName" /><span v-else class="archive-value">{{ customer.englishName || '—' }}</span>
          </el-form-item>
          <el-form-item label="业务状态" style="grid-area: businessStatus">
            <el-select v-if="canWrite" v-model="profileForm.businessStatus">
              <el-option v-for="status in businessStatuses" :key="status" :label="businessLabel(status)" :value="status" />
            </el-select><span v-else class="archive-value">{{ businessLabel(customer.businessStatus) }}</span>
          </el-form-item>
          <el-form-item label="备注" style="grid-area: remark">
            <el-input v-if="canWrite" v-model="profileForm.remark" type="textarea" :rows="2" />
            <span v-else class="archive-value archive-remark">{{ customer.remark || '—' }}</span>
          </el-form-item>
        </CustomerBasicInfo>
        <p v-if="profileSaveError || taxSaveError" class="inline-error" role="alert">{{ profileSaveError || taxSaveError }}</p>
      </section>
      <section id="customer-contacts" class="detail-section">
        <div class="contact-toolbar">
          <SectionHead title="客户联系人" :count="contacts.length" />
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
                <td v-if="canWrite"><input v-model="selectedContactId" type="radio" name="archive-contact" :value="item.id" :disabled="item.status !== 'ACTIVE'" :aria-label="'选择联系人 ' + item.name" /></td>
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
      </section>
      <section id="customer-documents" class="detail-section" aria-label="客户附件">
        <CustomerDocuments :customer-id="id" :can-write="canWrite" />
      </section>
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

    <el-dialog
      v-model="ownerOpen"
      append-to-body
      top="5vh"
      :title="ownerEditing ? '编辑客户负责人' : '添加客户负责人'"
      width="min(560px, 94vw)"
    >
      <el-form :model="ownerForm" label-position="left" label-width="110px">
        <el-form-item label="在职员工" required
          ><el-select
            v-model="ownerForm.employeeId"
            :key="ownerEditing || 'new-owner'"
            :multiple="!ownerEditing"
            :disabled="!!ownerEditing"
            filterable
            style="width: 100%"
            ><el-option v-if="ownerEditing && !employees.some(e => e.id === ownerForm.employeeId)" :label="ownerForm.employeeName" :value="ownerForm.employeeId" />
            <el-option
              v-for="e in employees"
              :key="e.id"
              :label="`${e.name} · ${e.departmentName || '未分部门'}`"
              :value="e.id"
          /></el-select>
          <div v-if="ownerEditing" class="form-tip">
            如需更换人员，请移除当前关系后重新添加，以保留清晰历史。
          </div></el-form-item
        >
        <el-form-item label="负责职责" required
          ><el-select v-model="ownerForm.responsibilityCode" style="width: 100%"
            ><el-option
              v-for="o in responsibilities"
              :key="o.code"
              :label="o.label"
              :value="o.code" /></el-select
        ></el-form-item>
        <el-form-item label="主要负责人"
          ><el-switch v-model="ownerForm.isPrimary" /><span class="switch-tip"
            >开启后会自动取消原主要负责人</span
          ></el-form-item
        >
        <el-form-item label="起止日期"
          ><el-date-picker
            v-model="ownerForm.dates"
            type="daterange"
            value-format="YYYY-MM-DD"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
        /></el-form-item> </el-form
      ><template #footer
        ><el-button @click="ownerOpen = false">取消</el-button
        ><el-button type="primary" :loading="saving" @click="saveOwner"
          >保存</el-button
        ></template
      >
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, nextTick, onMounted, reactive, ref, watch, type Ref } from "vue";
import { ArrowDown, MoreFilled } from "@element-plus/icons-vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { useRoute, useRouter } from "vue-router";
import { del, get, post, put, quietErrors, type Envelope } from "../api";
import CustomerMailPage from "./CustomerMailPage.vue";
import CustomerBasicInfo from "../components/CustomerBasicInfo.vue";
import CustomerDocuments from "../components/CustomerDocuments.vue";
import {
  customerContactInput,
  validateCustomerContact,
  validateCustomerProfile,
} from "../lib/customerForms";
import { useAuthStore } from "../stores/auth";

const SectionHead = defineComponent({
  props: { title: String, count: Number, action: String },
  emits: ["action"],
  setup:
    (p, { emit }) =>
    () =>
      h("div", { class: "section-head" }, [
        h("div", { class: "section-head__main" }, [
          h("h3", { class: "section-head__title" }, p.title),
          p.count !== undefined
            ? h("span", { class: "section-head__count" }, `${p.count} 条`)
            : null,
        ]),
        p.action
          ? h(
              "button",
              { class: "section-head__action", type: "button", onClick: () => emit("action") },
              p.action,
            )
          : null,
      ]),
});

const route = useRoute(),
  router = useRouter(),
  auth = useAuthStore(),
  id = String(route.params.id);
const mailPage = computed(() => route.query.tab === "mail");
const archivePages = computed(() => [
  { label: "客户资料", active: !mailPage.value, to: { path: route.path, query: { ...route.query, tab: undefined } } },
  { label: "邮件来往", active: mailPage.value, to: { path: route.path, query: { ...route.query, tab: "mail" } } },
]);
const canWrite = computed(() => auth.can("masterdata:customer:write"));

// 评完就地更新，不用刷整页——组件自己会重拉历史，这里只同步顶上那个当前
// 评级和「多久没评了」。
const loading = ref(true),
  saving = ref(false);
const customer = ref<any>(null),
  contacts = ref<any[]>([]),
  owners = ref<any[]>([]);
const selectedContactId = ref<string | null>(null);
const selectedContact = computed(() => contacts.value.find(contact => contact.id === selectedContactId.value && contact.status === "ACTIVE"));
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
const types = ref<any[]>([]),
  sources = ref<any[]>([]),
  responsibilities = ref<any[]>([]),
  employees = ref<any[]>([]);
const contactOpen = ref(false), ownerOpen = ref(false);
const contactEditing = ref<string | null>(null), ownerEditing = ref<string | null>(null);
const contactForm = reactive<any>({}), ownerForm = reactive<any>({});
function optionLabel(list: any[], code: string) {
  return list.find((o) => o.code === code)?.label || code || "—";
}
function businessLabel(v: string) {
  return (
    (
      {
        PROSPECT: "潜在",
        COOPERATING: "合作中",
        PAUSED: "暂停合作",
        INACTIVE: "已停用",
      } as any
    )[v] ||
    v ||
    "潜在"
  );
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
const templateBasic = ref<InstanceType<typeof CustomerBasicInfo> | null>(null);
const canManageOwners = ref(false);
const canChooseEmployees = computed(() => canWrite.value && (auth.can("iam:employee:read") || canManageOwners.value));
const assignedPeople = computed(() => {
  const active = owners.value.filter(owner => owner.status === "ACTIVE");
  const people = new Map(active.sort((a, b) => Number(b.isPrimary) - Number(a.isPrimary))
    .map(owner => [owner.employeeId, String(owner.employeeName)] as const));
  return [...people.values()];
});
const archiveDirty = computed(() => Boolean(templateBasic.value?.dirty || profileDirty.value || taxDirty.value));
const archiveSaving = ref(false);

function cancelArchive() {
  templateBasic.value?.reset();
  cancelProfile();
  cancelTax();
}

async function saveArchive() {
  if (!canWrite.value || archiveSaving.value || saving.value || basicSaving.value) return;
  archiveSaving.value = true;
  try {
    if (templateBasic.value?.dirty) {
      await templateBasic.value.save();
      if (templateBasic.value.dirty) return;
      await loadCustomer();
    }
    await saveProfile();
    if (profileDirty.value) return;
    await saveTax();
    if (taxDirty.value) return;
  } catch {
    ElMessage.error("资料刷新失败，请重新加载客户档案核对已保存内容。");
  } finally {
    archiveSaving.value = false;
  }
}

const ownerPicker = ref<HTMLButtonElement | null>(null);
async function navigateCustomerSection(tab: unknown) {
  await nextTick();
  if (tab === "owners") ownerPicker.value?.click();
  if (tab === "contacts" || tab === "documents") document.getElementById("customer-" + tab)?.scrollIntoView();
}
watch(() => route.query.tab, navigateCustomerSection);
async function loadCustomer() {
  customer.value = (await get<any>(`/customers/${id}`)).customer;
}
async function loadContacts() {
  contacts.value =
    (await get<any>(`/customers/${id}/contacts`, { status: "ACTIVE" })).contacts ||
    [];
}
async function loadOwners() {
  owners.value =
    (await get<any>(`/customers/${id}/owners`, { status: "ALL" })).owners || [];
}
const basicSaving = ref(false);
const businessStatuses = ["PROSPECT", "COOPERATING", "PAUSED", "INACTIVE"];
const websiteInvalid = ref(false);

function sectionDraft<T extends object>(read: () => T) {
  const baseline = computed(read);
  const form = ref(read()) as Ref<T>;
  const error = ref("");
  const fields = Object.keys(baseline.value) as (keyof T)[];
  const differs = (key: keyof T, saved: T) =>
    JSON.stringify(form.value[key] ?? "") !== JSON.stringify(saved[key] ?? "");
  const dirty = computed(() => fields.some((key) => differs(key, baseline.value)));
  watch(baseline, (next, previous) => {
    const updated = { ...next };
    for (const key of fields) {
      if (differs(key, previous)) updated[key] = form.value[key];
    }
    form.value = updated;
  });
  function reset() {
    form.value = { ...baseline.value };
    error.value = "";
  }
  return { form, baseline, dirty, error, reset };
}

const { form: profileForm, baseline: savedProfile, dirty: profileDirty, error: profileSaveError, reset: resetProfile } = sectionDraft(() => {
  const c = customer.value;
  return {
    englishName: c?.englishName || "",
    industry: c?.industry || "",
    website: c?.website || "",
    primaryLanguage: c?.primaryLanguage || "",
    timezone: c?.timezone || "",
    tags: [...(c?.tags || [])] as string[],
    remark: c?.remark || "",
    businessStatus: c?.businessStatus || "PROSPECT",
  };
});
const { form: taxForm, baseline: savedTax, dirty: taxDirty, error: taxSaveError, reset: cancelTax } = sectionDraft(() => ({
  registeredName: customer.value?.registeredName || "",
  registrationNo: customer.value?.registrationNo || "",
  taxId: customer.value?.taxId || "",
  invoiceTitle: customer.value?.invoiceTitle || "",
  invoiceTaxNo: customer.value?.invoiceTaxNo || "",
  invoiceRemark: customer.value?.invoiceRemark || "",
}));
function cancelProfile() {
  resetProfile();
  websiteInvalid.value = false;
}
async function checkTaxDuplicates() {
  const taxId = taxForm.value.taxId.trim();
  if (!canWrite.value || !taxId || taxId === savedTax.value.taxId) return;
  const d = await get<any>("/customers/duplicates", {
    name: customer.value.name,
    tax_id: taxId,
    exclude_id: id,
  });
  if (taxForm.value.taxId.trim() === taxId && d.candidates?.length) {
    ElMessage.warning(`发现相似客户：${d.candidates.map((x: any) => x.name).join("、")}`);
  }
}
function profilePayload(overrides: Record<string, unknown> = {}) {
  const c = customer.value;
  return {
    shortName: c.shortName,
    englishName: c.englishName,
    customerType: c.customerType,
    industry: c.industry,
    source: c.source,
    tags: c.tags || [],
    website: c.website,
    primaryLanguage: c.primaryLanguage,
    timezone: c.timezone,
    registeredName: c.registeredName,
    registrationNo: c.registrationNo,
    taxId: c.taxId,
    invoiceTitle: c.invoiceTitle,
    invoiceTaxNo: c.invoiceTaxNo,
    invoiceRemark: c.invoiceRemark,
    creditLimitMinor: c.creditLimitMinor || 0,
    creditCurrency: c.creditCurrency || c.currency || "USD",
    creditStatus: c.creditStatus || "NORMAL",
    businessStatus: c.businessStatus || "PROSPECT",
    ...overrides,
  };
}
async function saveInlineSection(
  name: string,
  error: Ref<string>,
  reset: () => void,
  write: (saveLegacy: typeof writeLegacyCustomer) => Promise<void>,
) {
  if (!canWrite.value || saving.value || basicSaving.value) return;
  let legacySaved = false;
  saving.value = true;
  error.value = "";
  try {
    await write(async (overrides) => {
      await writeLegacyCustomer(overrides);
      legacySaved = true;
    });
    await loadCustomer();
    reset();
    ElMessage.success(name + "已保存");
  } catch (err) {
    const failure = err as Partial<Envelope<unknown>> | undefined;
    const message = failure?.success === false && failure.message ? failure.message : "保存失败，请重试。";
    error.value = (legacySaved ? "部分资料已保存。" : "") + message;
  } finally {
    saving.value = false;
  }
}

async function writeLegacyCustomer(overrides: { currency?: string; paymentTerm?: string; remark?: string }) {
  const c = customer.value;
  await put(`/customers/${id}`, {
    name: c.name,
    countryCode: c.countryCode,
    country: c.country,
    address: c.address,
    currency: c.currency,
    paymentTerm: c.paymentTerm,
    remark: c.remark,
    ...overrides,
  }, quietErrors);
  customer.value = { ...customer.value, ...overrides };
}

async function saveTax() {
  if (!taxDirty.value) return;
  await saveInlineSection("税务资料", taxSaveError, cancelTax, async () => {
    await put(`/customers/${id}/profile`, profilePayload(taxForm.value), quietErrors);
  });
}

async function saveProfile() {
  if (!profileDirty.value) return;
  const { remark, ...profile } = profileForm.value;
  websiteInvalid.value = validateCustomerProfile({ website: profile.website }) === "websiteInvalid";
  if (websiteInvalid.value) return;

  const { remark: savedRemark, ...saved } = savedProfile.value;
  await saveInlineSection("其他资料", profileSaveError, cancelProfile, async (saveLegacy) => {
    if (remark !== savedRemark) await saveLegacy({ remark });
    if (JSON.stringify(profile) !== JSON.stringify(saved)) {
      await put(`/customers/${id}/profile`, profilePayload(profile), quietErrors);
    }
  });
}

function openContact(item?: any) {
  contactEditing.value = item?.id || null;
  Object.assign(
    contactForm,
    item
      ? {
          ...item,
          emailPermission: item.emailPermission || "ALLOWED",
          emailCategories: item.emailCategories || [],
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
          isPrimary: false,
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
    // 同上：编辑时表单里有列表行的 id 和 status，不能原样发。
    const messaging = channelKeys.some(key => channelDraft[key] !== originalChannels.value[key])
      ? channelKeys.flatMap(key => channelDraft[key].split(/[;；\n]+/).map(value => value.trim()).filter(Boolean)
          .map(value => key === "other" ? value : key + "：" + value)).join("；")
      : contactForm.instantMessaging;
    const body = { contact: customerContactInput({ ...contactForm, instantMessaging: messaging }) };
    contactEditing.value
      ? await put(`/customers/${id}/contacts/${contactEditing.value}`, body)
      : await post(`/customers/${id}/contacts`, body);
    contactOpen.value = false;
    await loadContacts();
    ElMessage.success("联系人已保存");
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
      `确定删除联系人「${item.name || item.email}」吗？删除后将从联系人列表移除，系统保留历史记录。`,
      "删除联系人",
      { confirmButtonText: "删除", cancelButtonText: "取消", type: "warning" },
    ).then(() => true, () => false);
    if (!confirmed) return;
    await del(`/customers/${id}/contacts/${item.id}`);
    contacts.value = contacts.value.filter(contact => contact.id !== item.id);
    selectedContactId.value = null;
    ElMessage.success("联系人已删除");
    await loadContacts();
  } finally {
    deletingContact.value = false;
  }
}

async function openOwner(item?: any) {
  ownerEditing.value = item?.id || null;
  Object.assign(
    ownerForm,
    item
      ? {
          employeeId: item.employeeId,
          employeeName: item.employeeName,
          responsibilityCode: item.responsibilityCode,
          isPrimary: !!item.isPrimary,
          dates:
            item.startDate || item.endDate
              ? [item.startDate || "", item.endDate || ""]
              : [],
        }
      : {
          employeeId: [],
          responsibilityCode: "SALES",
          isPrimary: false,
          dates: [],
        },
  );
  if (!item && !employees.value.length) {
    const data = auth.can("iam:employee:read")
      ? await get<any>("/employees", { page: 1, page_size: 200, employment_status: "ACTIVE" })
      : await get<any>("/customers/owner-options");
    employees.value = data.employees || [];
  }
  ownerOpen.value = true;
}
async function saveOwner() {
  if (!ownerForm.employeeId || (Array.isArray(ownerForm.employeeId) && !ownerForm.employeeId.length) || !ownerForm.responsibilityCode) {
    ElMessage.warning("请选择员工和职责");
    return;
  }
  saving.value = true;
  try {
    const body = {
      owner: {
        employeeId: ownerForm.employeeId,
        responsibilityCode: ownerForm.responsibilityCode,
        startDate: ownerForm.dates?.[0] || "",
        endDate: ownerForm.dates?.[1] || "",
        isPrimary: !!ownerForm.isPrimary,
      },
    };
    if (ownerEditing.value) {
      await put(`/customers/${id}/owners/${ownerEditing.value}`, body);
    } else {
      const employeeIds = [...ownerForm.employeeId];
      for (const [index, employeeId] of employeeIds.entries()) {
        await post(`/customers/${id}/owners`, {
          owner: { ...body.owner, employeeId, isPrimary: body.owner.isPrimary && index === 0 },
        });
        // Keep only unsaved selections if a later request fails.
        ownerForm.employeeId = ownerForm.employeeId.filter((value: string) => value !== employeeId);
      }
    }
    ownerOpen.value = false;
    await loadOwners();
    ElMessage.success("负责人已保存");
  } finally {
    saving.value = false;
  }
}
async function removeOwner(item: any) {
  await ElMessageBox.confirm(
    `确定移除负责人“${item.employeeName}”吗？`,
    "移除负责人",
  );
  await del(`/customers/${id}/owners/${item.id}`);
  if (String(item.employeeId) === String(auth.employeeId)) {
    await router.push('/basic/customers');
    return;
  }
  await loadOwners();
}

onMounted(async () => {
  if (canWrite.value && !auth.can("iam:employee:read")) {
    void get<{ canManageOwners: boolean }>("/customers/access")
      .then(access => { canManageOwners.value = access.canManageOwners; })
      .catch(() => { canManageOwners.value = false; });
  }
  try {
    const [, , , typeData, sourceData, respData] = await Promise.all(
      [
        loadCustomer(),
        loadContacts(),
        loadOwners(),
        get<any>("/options", { category: "CUSTOMER_TYPE" }),
        get<any>("/options", { category: "CUSTOMER_SOURCE" }),
        get<any>("/options", { category: "CUSTOMER_OWNER_RESPONSIBILITY" }),
      ],
    );
    types.value = typeData.options || [];
    sources.value = sourceData.options || [];
    responsibilities.value = respData.options || [];
    await navigateCustomerSection(route.query.tab);
  } finally {
    loading.value = false;
  }
});
</script>

<style scoped>
.archive-nav { display: flex; gap: 20px; margin: 0 16px; border-bottom: 1px solid var(--el-border-color-lighter); }
.archive-nav a { padding: 6px 0; border-bottom: 2px solid transparent; color: var(--el-text-color-regular); font-size: 14px; text-decoration: none; }
.archive-nav a[aria-current="page"] { border-color: var(--el-color-primary); color: var(--el-color-primary); font-weight: 600; }
.customer-detail .imported-value { background-color: var(--el-fill-color-lighter); color: var(--el-text-color-regular); }
.archive-remark { min-height: 42px !important; }

:global(.el-main.content:has(> .customer-detail)) {
  background: #fff;
  padding: 0;
}
.customer-detail {
  background: white;
}
.hero {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px 20px;
  padding: 14px 18px;
  color: #173b52;
  background: #fff;

}
.archive-actions { display: flex; flex-wrap: wrap; gap: 6px; }
.archive-actions .el-button { margin: 0; }
.contact-toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 6px; }
.contact-toolbar :deep(.section-head) { margin: 0; }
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
.owner-picker { display: flex; align-items: center; gap: 5px; width: 100%; min-height: 24px; padding: 0 7px; border: 1px solid var(--el-border-color); border-radius: 4px; background: white; color: var(--el-text-color-primary); font: inherit; cursor: pointer; }
.owner-picker:hover, .owner-picker:focus-visible { border-color: var(--el-color-primary); }
.owner-summary { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; text-align: left; }
.owner-count { padding: 0 5px; border-radius: 4px; background: var(--el-color-primary-light-9); color: var(--el-color-primary-dark-2); font-size: 11px; line-height: 17px; }
.owner-heading, .owner-option, .owner-name { display: flex; align-items: center; gap: 8px; }
.owner-heading, .owner-option { justify-content: space-between; }
.owner-heading { padding-bottom: 9px; border-bottom: 1px solid var(--el-border-color-lighter); }
.owner-list { list-style: none; margin: 0; padding: 0; max-height: 45vh; overflow-y: auto; }
.owner-option { padding: 9px 0; }
.owner-option + .owner-option { border-top: 1px solid var(--el-border-color-lighter); }
.owner-name { flex-wrap: wrap; gap: 5px; }
.owner-details { min-width: 0; overflow-wrap: anywhere; }
.owner-name strong { color: var(--el-text-color-primary); font-weight: 600; }
.owner-details small, .owner-empty { color: var(--el-text-color-secondary); font-size: 12px; }
.owner-remove { color: var(--el-color-danger); }
.contact-table td:has(input[type=radio]) { min-width: 32px; text-align: left; }
.detail-sections .profile-fields :deep(.info-row) { display: grid; grid-template-columns: 76px minmax(0, 1fr); align-items: baseline; gap: 4px; }
.hero-main { min-width: 0; }
.hero h1 {
  display: flex; align-items: center; gap: 8px;
  margin: 0;
  font-size: 16px;
  line-height: 1.35;
  overflow-wrap: anywhere;
}
.hero h1 small {
  display: inline-block;
  margin-inline-start: 6px;
  color: #526578;
  font-size: 12px;
  font-weight: 400;
}
.hero-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px 12px;
  margin-top: 7px;
  color: #526578;
  font-size: 13px;
  overflow-wrap: anywhere;
}
.hero-code { font-variant-numeric: tabular-nums; }
.hero-back { flex: none; }
.detail-sections {
  padding-inline: 16px;

  background: #fff;
}
.detail-section {
  min-width: 0;
  padding: 11px 0;
  font-size: 13px;
  scroll-margin-top: 86px;
}
.detail-section + .detail-section { border-top: 1px solid #e4ebf3; }
.detail-section:focus { outline: none; }
.content-block { margin-top: 10px; }
.profile-fields { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px 16px; }
.profile-remark { grid-column: 1 / -1; white-space: pre-wrap; }
.inline-edit :deep(.el-form-item) { min-width: 0; margin-bottom: 4px; }
.inline-edit :deep(.el-form-item__label) { margin-bottom: 2px; color: #526578; }
.inline-edit :deep(.el-select), .inline-edit :deep(.el-input-number) { width: 100%; }
.inline-edit :deep(.el-input-number input) { text-align: left; }
.inline-edit :deep(.el-form-item.is-error) { margin-bottom: 16px; }
.detail-sections :deep(.inline-error) { margin-inline-end: auto; color: var(--el-color-danger-dark-2); font-size: 12px; }
.info-row, .detail-sections :deep(.info-row) { display: grid; align-content: start; justify-items: start; gap: 4px; min-width: 0; }
.info-row__label, .detail-sections :deep(.info-row__label) { color: #526578; font-size: 12px; }
.detail-sections :deep(.info-row__value) { font-size: 13px; font-weight: 500; overflow-wrap: anywhere; }
.custom-info-row { display: grid; grid-template-columns: minmax(90px, .7fr) minmax(0, 1fr) auto; align-items: center; gap: 12px; padding: 7px 0; border-bottom: 1px solid #edf0f3; }
.custom-info-row:last-child { border-bottom: 0; }
.custom-info-row > span { color: var(--el-text-color-secondary); font-size: 13px; }
.custom-info-row > strong { font-weight: 500; overflow-wrap: anywhere; }
.detail-sections :deep(.section-head) { display: flex; align-items: center; justify-content: space-between; gap: 8px; margin: 0 0 10px; }
.detail-sections :deep(.section-head__main) { display: flex; align-items: center; gap: 8px; }
.detail-sections :deep(.section-head__title) { margin: 0; color: #173b52; font-size: 14px; }
.detail-sections :deep(.section-head__count) { color: var(--el-text-color-secondary); font-size: 12px; }
.detail-sections :deep(.section-head__action) {
  flex: none;
  padding: 3px 0;
  border: 0;
  background: transparent;
  color: #12638b;
  font: inherit;
  font-size: 13px;
  cursor: pointer;
}
.detail-sections :deep(.section-head__action:hover) { text-decoration: underline; }
.record-list {
  border-top: 1px solid #edf0f3;
}
.record-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.5fr) minmax(0, 1fr) 82px;
  align-items: start;
  gap: 4px 16px;
  padding-block: 7px;
  line-height: 20px;
}
.record-row + .record-row { border-top: 1px solid #edf0f3; }
.record-title { display: flex; align-items: center; flex-wrap: wrap; gap: 4px 6px; min-width: 0; }
.record-title strong { overflow-wrap: anywhere; }
.record-detail, .record-meta { min-width: 0; overflow-wrap: anywhere; }
.record-detail { white-space: pre-wrap; }
.record-meta { color: var(--el-text-color-secondary); font-size: 12px; }
.record-note { margin-top: 2px; }
.record-actions { display: flex; justify-content: flex-end; align-items: center; }
.record-actions .el-button + .el-button { margin-left: 8px; }
.empty-state { margin: 0; color: var(--el-text-color-secondary); font-size: 13px; }
.form-tip {
  margin-top: 5px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.4;
}
.switch-tip {
  margin-left: 10px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.history { margin: 0; padding: 5px 0 0 5px; }
.history strong { overflow-wrap: anywhere; }
.history p { margin: 4px 0 0; color: var(--el-text-color-secondary); font-size: 13px; }
.two-col-form {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 18px;
}
.two-col-form :deep(.el-select),
.two-col-form :deep(.el-input-number) {
  width: 100%;
}
.inline {
  display: grid;
  grid-template-columns: 1fr 1fr 110px;
  gap: 8px;
  width: 100%;
}
@media (max-width: 900px) {
  .profile-fields { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .two-col-form { grid-template-columns: 1fr; }
}
@media (max-width: 540px) {
  .hero { flex-wrap: wrap; }
  .hero h1 small { display: block; margin-inline-start: 0; }
  .profile-fields { grid-template-columns: minmax(0, 1fr); }
  .detail-section { scroll-margin-top: 112px; }
  .record-row { grid-template-columns: minmax(0, 1fr) 82px; gap: 3px 8px; }
  .record-detail, .record-meta { grid-column: 1; }
  .record-actions { grid-column: 2; grid-row: 1; }
}
.two-col-form .full-row {
  grid-column: 1/-1;
}
@media (max-width: 900px) {
  .two-col-form .full-row {
    grid-column: auto;
  }
}
</style>

<style>
.customer-contact-dialog.el-dialog { resize: both; overflow: hidden; display: flex; flex-direction: column; min-width: min(360px, 94vw); max-width: 96vw; min-height: min(260px, 88vh); max-height: 90vh; text-align: left; }
.customer-contact-dialog .el-dialog__body { overflow: auto; flex: 1 1 auto; min-height: 0; }
.customer-contact-dialog .el-dialog__header, .customer-contact-dialog .el-dialog__footer { flex: none; }
.customer-contact-dialog .el-form-item__label, .customer-contact-dialog .el-form-item__content { justify-content: flex-start; text-align: left; }
.customer-contact-dialog .two-col-form { grid-template-columns: repeat(auto-fit, minmax(min(100%, 255px), 1fr)); }
</style>
