<template>
  <section v-loading="loading" class="customer-basic">
    <el-form :label-position="locale === 'zh' ? 'left' : 'top'" :label-width="locale === 'zh' ? 'auto' : undefined" size="small" :disabled="busy || loading || saving" @submit.prevent="emit('submit')">
      <div class="basic-fields" :class="{ 'labels-above': locale !== 'zh' }">
        <el-form-item
          v-for="field in fields"
          :key="field.key"
          :label="t('customerArchive.' + field.key)"
          :required="canWrite && field.key === 'name'"
          :error="fieldErrors[field.key]"
          :style="{ gridArea: field.key }"
        >
          <div v-if="!canWrite || field.key === 'code' || !loaded" class="basic-value" :class="{ 'customer-code': field.key === 'code' }" :title="form[field.key]">
            {{ displayValue(field.key) || '—' }}
          </div>
          <el-select v-else-if="field.key === 'countryRegion'" v-model="form.countryRegion" filterable clearable allow-create default-first-option :placeholder="t('customerArchive.select')">
            <el-option v-for="country in countries" :key="country.code" :label="country.name" :value="country.value" />
          </el-select>
          <el-select v-else-if="field.key === 'customerType' || field.key === 'source'" v-model="form[field.key]" filterable clearable allow-create default-first-option :placeholder="t('customerArchive.select')">
            <el-option v-for="option in field.key === 'source' ? sources : customerTypes" :key="option.code" :label="optionLabel(field.key, option)" :value="option.code" />
          </el-select>
          <el-select v-else-if="field.key === 'creditGrade'" v-model="form.creditGrade" clearable :placeholder="t('customerArchive.notSet')">
            <el-option v-for="grade in ['A', 'B', 'C', 'D']" :key="grade" :label="grade" :value="grade" />
          </el-select>
          <el-input
            v-else
            v-model="form[field.key]"
            :maxlength="field.max"
            @input="delete fieldErrors[field.key]"
          />
        </el-form-item>
        <el-form-item v-for="field in archiveFields" :key="field.area" :label="t('customerArchive.' + field.area)" :style="{ gridArea: field.area }">
          <el-input v-if="canWrite && loaded" v-model="archiveDraft[field.label]" maxlength="500" />
          <span v-else class="basic-value">{{ archiveDraft[field.label] || '—' }}</span>
        </el-form-item>
        <el-form-item :label="t('customerArchive.createdAt')" style="grid-area: created">
          <span class="basic-value">{{ createdAt ? new Date(createdAt).toLocaleString(locale) : '—' }}</span>
        </el-form-item>
        <slot />
      </div>
      <p v-if="saveError" class="basic-error" role="alert">{{ saveError }}</p>
    </el-form>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { get, put, quietErrors, type Envelope } from '../api'
import { COUNTRY_CODES, countryName, countryOptions } from '../lib/countries'
import { resolveImportedCountry } from '../lib/customerImport'
import { archiveFields } from '../lib/customerArchive'

const { t, te, locale } = useI18n()
type Option = { code: string; label: string }
const countries = computed(() => countryOptions(locale.value).map(country => ({
  ...country,
  value: matchingCountry.value === country.code && form.countryRegion ? form.countryRegion : countryName(country.code, 'zh-CN'),
})))
const props = defineProps<{ customerId: string; canWrite: boolean; busy?: boolean; customerTypes: Option[]; sources: Option[] }>()
const emit = defineEmits<{ submit: []; "saving-change": [saving: boolean] }>()

const archiveDraft = reactive<Record<string,string>>({})
const archiveSaved = ref<Record<string,string>>({})
const createdAt = ref('')
const archiveChanges = computed(() => Object.fromEntries(archiveFields
  .filter(({label}) => (archiveDraft[label] || '') !== (archiveSaved.value[label] || ''))
  .map(({label}) => [label, archiveDraft[label].trim()])))
const fields = [
  { key: 'code', max: 50 },
  { key: 'countryRegion', max: 100 },
  { key: 'name', max: 200 },
  { key: 'shortName', max: 100 },
  { key: 'customerType', max: 50 },
  { key: 'source', max: 50 },
  { key: 'archiveCreator', max: 100 },
  { key: 'creditGrade', max: 32 },
  { key: 'postalCode', max: 30 },
  { key: 'companyPhone', max: 50 },
  { key: 'faxNumber', max: 50 },
  { key: 'companyEmail', max: 200 },
  { key: 'address', max: 500 },
] as const

type FieldKey = (typeof fields)[number]['key']
type BasicData = Partial<Record<FieldKey | 'countryCode' | 'addressState', string>> & { customFields?: Record<string,string> }

const form = reactive<BasicData>({})
const matchingCountry = computed(() => {
  const raw = form.countryRegion || ''
  if (!raw) return ''
  const { countryCode, state } = resolveImportedCountry(raw)
  return !state && COUNTRY_CODES.includes(countryCode) ? countryCode : ''
})
function optionLabel(field: 'customerType' | 'source', option: Option) {
  const key = `customerArchive.${field}Options.${option.code}`
  return locale.value !== 'zh' && te(key) ? t(key) : option.label
}
function displayValue(key: FieldKey) {
  const value = form[key]
  if (key === 'countryRegion' && matchingCountry.value) return countryName(matchingCountry.value, locale.value)
  if (key === 'customerType' || key === 'source') {
    const option = (key === 'source' ? props.sources : props.customerTypes).find(item => item.code === value)
    if (option) return optionLabel(key, option)
  }
  return value
}
const baseline = ref<BasicData>({})
const fieldErrors = reactive<Partial<Record<FieldKey, string>>>({})
const saveError = ref('')
const loading = ref(false)
const saving = ref(false)
const loaded = ref(false)
const endpoint = computed(() => '/customers/' + props.customerId + '/basic')
const dirty = computed(() => loaded.value && (Object.keys(archiveChanges.value).length > 0 || fields.some(({ key }) => (form[key] || '') !== (baseline.value[key] || ''))))

function applyBasic(data: BasicData, preserveEdits: boolean) {
  const next = { ...data }
  if (!next.countryRegion && next.countryCode) next.countryRegion = countryName(next.countryCode, 'zh-CN')
  for (const { key } of fields) {
    if (!preserveEdits || (form[key] || '') === (baseline.value[key] || '')) form[key] = next[key] || ''
  }
  const extra = next.customFields || {}
  for (const {label} of archiveFields) {
    if (!preserveEdits || (archiveDraft[label] || '') === (archiveSaved.value[label] || '')) archiveDraft[label] = extra[label] || ''
  }
  archiveSaved.value = extra
  createdAt.value = extra['建档时间'] || ''
  baseline.value = next
  loaded.value = true
}

function reset() {
  applyBasic(baseline.value, false)
  for (const { key } of fields) delete fieldErrors[key]
  saveError.value = ''
}

async function load() {
  loading.value = true
  try {
    const { basic } = await get<{ basic?: BasicData }>(endpoint.value)
    applyBasic(basic ?? {}, true)
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!props.canWrite || props.busy || loading.value || saving.value || !dirty.value) return
  saveError.value = ''
  if (!form.name?.trim()) {
    fieldErrors.name = t('customerArchive.nameRequired')
    return
  }

  const regionChanged = form.countryRegion !== (baseline.value.countryRegion || '')
  const region = regionChanged
    ? resolveImportedCountry(form.countryRegion || '')
    : { countryCode: baseline.value.countryCode || '', state: baseline.value.addressState || '' }
  const countryCode = /^[A-Z]{2}$/.test(region.countryCode) ? region.countryCode : ''
  const changes = archiveChanges.value
  const body = { ...form, countryCode, addressState: region.state, customFields: changes }
  saving.value = true
  emit("saving-change", true)
  try {
    const { basic } = await put<{ basic: BasicData }>(endpoint.value, { basic: body }, quietErrors)
    if (Object.entries(changes).some(([label, value]) => (basic.customFields?.[label] || '') !== value)) {
      saveError.value = t('customerArchive.extraSaveFailed')
      return
    }
    applyBasic(basic, false)
    ElMessage.success(t('customerArchive.basicSaved'))
  } catch (error) {
    const failure = error as Partial<Envelope<unknown>> | undefined
    saveError.value = (failure?.success === false && failure.message) || t('customerArchive.basicSaveFailed')
    if (failure?.code === 'MD_COMPANY_EMAIL_INVALID') fieldErrors.companyEmail = saveError.value
  } finally {
    saving.value = false
    emit("saving-change", false)
  }
}

onMounted(load)
defineExpose({ load, save, reset, dirty })
</script>

<style scoped src="./customerArchiveGrid.css"></style>
<style scoped>
.customer-basic { container-type: inline-size; }
.labels-above :deep(.el-form-item) { grid-template-columns: minmax(0, 1fr); }
.labels-above :deep(.el-form-item__label) {
  height: auto;
  line-height: 1.25;
  margin-bottom: 4px;
  white-space: normal;
  overflow-wrap: anywhere;
}
.basic-fields:not(.labels-above) :deep(.el-form-item__label) {
  height: auto;
  min-height: 24px;
  line-height: 1.25;
  align-items: center;
  white-space: normal;
  overflow-wrap: anywhere;
}
.basic-fields:not(.labels-above) :deep(.el-form-item__label-wrap) { min-width: 0; }
@container (max-width: 800px) {
  .basic-fields {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    grid-template-areas: "name shortName" "code countryRegion" "owner owner" "companyPhone postalCode" "address address" "faxNumber companyEmail" "website backupEmail" "otherMethod interests" "created archiveCreator" "nature industry" "source customerType" "creditGrade importedCreditGrade" "bank account" "taxId mnemonic" "englishName businessStatus" "remark remark";
  }
}
</style>
