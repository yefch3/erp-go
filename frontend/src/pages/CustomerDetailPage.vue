<template>
  <div v-loading="loading" class="customer-detail">
    <header v-if="customer" class="hero">
      <h1>{{ t('customerArchive.title') }} <el-tag size="small" :type="customer.status === 'ACTIVE' ? 'success' : 'info'">{{ customer.status === 'ACTIVE' ? t('customerArchive.active') : t('customerArchive.INACTIVE') }}</el-tag><small v-if="mailPage && customer.name" class="mail-customer-name">{{ customer.name }}</small></h1>
      <div class="archive-actions">
        <template v-if="canWrite && !mailPage">
          <el-button size="small" type="primary" :disabled="!archiveDirty || archiveSaving || saving || basicSaving" @click="saveArchive">{{ t('common.save') }}</el-button>
          <el-button v-if="archiveDirty" size="small" :disabled="archiveSaving || saving || basicSaving" @click="cancelArchive">{{ t('customerArchive.discard') }}</el-button>
        </template>
        <el-button class="hero-back" size="small" @click="router.push('/basic/customers')">
        ← {{ t('customerArchive.back') }}
      </el-button>
      </div>
    </header>

    <nav v-if="customer" class="archive-nav" :aria-label="t('customerArchive.title')">
      <router-link v-for="page in archivePages" :key="page.label" :to="page.to" custom v-slot="{ href, navigate }">
        <a :href="href" :aria-current="page.active ? 'page' : undefined" @click="navigate">{{ page.label }}</a>
      </router-link>
    </nav>
    <CounterpartyMail v-if="customer && mailPage" kind="customers" :party-id="id" />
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
          <el-form-item :label="t('customerArchive.owner')" style="grid-area: owner">
            <el-popover v-if="owners.length || canChooseEmployees" trigger="click" placement="bottom-start" width="min(340px, calc(100vw - 24px))">
              <template #reference>
                <button ref="ownerPicker" type="button" class="owner-picker" :aria-label="t('customerArchive.manageOwners')" :title="assignedPeople.join('、')">
                  <span class="owner-summary">{{ assignedPeople[0] || t('customerArchive.selectOwner') }}</span>
                  <span v-if="assignedPeople.length > 1" class="owner-count">+{{ assignedPeople.length - 1 }}</span>
                  <el-icon><ArrowDown /></el-icon>
                </button>
              </template>
              <header class="owner-heading">
                <strong>{{ t('customerArchive.owner') }}</strong>
                <el-button v-if="canChooseEmployees" size="small" type="primary" plain @click="openOwner()">{{ t('customerArchive.addOwner') }}</el-button>
              </header>
              <ul v-if="owners.length" class="owner-list">
                <li v-for="owner in owners" :key="owner.id" class="owner-option">
                  <div class="owner-details">
                    <div class="owner-name"><strong>{{ owner.employeeName }}</strong>
                      <el-tag v-if="owner.status !== 'ACTIVE'" type="info" size="small">{{ t('customerArchive.INACTIVE') }}</el-tag>
                      <el-tag v-else-if="owner.isPrimary" size="small">{{ t('customerArchive.primaryOwner') }}</el-tag>
                    </div>
                    <small>{{ optionLabel(responsibilities, owner.responsibilityCode) }}<template v-if="owner.startDate || owner.endDate"> · {{ t('customerArchive.ownerDates', { start: owner.startDate || t('customerArchive.startsNow'), end: owner.endDate || t('customerArchive.noEnd') }) }}</template></small>
                  </div>
                  <el-dropdown v-if="canWrite && owner.status === 'ACTIVE'" trigger="click" @command="(action: string) => action === 'edit' ? openOwner(owner) : removeOwner(owner)">
                    <el-button class="owner-more" text size="small" :aria-label="t('customerArchive.manageOwner', { name: owner.employeeName })"><el-icon><MoreFilled /></el-icon></el-button>
                    <template #dropdown><el-dropdown-menu>
                      <el-dropdown-item command="edit">{{ t('common.edit') }}</el-dropdown-item>
                      <el-dropdown-item command="remove" divided><span class="owner-remove">{{ t('common.remove') }}</span></el-dropdown-item>
                    </el-dropdown-menu></template>
                  </el-dropdown>
                </li>
              </ul>
              <p v-else class="owner-empty">{{ t('customerArchive.noOwner') }}</p>
            </el-popover>
            <span v-else class="archive-value">—</span>
          </el-form-item>
          <el-form-item :label="t('customerArchive.website')" style="grid-area: website" :error="websiteInvalid ? t('customerArchive.invalidWebsite') : ''">
            <el-input v-if="canWrite" v-model="profileForm.website" @input="websiteInvalid = false" />
            <span v-else class="archive-value">{{ customer.website || '—' }}</span>
          </el-form-item>
          <el-form-item :label="t('customerArchive.industry')" style="grid-area: industry">
            <el-input v-if="canWrite" v-model="profileForm.industry" /><span v-else class="archive-value">{{ customer.industry || '—' }}</span>
          </el-form-item>
          <el-form-item :label="t('customerArchive.taxId')" style="grid-area: taxId">
            <el-input v-if="canWrite" v-model="taxForm.taxId" @blur="checkTaxDuplicates" /><span v-else class="archive-value">{{ customer.taxId || '—' }}</span>
          </el-form-item>
          <el-form-item :label="t('customerArchive.englishName')" style="grid-area: englishName">
            <el-input v-if="canWrite" v-model="profileForm.englishName" /><span v-else class="archive-value">{{ customer.englishName || '—' }}</span>
          </el-form-item>
          <el-form-item :label="t('customerArchive.businessStatus')" style="grid-area: businessStatus">
            <el-select v-if="canWrite" v-model="profileForm.businessStatus" :placeholder="t('customerArchive.select')">
              <el-option v-for="status in businessStatuses" :key="status" :label="businessLabel(status)" :value="status" />
            </el-select><span v-else class="archive-value">{{ businessLabel(customer.businessStatus) }}</span>
          </el-form-item>
          <el-form-item :label="t('customerArchive.remark')" style="grid-area: remark">
            <el-input v-if="canWrite" v-model="profileForm.remark" type="textarea" :rows="2" />
            <span v-else class="archive-value archive-remark">{{ customer.remark || '—' }}</span>
          </el-form-item>
        </CustomerBasicInfo>
        <p v-if="profileSaveError || taxSaveError" class="inline-error" role="alert">{{ profileSaveError || taxSaveError }}</p>
      </section>
      <section id="customer-contacts" class="detail-section">
        <CustomerContactsEditor :contacts="contacts" :can-write="canWrite" :save-row="saveContactRow" :delete-row="deleteContactRow" />
      </section>
      <section id="customer-documents" class="detail-section" :aria-label="t('customerArchive.attachments')">
        <CustomerDocuments :customer-id="id" :can-write="canWrite" />
      </section>
    </div>


    <el-dialog
      v-model="ownerOpen"
      append-to-body
      top="5vh"
      :title="t(ownerEditing ? 'customerArchive.editOwner' : 'customerArchive.addOwner')"
      width="min(560px, 94vw)"
    >
      <el-form :model="ownerForm" label-position="top">
        <el-form-item :label="t('customerArchive.employee')" required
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
              :label="`${e.name} · ${e.departmentName || t('customerArchive.noDepartment')}`"
              :value="e.id"
          /></el-select>
          <div v-if="ownerEditing" class="form-tip">
            {{ t('customerArchive.ownerChange') }}
          </div></el-form-item
        >
        <el-form-item :label="t('customerArchive.role')" required
          ><el-select v-model="ownerForm.responsibilityCode" style="width: 100%"
            ><el-option
              v-for="o in responsibilities"
              :key="o.code"
              :label="optionLabel(responsibilities, o.code)"
              :value="o.code" /></el-select
        ></el-form-item>
        <el-form-item :label="t('customerArchive.primaryOwner')"
          ><el-switch v-model="ownerForm.isPrimary" /><span class="switch-tip"
            >{{ t('customerArchive.primaryHint') }}</span
          ></el-form-item
        >
        <el-form-item :label="t('customerArchive.dates')"
          ><el-date-picker
            v-model="ownerForm.dates"
            type="daterange"
            style="width: 100%"
            value-format="YYYY-MM-DD"
            :start-placeholder="t('customerArchive.fromDate')"
            :end-placeholder="t('customerArchive.toDate')"
        /></el-form-item> </el-form
      ><template #footer
        ><el-button @click="ownerOpen = false">{{ t('common.cancel') }}</el-button
        ><el-button type="primary" :loading="saving" @click="saveOwner"
          >{{ t('common.save') }}</el-button
        ></template
      >
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { computed, nextTick, onMounted, reactive, ref, watch, type Ref } from "vue";
import { ArrowDown, MoreFilled } from "@element-plus/icons-vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { useRoute, useRouter } from "vue-router";
import { del, get, post, put, quietErrors, type Envelope } from "../api";
import CounterpartyMail from "../components/CounterpartyMail.vue";
import CustomerBasicInfo from "../components/CustomerBasicInfo.vue";
import CustomerContactsEditor from "../components/CustomerContactsEditor.vue";
import CustomerDocuments from "../components/CustomerDocuments.vue";
import {
  customerContactInput,
  validateCustomerProfile,
} from "../lib/customerForms";
import { useAuthStore } from "../stores/auth";

const { t, te, locale } = useI18n()
const route = useRoute(),
  router = useRouter(),
  auth = useAuthStore(),
  id = String(route.params.id);
const canReadCorrespondence = computed(() => auth.can("mail:counterparty:read"));
const mailPage = computed(() => canReadCorrespondence.value && route.query.tab === "mail");
const archivePages = computed(() => [
  { label: t('customerArchive.details'), active: !mailPage.value, to: { path: route.path, query: { ...route.query, tab: undefined } } },
  { label: t('customerArchive.mail'), active: mailPage.value, to: { path: route.path, query: { ...route.query, tab: "mail" } } },
].filter((tab) => tab.to.query.tab !== "mail" || canReadCorrespondence.value));
const canWrite = computed(() => auth.can("masterdata:customer:write"));

// 评完就地更新，不用刷整页——组件自己会重拉历史，这里只同步顶上那个当前
// 评级和「多久没评了」。
const loading = ref(true),
  saving = ref(false);
const customer = ref<any>(null),
  contacts = ref<any[]>([]),
  owners = ref<any[]>([]);
const types = ref<any[]>([]),
  sources = ref<any[]>([]),
  responsibilities = ref<any[]>([]),
  employees = ref<any[]>([]);
const ownerOpen = ref(false);
const ownerEditing = ref<string | null>(null);
const ownerForm = reactive<any>({});
function optionLabel(list: any[], code: string) {
  const key = `customerArchive.ownerRoles.${code}`;
  if (locale.value !== 'zh' && te(key)) return t(key);
  return list.find((o) => o.code === code)?.label || code || "—";
}
function businessLabel(value: string) {
  const status = value || 'PROSPECT';
  return businessStatuses.includes(status) ? t('customerArchive.' + status) : status;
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
    ElMessage.error(t('customerArchive.refreshError'));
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
    ElMessage.warning(t('customerArchive.duplicates', { names: d.candidates.map((x: any) => x.name).join(', ') }));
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
    ElMessage.success(t('customerArchive.sectionSaved', { section: name }));
  } catch (err) {
    const failure = err as Partial<Envelope<unknown>> | undefined;
    const message = failure?.success === false && failure.message ? failure.message : t('customerArchive.saveFailed');
    error.value = (legacySaved ? t('customerArchive.partialSave') + ' ' : "") + message;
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
  await saveInlineSection(t('customerArchive.taxSection'), taxSaveError, cancelTax, async () => {
    await put(`/customers/${id}/profile`, profilePayload(taxForm.value), quietErrors);
  });
}

async function saveProfile() {
  if (!profileDirty.value) return;
  const { remark, ...profile } = profileForm.value;
  websiteInvalid.value = validateCustomerProfile({ website: profile.website }) === "websiteInvalid";
  if (websiteInvalid.value) return;

  const { remark: savedRemark, ...saved } = savedProfile.value;
  await saveInlineSection(t('customerArchive.otherSection'), profileSaveError, cancelProfile, async (saveLegacy) => {
    if (remark !== savedRemark) await saveLegacy({ remark });
    if (JSON.stringify(profile) !== JSON.stringify(saved)) {
      await put(`/customers/${id}/profile`, profilePayload(profile), quietErrors);
    }
  });
}

async function saveContactRow(contactId: string | null, contact: ReturnType<typeof customerContactInput>) {
  const url = `/customers/${id}/contacts`;
  if (contactId) await put(url + "/" + contactId, { contact });
  else await post(url, { contact });
  await loadContacts();
}
async function deleteContactRow(contactId: string) {
  await del(`/customers/${id}/contacts/${contactId}`);
  contacts.value = contacts.value.filter(row => row.id !== contactId);
  await loadContacts();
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
    ElMessage.warning(t('customerArchive.ownerRequired'));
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
    ElMessage.success(t('customerArchive.ownerSaved'));
  } finally {
    saving.value = false;
  }
}
async function removeOwner(item: any) {
  await ElMessageBox.confirm(
    t('customerArchive.ownerRemoveConfirm', { name: item.employeeName }),
    t('customerArchive.ownerRemove'),
    { confirmButtonText: t('common.remove'), cancelButtonText: t('common.cancel') },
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
.mail-customer-name { margin-inline-start: 8px; color: var(--el-text-color-secondary); font-size: 13px; font-weight: 500; }
.archive-nav { display: flex; flex-wrap: wrap; gap: 20px; margin: 0 16px; border-bottom: 1px solid var(--el-border-color-lighter); }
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
  display: flex; flex-wrap: wrap; align-items: center; gap: 8px;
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
