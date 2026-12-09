<template>
  <div v-loading="loading" class="supplier-detail">
    <template v-if="supplier">
      <header class="archive-header">
        <h1>{{ displayName }}</h1>
        <el-tag size="small" :type="supplier.status === 'ACTIVE' ? 'success' : 'info'">{{ t(supplier.status === 'ACTIVE' ? 'common.active' : 'common.inactive') }}</el-tag>
        <div class="header-actions">
          <el-button v-if="canWrite && !mailPage" type="primary" size="small" :disabled="!dirty" :loading="savingProfile" @click="saveProfile">{{ t('common.save') }}</el-button>
          <el-button v-if="dirty && !mailPage" size="small" :disabled="savingProfile" @click="cancelProfile">{{ t('common.cancel') }}</el-button>
          <el-button size="small" @click="backToSuppliers">← {{ t('suppliers.back') }}</el-button>
        </div>
      </header>
      <nav class="archive-nav" :aria-label="t('suppliers.profileTab')">
        <router-link v-for="tab in archiveTabs" :key="tab.label" :to="tab.to" replace custom v-slot="{ href, navigate }">
          <a :href="href" :aria-current="tab.active ? 'page' : undefined" @click="navigate">{{ tab.label }}</a>
        </router-link>
      </nav>
      <CounterpartyMail v-if="mailPage" kind="suppliers" :party-id="id" />
      <div v-show="!mailPage" class="detail-sheet">
        <section id="supplier-profile" class="detail-section" tabindex="-1">
          <el-form label-position="left" size="small" :disabled="!canWrite || savingProfile" @submit.prevent="saveProfile">
            <SupplierProfileFields v-model="edit" :code="supplier.code" :grade="supplier.creditGrade" :can-rate="canWrite" :rating-disabled="ratingBusy || savingProfile" @rate="saveRating" @history="ratingOpen = true" :business-options="businessOptions" :payments="paymentOptions" :role-label="optionLabel">
              <template #owners><button type="button" class="owner-picker" @click="ownersOpen = true">{{ owners.find(row => row.isPrimary)?.employeeName || owners[0]?.employeeName || '—' }}{{ owners.length > 1 ? ' +' + (owners.length - 1) : '' }} ▾</button></template>
            </SupplierProfileFields>
          </el-form>
          <p v-if="profileError" class="error-text" role="alert">{{ profileError }}</p>
        </section>
        <section id="supplier-contacts" class="detail-section" tabindex="-1">
          <SupplierContactsEditor :rows="contacts" :can-write="canWrite" :save-row="saveContact" :remove-row="removeContact" />
        </section>
        <section id="supplier-documents" class="detail-section" tabindex="-1">
          <h2>{{ t('suppliers.documents') }}</h2>
          <SupplierDocuments :supplier-id="id" :can-write="canWrite" />
        </section>



        <details id="supplier-changes" class="detail-section" tabindex="-1">
          <summary>{{ t('suppliers.changes') }}</summary>
          <p v-if="!changes.length" class="empty">{{ t('suppliers.noRecords') }}</p>
          <el-timeline v-else class="history">
            <el-timeline-item v-for="change in changes" :key="change.id" :timestamp="formatTime(change.createdAt)">
              <strong>{{ changeSummaryLabel(change, 'supplier', t) }}</strong>
              <p>{{ operatorDisplayName(change.operatorName, t) || '—' }} · {{ changeSectionLabel(change.section, t) }}</p>
            </el-timeline-item>
          </el-timeline>
        </details>
      </div>
    </template>

    <el-dialog v-model="ratingOpen" :title="t('suppliers.ratingHistory')" width="min(560px,94vw)" destroy-on-close>
      <CreditRating v-if="supplier && ratingOpen" party="suppliers" :party-id="supplier.id" :grade="supplier.creditGrade || ''" :graded-at="supplier.creditGradedAt || ''" :can-rate="false" compact />
    </el-dialog>
    <el-dialog v-model="ownersOpen" :title="t('suppliers.owners')" width="min(650px,94vw)">
        <section id="supplier-owners" class="detail-section" tabindex="-1">
          <div class="section-head">
            <h2>{{ t('suppliers.owners') }} <small>{{ owners.length }}</small></h2>
            <el-button v-if="canEditOwners" link type="primary" @click="openOwner">{{ t('suppliers.addOwner') }}</el-button>
          </div>
          <p v-if="!owners.length" class="empty">{{ t('suppliers.noRecords') }}</p>
          <div v-else class="record-list">
            <article v-for="row in owners" :key="row.id" class="record-row">
              <div class="record-name"><strong>{{ row.employeeName }}</strong><el-tag v-if="row.isPrimary" type="success" size="small">{{ t('suppliers.primary') }}</el-tag></div>
              <div>{{ ownerOptions.find(option => option.code === row.responsibilityCode)?.label || row.responsibilityCode }}</div>
              <div class="record-meta">{{ [row.startDate, row.endDate].filter(Boolean).join(' ~ ') || '—' }}</div>
              <el-button v-if="canEditOwners" class="record-action" size="small" link type="danger" @click="removeOwner(row)">{{ t('common.deactivate') }}</el-button>
            </article>
          </div>
        </section>

    </el-dialog>
    <el-dialog v-model="ownerOpen" :title="t('suppliers.addOwner')" width="min(520px, 94vw)">
      <el-form size="small" :model="owner" label-position="top" @submit.prevent="saveOwner">
        <el-form-item :label="t('suppliers.employee')" required>
          <el-select v-model="owner.employeeId" filterable @change="employeeChanged">
            <el-option v-for="person in employees" :key="person.id" :label="[person.employeeNo, person.name].filter(Boolean).join(' · ')" :value="person.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('suppliers.responsibility')">
          <el-select v-model="owner.responsibilityCode">
            <el-option v-for="option in ownerOptions" :key="option.code" :label="option.label" :value="option.code" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('suppliers.period')">
          <el-date-picker v-model="owner.dates" type="daterange" value-format="YYYY-MM-DD" />
        </el-form-item>
        <el-form-item><el-checkbox v-model="owner.isPrimary">{{ t('suppliers.primary') }}</el-checkbox></el-form-item>
      </el-form>
      <template #footer>
        <el-button :disabled="savingRelation" @click="ownerOpen = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="savingRelation" @click="saveOwner">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { del, get, post, put, quietErrors, type Envelope } from '../api'
import { businessRoleLabel, changeSectionLabel, changeSummaryLabel, operatorDisplayName } from '../lib/masterDataDisplay'
import { supplierDetailLookups, type LookupOption, type OwnerCandidate } from '../lib/supplierDetailLookups'
import SupplierContactsEditor from '../components/SupplierContactsEditor.vue'
import { supplierProfile, type SupplierProfile, type SupplierContact, type SupplierContactRow } from '../lib/supplierProfile'
import { useAuthStore } from '../stores/auth'
import CreditRating from '../components/CreditRating.vue'
import CounterpartyMail from '../components/CounterpartyMail.vue'
import SupplierDocuments from '../components/SupplierDocuments.vue'
import SupplierProfileFields from '../components/SupplierProfileFields.vue'

interface Supplier extends SupplierProfile {
  id: string
  code: string
  name: string
  country: string
  status: string
  contactName?: string
  contactPhone?: string
  contactEmail?: string
  creditGrade?: string
  creditGradedAt?: string
}
interface OwnerRow { id: string; employeeName: string; responsibilityCode: string; startDate: string; endDate: string; isPrimary: boolean }
interface ChangeRow { id: string; summary: string; operatorName: string; section: string; createdAt: string }

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const canReadCorrespondence = computed(() => auth.can('mail:counterparty:read'))
const mailPage = computed(() => canReadCorrespondence.value && route.query.tab === 'mail')
const archiveTabs = computed(() => [
  { label: t('suppliers.profileTab'), active: !mailPage.value, to: { path: route.path, query: { ...route.query, tab: undefined } } },
  { label: t('suppliers.mailTab'), active: mailPage.value, to: { path: route.path, query: { ...route.query, tab: 'mail' } } },
].filter((tab) => tab.to.query.tab !== 'mail' || canReadCorrespondence.value))
const id = String(route.params.id)
const endpoint = '/suppliers/' + id
const supplier = ref<Supplier>()
const loading = ref(true)
const canMaintain = ref(false)
const canWrite = computed(() => canMaintain.value && auth.can('masterdata:supplier:write'))
const canManageOwners = ref(false)
const canEditOwners = computed(() => canWrite.value && canManageOwners.value)
const contacts = ref<SupplierContactRow[]>([])
const owners = ref<OwnerRow[]>([])
const changes = ref<ChangeRow[]>([])
const employees = ref<(OwnerCandidate & { employeeNo?: string })[]>([])
const businessOptions = ref<LookupOption[]>([])
const paymentOptions = ref<LookupOption[]>([])
const ownerOptions = ref<LookupOption[]>([])
const edit = ref(supplierProfile())
const baseline = ref(supplierProfile())
const profileError = ref('')
const savingProfile = ref(false)
const dirty = computed(() => JSON.stringify(supplierProfile(edit.value)) !== JSON.stringify(baseline.value))
const ownersOpen = ref(false)
const ownerOpen = ref(false)
const savingRelation = ref(false)
const newOwner = () => ({ employeeId: '', employeeName: '', responsibilityCode: 'PROCUREMENT', isPrimary: false, dates: [] as string[] })
const owner = reactive(newOwner())

const fullName = computed(() => locale.value === 'zh'
  ? supplier.value?.nameZh || supplier.value?.nameEn || supplier.value?.name
  : supplier.value?.nameEn || supplier.value?.nameZh || supplier.value?.name)
const displayName = computed(() => supplier.value?.shortName?.trim() || fullName.value)
const sections = computed(() => [
  { key: 'profile', label: t('suppliers.profile') },
  { key: 'contacts', label: t('suppliers.contacts') },
  { key: 'owners', label: t('suppliers.owners') },
  { key: 'credit', label: t('credit.tab') },
  { key: 'documents', label: t('suppliers.documents') },
  { key: 'changes', label: t('suppliers.changes') },
])
function optionLabel(code: string) {
  return businessRoleLabel(code, t, businessOptions.value.find(option => option.code === code)?.label || code)
}

function backToSuppliers() {
  const back = String(window.history.state?.back || '')
  if (back === '/basic/suppliers' || back.startsWith('/basic/suppliers?')) router.back()
  else void router.push('/basic/suppliers')
}

async function jump(section: unknown, behavior: ScrollBehavior = 'smooth') {
  if (typeof section !== 'string' || !sections.value.some(item => item.key === section)) return
  if (section === 'credit') { ratingOpen.value = true; return }
  if (section === 'owners') ownersOpen.value = true
  await nextTick()
  const target = document.getElementById('supplier-' + section)
  if (target instanceof HTMLDetailsElement) target.open = true
  target?.scrollIntoView({ block: 'start', behavior })
  target?.focus({ preventScroll: true })
}

watch(() => route.query.tab, section => void jump(section))

function formatTime(value: string) {
  return value ? new Date(value).toLocaleString(locale.value) : ''
}

function acceptProfile(value: Supplier) {
  supplier.value = value
  baseline.value = supplierProfile({ ...value, address: value.address || value.registeredAddress })
  cancelProfile()
}

function cancelProfile() {
  edit.value = supplierProfile(baseline.value)
  profileError.value = ''
}

async function saveProfile() {
  if (!canWrite.value || !supplier.value || !dirty.value || savingProfile.value) return
  const value = supplierProfile(edit.value)
  if (!value.nameZh.trim() && !value.nameEn.trim()) {
    profileError.value = t('suppliers.nameRequired')
    return
  }
  const current = supplier.value
  const { supplier: updated } = await persistProfile(value, current)
  if (updated) {
    acceptProfile(updated)
    ElMessage.success(t('suppliers.saved'))
    await Promise.allSettled([loadChanges()])
  }
}

async function persistProfile(value: SupplierProfile, current: Supplier) {
  savingProfile.value = true
  profileError.value = ''
  try {
    return await put<{ supplier: Supplier }>(endpoint, {
      ...value,
      // Preserve distinct legacy addresses when editing unrelated fields.
      address: value.address === baseline.value.address ? current.address || '' : value.address,
      registeredAddress: value.address === baseline.value.address || (current.address && current.address !== current.registeredAddress && value.address)
        ? current.registeredAddress || '' : value.address,
      name: value.nameZh || value.nameEn,
      country: value.countryCode === current.countryCode ? current.country : value.countryCode,
      contactName: current.contactName || '',
      contactPhone: current.contactPhone || '',
      contactEmail: current.contactEmail || '',
    }, quietErrors)
  } catch (error) {
    profileError.value = (error as Partial<Envelope<unknown>> | undefined)?.message || t('common.requestFailed')
    return { supplier: undefined }
  } finally {
    savingProfile.value = false
  }
}

async function loadContacts() {
  contacts.value = (await get<{ contacts?: SupplierContactRow[] }>(endpoint + '/contacts')).contacts || []
}

async function loadOwners() {
  owners.value = (await get<{ owners?: OwnerRow[] }>(endpoint + '/owners')).owners || []
}

async function loadChanges() {
  changes.value = (await get<{ changes?: ChangeRow[] }>(endpoint + '/changes')).changes || []
}

async function refreshRelations(load: () => Promise<void>) {
  await Promise.allSettled([load(), loadChanges()])
}

async function saveContact(id: string | undefined, contact: SupplierContact) {
  if (!canWrite.value) return
  if (id) await put(endpoint + '/contacts/' + id, { contact })
  else await post(endpoint + '/contacts', { contact })
  await refreshRelations(loadContacts)
}
async function removeContact(id: string) {
  if (!canWrite.value) return
  await del(endpoint + '/contacts/' + id)
  await refreshRelations(loadContacts)
}

function openOwner() {
  if (!canEditOwners.value) return
  Object.assign(owner, newOwner())
  ownerOpen.value = true
}

function employeeChanged(value: string) {
  owner.employeeName = employees.value.find(employee => String(employee.id) === String(value))?.name || ''
}

async function saveOwner() {
  if (!canEditOwners.value || savingRelation.value) return
  const { dates, ...fields } = owner
  savingRelation.value = true
  try {
    await post(endpoint + '/owners', { owner: { ...fields, startDate: dates?.[0] || '', endDate: dates?.[1] || '' } })
    ownerOpen.value = false
    await refreshRelations(loadOwners)
  } finally {
    savingRelation.value = false
  }
}

async function removeOwner(row: OwnerRow) {
  if (!canEditOwners.value) return
  try { await ElMessageBox.confirm(t('suppliers.confirmDeactivate')) } catch { return }
  await del(endpoint + '/owners/' + row.id)
  await refreshRelations(loadOwners)
}

const ratingOpen = ref(false)
const ratingBusy = ref(false)
async function saveRating(grade: string, basis: string) {
  if (!canWrite.value || !supplier.value || ratingBusy.value) return
  ratingBusy.value = true
  try {
    await post(endpoint + '/credit-ratings', { grade, basis })
    applyRating(grade)
    ElMessage.success(t('credit.saved'))
    await loadChanges()
  } finally { ratingBusy.value = false }
}
function applyRating(grade: string) {
  if (!supplier.value) return
  supplier.value.creditGrade = grade
  supplier.value.creditGradedAt = new Date().toISOString()
}

onMounted(async () => {
  try {
    const detail = await get<{ supplier: Supplier; canMaintain?: boolean }>(endpoint)
    canMaintain.value = detail.canMaintain !== false
    acceptProfile(detail.supplier)
    const lookups = supplierDetailLookups(get)
    void lookups.businessOptions.then(value => { businessOptions.value = value })
    void lookups.paymentOptions.then(value => { paymentOptions.value = value })
    void lookups.ownerOptions.then(value => { ownerOptions.value = value })
    void lookups.canManageOwners.then(value => { canManageOwners.value = value })
    void lookups.employees.then(value => { employees.value = value })
    await Promise.allSettled([loadContacts(), loadOwners(), loadChanges()])
    await jump(route.query.tab, 'instant')
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
:global(.el-main.content:has(> .supplier-detail)) { background:#fff; padding:0; }
.supplier-detail { background:white; padding:12px 16px; min-height:100%; box-sizing:border-box; }
.archive-nav { display:flex; gap:20px; border-bottom:1px solid var(--el-border-color-lighter); }
.archive-nav a { padding:6px 0; color:var(--el-text-color-regular); border-bottom:2px solid transparent; text-decoration:none; }
.archive-nav a[aria-current="page"] { color:var(--el-color-primary); border-color:var(--el-color-primary); font-weight:600; }
.archive-header { display:flex; flex-wrap:wrap; align-items:center; gap:8px; padding-bottom:12px; border-bottom:1px solid #dce7f4; }
.archive-header h1 { margin:0; color:#173b52; font-size:18px; }
.header-actions { margin-inline-start:auto; }
.owner-picker { width:100%; padding:3px 8px; text-align:left; background:white; border:1px solid var(--el-border-color); border-radius:4px; cursor:pointer; }
summary { cursor:pointer; color:#173b52; font-weight:600; }
details[open] summary { margin-bottom:10px; }
.detail-section { padding-block: 12px; font-size: 13px; scroll-margin-top: 82px; }
.detail-section:focus { outline: none; }
.detail-section + .detail-section { border-top: 1px solid #e4ebf3; }
.detail-section h2 { margin: 0 0 8px; color: #173b52; font-size: 14px; }
.detail-section h2 small { margin-inline-start: 4px; color: var(--el-text-color-secondary); font-weight: 400; }
.section-head { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; }
.profile-actions { display: flex; flex-wrap: wrap; justify-content: flex-end; align-items: center; gap: 8px; }
.profile-actions .el-button + .el-button { margin-left: 0; }
.error-text { margin-inline-end: auto; color: var(--el-color-danger-dark-2); font-size: 12px; }
.profile-read { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px 16px; margin: 0; }
.profile-read dt { margin-bottom: 3px; color: var(--el-text-color-secondary); font-size: 12px; }
.profile-read dd { margin: 0; white-space: pre-wrap; overflow-wrap: anywhere; }
.full-line { grid-column: 1 / -1; }
.record-list, .record-row + .record-row { border-top: 1px solid #edf0f3; }
.record-row { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.5fr) minmax(0, 1fr) max-content; align-items: start; gap: 4px 14px; padding-block: 7px; line-height: 20px; overflow-wrap: anywhere; }
.record-name, .record-detail { display: flex; flex-wrap: wrap; align-items: baseline; gap: 3px 8px; min-width: 0; }
.record-meta, .empty, .history p { color: var(--el-text-color-secondary); font-size: 12px; }
.record-action { justify-self: end; }
.empty { margin: 0; }
.history { margin: 0; padding: 4px 0 0 6px; }
.history p { margin: 3px 0 0; }
@media (max-width: 760px) { .profile-read { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 540px) {
  .profile-read { grid-template-columns: minmax(0, 1fr); }
  .detail-section { scroll-margin-top: 112px; }
  .record-row { grid-template-columns: minmax(0, 1fr) auto; gap: 3px 8px; }
  .record-row > div { grid-column: 1; }
  .record-action { grid-column: 2; grid-row: 1; }
}
</style>
