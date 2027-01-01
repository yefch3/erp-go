<template>
  <div class="business-workspace business-list">
    <div class="customer-workspace">
      <el-card class="business-list-panel customer-list" shadow="never">
      <div class="business-list-toolbar customer-list-heading">
        <div class="customer-heading-text">
          <h2>{{ t('customers.listTitle') }}</h2>
          <span v-if="!loading" class="muted">{{ t('customers.resultCount', { count: total }) }}</span>
        </div>
        <div class="filters">
          <el-input
            v-model="keyword"
            size="small"
            :aria-label="t('customers.searchPlaceholder')"
            :placeholder="t('customers.searchPlaceholder')"
            clearable
            class="filter-search"
            @keyup.enter="load"
            @clear="load"
          />
          <el-select v-model="selectedCountry" size="small" class="country-select" :aria-label="t('customers.country')"
            :placeholder="t('customers.allCountryRegions')" :loading="countryLoading" @change="selectCountry">
            <el-option :label="`${t('customers.allCountryRegions')}（${countryTotal}）`" value="" />
            <el-option v-for="group in displayedCountryGroups" :key="group.code || 'none'"
              :label="`${group.code ? countryName(group.code, locale) : t('customers.unclassified')}（${Number(group.customerCount)}）`"
              :value="group.code || '__UNCLASSIFIED__'" />
          </el-select>
          <el-button size="small" :aria-expanded="moreFiltersOpen" aria-controls="customer-extra-filters" @click="moreFiltersOpen = !moreFiltersOpen">
            {{ t('customers.moreFilters') }}<span v-if="extraFilterCount" class="filter-count">({{ extraFilterCount }})</span>
            <span class="filter-arrow" aria-hidden="true">{{ moreFiltersOpen ? '▴' : '▾' }}</span>
          </el-button>
          <el-button size="small" @click="load">{{ t('common.query') }}</el-button>
          <el-button v-if="columnOrder.customized.value" size="small" link type="primary" @click="columnOrder.reset">{{ t('common.restoreColumnOrder') }}</el-button>
        </div>
        <div class="customer-heading-actions">
          <div v-if="auth.can('masterdata:customer:write')" class="customer-write-actions">
            <el-button size="small" @click="importOpen=true">{{ t('customers.bulkImport') }}</el-button>
            <el-button size="small" type="primary" @click="openCreate">{{ t('customers.create') }}</el-button>
          </div>
          <MasterDataBulkDelete entity="CUSTOMER" @deleted="changeScope" />
        </div>
      </div>
      <div v-show="moreFiltersOpen" id="customer-extra-filters" class="extra-filters">
        <el-select v-model="customerType" clearable :aria-label="t('customers.type')" :placeholder="t('customers.type')" class="filter-select" @change="changeFilters">
          <el-option v-for="option in typeOptions" :key="option.code" :label="customerTypeLabel(option.code)" :value="option.code" />
        </el-select>
        <el-select v-model="businessStatus" clearable :aria-label="t('customers.businessStatus')" :placeholder="t('customers.businessStatus')" class="filter-select" @change="changeFilters">
          <el-option :label="t('customers.statusProspect')" value="PROSPECT" />
          <el-option :label="t('customers.statusCooperating')" value="COOPERATING" />
          <el-option :label="t('customers.statusPaused')" value="PAUSED" />
          <el-option :label="t('customers.statusInactive')" value="INACTIVE" />
        </el-select>
        <el-checkbox v-model="showInactive" @change="changeScope">{{ t('customers.showInactive') }}</el-checkbox>
      </div>

      <div v-if="canManageOwners && selectedCustomers.length" class="bulk-owner-bar">
        <span>{{ $t('workflowText.selected') }} <strong>{{ selectedCustomers.length }}</strong> {{ $t('workflowText.records') }}</span>
        <el-button type="primary" @click="openBulkOwners('ADD')">{{ $t('workflowText.assignOwnersInBulk') }}</el-button>
        <el-button @click="openBulkOwners('REMOVE')">{{ $t('workflowText.removeOwnersInBulk') }}</el-button>
        <el-button link @click="clearSelection">{{ $t('masterDelete.clear') }}</el-button>
      </div>

      <el-table ref="customerTable" class="business-list-table customer-table" :data="customers" @sort-change="listSort.change" v-loading="loading" @selection-change="selectedCustomers=$event" @row-click="handleCustomerRowClick">
        <el-table-column v-if="canManageOwners" type="selection" width="48" class-name="customer-selection-column" label-class-name="customer-selection-column" />
        <el-table-column :prop="column.key" :sortable="!['actions'].includes(column.key) ? 'custom' : false" v-for="column in columnOrder.columns.value" :key="column.key" :min-width="column.minWidth">
<template #header><ReorderableTableHeader :class="{ 'customer-name-heading': column.key === 'name' }" :label="column.label" :hint="t('common.dragColumnHint')" :move-left-label="t('common.moveColumnLeft')" :move-right-label="t('common.moveColumnRight')" :can-move-left="!!layoutTenant && columnOrder.canMoveLeft(column.key)" :can-move-right="!!layoutTenant && columnOrder.canMoveRight(column.key)" @move-left="columnOrder.moveBy(column.key, -1)" @move-right="columnOrder.moveBy(column.key, 1)" /></template>
<template #default="{ row }">
<template v-if="column.key === 'name'">
            <button class="customer-list-identity" type="button" :title="row.name" @click.stop="openDetail(row)">
              <strong>{{ customerListName(row) }}</strong>
              <span>{{ row.code }}</span>
            </button>
          </template>
<template v-if="column.key === 'country'"><span>{{ customerCountryLabel(row) }}</span></template>
<template v-if="column.key === 'type'">{{ customerTypeLabel(row.customerType, row.businessStatus) }}</template>
<template v-if="column.key === 'contact'"><span :class="{ muted: !row.primaryContactName }">{{ row.primaryContactName || t('customers.contactUnset') }}</span></template>
<template v-if="column.key === 'owners'"><span :class="{ muted: !row.owners?.length }">{{ customerOwnersLabel(row) }}</span></template>
<template v-if="column.key === 'status'"><el-tag :type="row.status === 'ACTIVE' ? 'success' : 'info'" size="small">{{ row.status === 'ACTIVE' ? t('common.active') : t('common.inactive') }}</el-tag></template>
<template v-if="column.key === 'actions'">
            <el-dropdown v-if="auth.can('masterdata:customer:write')" trigger="click" @command="handleRowCommand(row, $event)">
              <el-button link type="primary" @click.stop>{{ t('common.more') }}</el-button>
              <template #dropdown><el-dropdown-menu>
                <el-dropdown-item command="view">{{ t('customers.viewDetails') }}</el-dropdown-item>
                <el-dropdown-item v-if="canDelete && row.status === 'ACTIVE'" command="delete" class="danger-action">{{ t('common.delete') }}</el-dropdown-item>
                <el-dropdown-item v-if="row.status !== 'ACTIVE'" command="activate">{{ t('common.activate') }}</el-dropdown-item>
              </el-dropdown-menu></template>
            </el-dropdown>
            <el-button v-else link type="primary" @click.stop="openDetail(row)">{{ t('common.view') }}</el-button>
          </template>
</template></el-table-column>
      </el-table>

      <div v-loading="loading" class="customer-cards">
        <article v-for="row in customers" :key="row.id" class="customer-card" tabindex="0" @click="openDetail(row)" @keyup.enter="openDetail(row)">
          <div class="customer-card__head">
            <div class="customer-card__identity"><strong :title="row.name">{{ customerListName(row) }}</strong><span>{{ row.code }}</span></div>
            <el-tag :type="row.status === 'ACTIVE' ? 'success' : 'info'" size="small">{{ row.status === 'ACTIVE' ? t('common.active') : t('common.inactive') }}</el-tag>
          </div>
          <div class="customer-card__summary">
            <span>{{ customerCountryLabel(row) }}</span>
            <span>{{ customerTypeLabel(row.customerType, row.businessStatus) }}</span>
          </div>
          <dl class="customer-card__facts">
            <div><dt>{{ t('customers.primaryContact') }}</dt><dd>{{ row.primaryContactName || t('customers.contactUnset') }}</dd></div>
            <div><dt>{{ t('customers.owners') }}</dt><dd>{{ customerOwnersLabel(row) }}</dd></div>
          </dl>
          <el-dropdown v-if="auth.can('masterdata:customer:write')" class="customer-card__actions" trigger="click" @command="handleRowCommand(row, $event)">
            <el-button link type="primary" @click.stop>{{ t('common.more') }}</el-button>
            <template #dropdown><el-dropdown-menu>
              <el-dropdown-item command="view">{{ t('customers.viewDetails') }}</el-dropdown-item>
              <el-dropdown-item v-if="canDelete && row.status === 'ACTIVE'" command="delete" class="danger-action">{{ t('common.delete') }}</el-dropdown-item>
                <el-dropdown-item v-if="row.status !== 'ACTIVE'" command="activate">{{ t('common.activate') }}</el-dropdown-item>
            </el-dropdown-menu></template>
          </el-dropdown>
        </article>
        <el-empty v-if="!loading && !customers.length" :description="t('customers.title')" />
      </div>

      <el-pagination
        class="pager"
        layout="total, sizes, prev, pager, next"
        :total="total"
        :page-size="pageSize"
        :page-sizes="[20,50,100]"
        :current-page="page"
        @size-change="changePageSize"
        @current-change="changePage"
      />
      </el-card>
    </div>

    <CreateCustomerDialog v-if="auth.can('masterdata:customer:write')" v-model:open="dialogOpen" :can-manage-owners="canManageOwners" @created="onCreated" />
    <ImportCustomersDialog v-model:open="importOpen" @imported="changeScope" />
    <BulkOwnerDialog v-model:open="bulkOwnerOpen" entity-type="customer" :action="bulkOwnerAction" :selected-ids="selectedCustomers.map(row=>row.id)" @saved="bulkOwnersSaved" />
  </div>
</template>

<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import { uiText } from '../i18n'
import MasterDataBulkDelete from '../components/MasterDataBulkDelete.vue'
import ReorderableTableHeader from "../components/ReorderableTableHeader.vue"
import { useTableColumnOrder } from "../composables/useTableColumnOrder"
import { computed, onMounted, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { del, get, post } from '../api'
import { countryName } from '../lib/countries'
import { useAuthStore } from '../stores/auth'
import { promptActivationReason } from '../lib/masterDataLifecycle'
import CreateCustomerDialog from '../components/CreateCustomerDialog.vue'
import ImportCustomersDialog from '../components/ImportCustomersDialog.vue'
import BulkOwnerDialog from '../components/masterdata/BulkOwnerDialog.vue'

const listSort = useTableSort(() => { page.value = 1; void load() })

interface Contact {
  name: string
  title: string
  email: string
  phone: string
  isPrimary: boolean
}
interface Customer {
  id: string
  code: string
  name: string
  country: string
  countryCode: string
  address: string
  currency: string
  paymentTerm: string
  remark: string
  status: string
  contacts: Contact[]
  shortName?: string
  englishName?: string
  customerType?: string
  businessStatus?: string
  timezone?: string
  primaryContactName?: string
  owners?: { employeeName: string }[]
}
interface OptionItem { code: string; label: string }
interface CountryGroup { code: string; customerCount: string }

const { t, te, locale } = useI18n()
const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const canDelete = ref(false)
const canManageOwners = ref(false)
const layoutTenant = ref('')
const columnOrder = useTableColumnOrder(() => `tenant:${layoutTenant.value}:customer-list`, () => [
  { key: 'name', label: t('customers.name'), minWidth: 215 },
  { key: 'country', label: t('customers.countryRegion'), minWidth: 145 },
  { key: 'type', label: t('customers.type'), minWidth: 145 },
  { key: 'contact', label: t('customers.primaryContact'), minWidth: 160 },
  { key: 'owners', label: t('customers.owners'), minWidth: 170 },
  { key: 'status', label: t('common.status'), minWidth: 92 },
  { key: 'actions', label: t('common.actions'), minWidth: 108 },
])
const customers = ref<Customer[]>([])
const countryGroups = ref<CountryGroup[]>([])
const typeOptions = ref<OptionItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(100)
const customerTable = ref<any>()
const selectedCustomers = ref<Customer[]>([])
const bulkOwnerOpen = ref(false)
const bulkOwnerAction = ref<'ADD'|'REMOVE'>('ADD')
const keyword = ref('')
const showInactive = ref(false)
const loading = ref(false)
const countryLoading = ref(false)
const selectedCountry = ref('')
const customerType = ref('')
const businessStatus = ref('')
const moreFiltersOpen = ref(false)
const extraFilterCount = computed(() => Number(Boolean(customerType.value)) + Number(Boolean(businessStatus.value)) + Number(showInactive.value))
const importOpen = ref(false)
const dialogOpen = ref(false)
const countryTotal = computed(() => countryGroups.value.reduce(
  (total, group) => total + Number(group.customerCount), 0,
))
const displayedCountryGroups = computed(() => [...countryGroups.value].sort((a, b) => {
  if (!a.code) return 1
  if (!b.code) return -1
  return countryName(a.code, locale.value).localeCompare(countryName(b.code, locale.value), locale.value)
}))
let listGeneration = 0
async function load() {
  const generation = ++listGeneration

  clearSelection()
  loading.value = true
  try {
    const data = await get<{ customers: Customer[]; meta: { total: string } }>('/customers', {
      ...listSort.params(), page: page.value, page_size: pageSize.value, keyword: keyword.value,
      status: showInactive.value ? 'ALL' : '',
      country_code: selectedCountry.value,
      customer_type: customerType.value,
      business_status: businessStatus.value,
    })
    if (generation !== listGeneration) return;
    customers.value = data.customers
    total.value = Number(data.meta.total)
  } finally {
    if (generation === listGeneration) loading.value = false
  }
}

async function loadCountryGroups() {
  countryLoading.value = true
  try {
    const data = await get<{ countries: CountryGroup[] }>('/customers/countries', {
      status: showInactive.value ? 'ALL' : '',
    })
    countryGroups.value = data.countries ?? []
  } finally {
    countryLoading.value = false
  }
}

function selectCountry(code: string) {
  selectedCountry.value = code
  page.value = 1
  void load()
}

function changeScope() {
  page.value = 1
  Promise.all([load(), loadCountryGroups()])
}
function changeFilters(){page.value=1;load()}
function onCreated(id?: string) {
  if (id) router.push(`/basic/customers/${id}`)
  else changeScope()
}
function openDetail(row:Customer){router.push(`/basic/customers/${row.id}`)}
function customerListName(row: Customer) { return row.shortName?.trim() || row.name }
function handleCustomerRowClick(row:Customer,column:any){if(column?.type==='selection')return;openDetail(row)}
function clearSelection(){selectedCustomers.value=[];customerTable.value?.clearSelection()}
function openBulkOwners(action:'ADD'|'REMOVE'){bulkOwnerAction.value=action;bulkOwnerOpen.value=true}
async function bulkOwnersSaved(){clearSelection();await load()}
function changePage(p:number){page.value=p;void load()}
function changePageSize(size:number){pageSize.value=size;page.value=1;void load()}
function handleRowCommand(row: Customer, command: string) {
  if (command === 'view') openDetail(row)
  else if (command === 'delete') void deleteCustomer(row)
  else if (command === 'activate') void activate(row)
}
function customerTypeLabel(code?: string, businessStatus?: string) {
  // The list can classify an untyped prospect without changing the editable customer profile.
  if (!code && businessStatus === 'PROSPECT') code = 'PROSPECT'
  const key = `customerArchive.customerTypeOptions.${code}`
  if (code && te(key)) return t(key)
  return typeOptions.value.find(option => option.code === code)?.label || code || '—'
}

function customerCountryLabel(row: Customer) {
  return row.countryCode ? countryName(row.countryCode, locale.value) : row.country || t('customers.countryUnset')
}

function customerOwnersLabel(row: Customer) {
  const names = row.owners?.map(owner => owner.employeeName) || []
  return names.length ? new Intl.ListFormat(locale.value).format(names) : t('customers.ownersUnset')
}

function openCreate() {
  dialogOpen.value = true
}

watch(() => [route.query.create, auth.can('masterdata:customer:write')], ([create, canWrite]) => {
  if (create !== '1' || !canWrite) return
  openCreate()
  const query = { ...route.query }
  delete query.create
  void router.replace({ query })
}, { immediate: true })

async function deleteCustomer(row: Customer) {
  if (!canDelete.value) return
  try {
    await ElMessageBox.confirm(t('customers.deleteConfirm'), t('customers.deleteTitle'), {
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel'),
      type: 'warning',
    })
  } catch { return }
  await del(`/customers/${row.id}`, { reason: uiText('customers.deleteTitle') })
  ElMessage.success(t('customers.deleted'))
  changeScope()
}

async function activate(row: Customer) {
  const reason = await promptActivationReason(row.name, t)
  await post(`/customers/${row.id}/activate`, { reason })
  ElMessage.success(t('customers.activated'))
  await Promise.all([load(), loadCountryGroups()])
}

onMounted(async () => {
  const access = await get<{ canDelete: boolean; canManageOwners:boolean; tenantId: string }>('/customers/access')
  canDelete.value = access.canDelete; canManageOwners.value=Boolean(access.canManageOwners); layoutTenant.value = String(access.tenantId)
  await Promise.all([load(), loadCountryGroups()])
  const { options = [] } = await get<{ options: OptionItem[] }>('/options', { category: 'CUSTOMER_TYPE' })
  typeOptions.value = [{ code: 'PROSPECT', label: '' }, ...options.filter(option => option.code !== 'PROSPECT')]
})
</script>

<style scoped>
.customer-list { min-width: 0; }
.customer-list :deep(.el-card__body) { padding: 12px 14px; }
.customer-list-heading,
.customer-heading-text,
.customer-heading-actions,
.customer-write-actions,
.filters,
.extra-filters,
.bulk-owner-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.customer-list-heading {
  column-gap: 12px;
  margin-bottom: 10px;
}
.customer-heading-text { gap: 6px; white-space: nowrap; }
.customer-heading-text h2 { margin: 0; font-size: 16px; }
.customer-heading-text span { font-size: 12px; }
.customer-heading-actions { justify-content: flex-end; margin-inline-start: auto; gap: 10px; }
.customer-list-heading :deep(.el-button) { height: 28px; padding: 0 9px; font-size: 12px; }
.customer-list-heading :deep(.el-input__wrapper),
.customer-list-heading :deep(.el-select__wrapper) { min-height: 28px; font-size: 12px; }
.customer-heading-actions :deep(.el-button + .el-button),
.filters :deep(.el-button + .el-button),
.bulk-owner-bar :deep(.el-button + .el-button) { margin-left: 0; }
.filters { max-width: 100%; }
.filter-search { width: 168px; max-width: 100%; }
.country-select { width: 148px; max-width: 100%; }
.filter-count { margin-inline-start: 4px; color: var(--el-color-primary); }
.filter-arrow { margin-inline-start: 4px; }
.extra-filters {
  padding: 8px 10px;
  margin-bottom: 10px;
  background: #f8fafc;
  border-radius: 6px;
}
.filter-select { width: min(210px, 100%); }
.bulk-owner-bar {
  padding: 7px 10px;
  margin-bottom: 10px;
  border: 1px solid var(--el-color-primary-light-7);
  border-radius: 8px;
  background: var(--el-color-primary-light-9);
}
.bulk-owner-bar span { margin-inline-end: auto; color: var(--el-text-color-regular); }
.customer-table { width: 100%; --el-table-row-hover-bg-color: var(--el-fill-color-light); }
.customer-table :deep(.el-table__row) { cursor: pointer; }
.customer-table :deep(th.el-table__cell) { height: 36px; padding: 4px 0; font-size: 12px; }
.customer-table :deep(td.el-table__cell) { padding: 6px 0; font-size: 12px; }
.customer-table :deep(.customer-selection-column > .cell) { display: flex; justify-content: center; }
.customer-table :deep(.reorderable-table-header) { padding-inline: 20px; }
.customer-table :deep(.column-move) { width: 18px; height: 18px; }
.customer-table :deep(.column-move--left) { left: 0; }
.customer-table :deep(.column-move--right) { right: 0; }
.customer-table :deep(.column-label) { white-space: normal; line-height: 1.25; }
.customer-name-heading :deep(.column-label) { margin-inline-end: auto; }
.customer-list-identity {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  width: 100%;
  min-width: 0;
  gap: 1px;
  padding: 0;
  border: 0;
  background: transparent;
  text-align: left;
  cursor: pointer;
}
.customer-list-identity strong,
.customer-list-identity span {
  max-width: 100%;
  overflow: hidden;
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.customer-list-identity strong { color: var(--el-color-primary); font-size: 13px; }
.customer-list-identity span { color: var(--el-text-color-secondary); font-size: 11px; }
.muted { color: var(--el-text-color-secondary); }
.customer-cards { display: none; }
.pager { margin-top: 8px; justify-content: flex-end; }
@media (max-width: 480px) {
  .customer-heading-actions { justify-content: flex-start; margin-inline-start: 0; }
  .pager { justify-content: center; }
  .pager :deep(.el-pagination__total) { display: none; }
}
</style>
