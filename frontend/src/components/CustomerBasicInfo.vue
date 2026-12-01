<template>
  <section v-loading="loading" class="customer-basic">
    <el-form label-position="left" label-width="auto" size="small" :disabled="busy || loading || saving" @submit.prevent="emit('submit')">
      <div class="basic-fields">
        <el-form-item
          v-for="field in fields"
          :key="field.key"
          :label="field.label"
          :required="canWrite && field.key === 'name'"
          :error="fieldErrors[field.key]"
          :style="{ gridArea: field.key }"
        >
          <div v-if="!canWrite || field.key === 'code' || !loaded" class="basic-value" :class="{ 'customer-code': field.key === 'code' }" :title="form[field.key]">
            {{ form[field.key] || '—' }}
          </div>
          <el-select v-else-if="field.key === 'countryRegion'" v-model="form.countryRegion" filterable clearable allow-create default-first-option>
            <el-option v-for="country in countries" :key="country.code" :label="country.name" :value="country.name" />
          </el-select>
          <el-select v-else-if="field.key === 'customerType' || field.key === 'source'" v-model="form[field.key]" filterable clearable allow-create default-first-option>
            <el-option v-for="option in field.key === 'source' ? sources : customerTypes" :key="option.code" :label="option.label" :value="option.code" />
          </el-select>
          <el-select v-else-if="field.key === 'creditGrade'" v-model="form.creditGrade" clearable placeholder="未设置">
            <el-option v-for="grade in ['A', 'B', 'C', 'D']" :key="grade" :label="grade" :value="grade" />
          </el-select>
          <el-input
            v-else
            v-model="form[field.key]"
            :maxlength="field.max"
            @input="delete fieldErrors[field.key]"
          />
        </el-form-item>
        <el-form-item v-for="field in archiveFields" :key="field.area" :label="field.label" :style="{ gridArea: field.area }">
          <el-input v-if="canWrite && loaded" v-model="archiveDraft[field.label]" maxlength="500" />
          <span v-else class="basic-value">{{ archiveDraft[field.label] || '—' }}</span>
        </el-form-item>
        <el-form-item label="建档时间" style="grid-area: created">
          <span class="basic-value">{{ createdAt ? new Date(createdAt).toLocaleString('zh-CN') : '—' }}</span>
        </el-form-item>
        <slot />
      </div>
      <p v-if="saveError" class="basic-error" role="alert">{{ saveError }}</p>
    </el-form>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { get, put, quietErrors, type Envelope } from '../api'
import { countryName, countryOptions } from '../lib/countries'
import { resolveImportedCountry } from '../lib/customerImport'

type Option = { code: string; label: string }
const countries = countryOptions("zh-CN")
const props = defineProps<{ customerId: string; canWrite: boolean; busy?: boolean; customerTypes: Option[]; sources: Option[] }>()
const emit = defineEmits<{ submit: []; "saving-change": [saving: boolean] }>()

const archiveFields = [
  { area: 'backupEmail', label: '备用邮箱' }, { area: 'otherMethod', label: '其他方式' },
  { area: 'interests', label: '感兴趣产品' }, { area: 'nature', label: '经济性质' },
  { area: 'importedCreditGrade', label: '客户信用等级' }, { area: 'bank', label: '开户行' },
  { area: 'account', label: '银行账户' }, { area: 'mnemonic', label: '助记符' },
]
const archiveDraft = reactive<Record<string,string>>({})
const archiveSaved = ref<Record<string,string>>({})
const createdAt = ref('')
const archiveChanges = computed(() => Object.fromEntries(archiveFields
  .filter(({label}) => (archiveDraft[label] || '') !== (archiveSaved.value[label] || ''))
  .map(({label}) => [label, archiveDraft[label].trim()])))
const fields = [
  { key: 'code', label: '客户代码', max: 50 },
  { key: 'countryRegion', label: '所属地区', max: 100 },
  { key: 'name', label: '客户名称', max: 200 },
  { key: 'shortName', label: '客户简称', max: 100 },
  { key: 'customerType', label: '客户类型', max: 50 },
  { key: 'source', label: '客户来源', max: 50 },
  { key: 'archiveCreator', label: '建档人', max: 100 },
  { key: 'creditGrade', label: '客户等级', max: 32 },
  { key: 'postalCode', label: '邮政编码', max: 30 },
  { key: 'companyPhone', label: '公司电话', max: 50 },
  { key: 'faxNumber', label: '传真号码', max: 50 },
  { key: 'companyEmail', label: '电子信箱', max: 200 },
  { key: 'address', label: '通信地址', max: 500 },
] as const

type FieldKey = (typeof fields)[number]['key']
type BasicData = Partial<Record<FieldKey | 'countryCode' | 'addressState', string>> & { customFields?: Record<string,string> }

const form = reactive<BasicData>({})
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
    fieldErrors.name = '请填写客户名称'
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
      saveError.value = '服务器未保存扩展资料，请重试。'
      return
    }
    applyBasic(basic, false)
    ElMessage.success('基本资料已保存')
  } catch (error) {
    const failure = error as Partial<Envelope<unknown>> | undefined
    saveError.value = (failure?.success === false && failure.message) || '基本资料保存失败，请重试。'
    if (failure?.code === 'MD_COMPANY_EMAIL_INVALID') fieldErrors.companyEmail = saveError.value
  } finally {
    saving.value = false
    emit("saving-change", false)
  }
}

onMounted(load)
defineExpose({ load, save, reset, dirty })
</script>

<style scoped>
.basic-fields {
  display: grid;
  grid-template-columns: minmax(0, 1.12fr) minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1.1fr) minmax(0, 1fr);
  grid-template-areas:
    "code countryRegion owner name shortName"
    "companyPhone address address postalCode faxNumber"
    "companyEmail website backupEmail otherMethod interests"
    "created archiveCreator nature industry source"
    "customerType creditGrade importedCreditGrade bank bank"
    "taxId account account mnemonic ."
    "remark remark remark englishName businessStatus";
  gap: 6px 12px;
}
.basic-fields :deep(.el-form-item) { margin: 0; min-width: 0; display: grid; grid-template-columns: min(70px, 38%) minmax(0, 1fr); align-items: start; }
.basic-fields :deep(.el-form-item__label-wrap) { margin: 0 !important; display: flex; justify-content: flex-start; }
.basic-fields :deep(.el-form-item__label) { color: #526578; padding-right: 6px; font-size: 12px; }
.basic-fields :deep(.el-form-item__content) { min-width: 0; }
.basic-value, .basic-fields :deep(.archive-value) { width: 100%; box-sizing: border-box; min-height: 24px; padding: 2px 7px; border: 1px solid #dce5ed; border-radius: 3px; line-height: 18px; overflow-wrap: anywhere; white-space: pre-wrap; }
.basic-fields :deep(.el-form-item.is-error) { margin-bottom: 14px; }
.basic-value.customer-code { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; font-variant-numeric: tabular-nums; }
.basic-fields :deep(.el-select) { width: 100%; }
.basic-error { color: var(--el-color-danger); }
@media (max-width: 800px) {
  .basic-fields { grid-template-columns: repeat(2,minmax(0,1fr)); grid-template-areas: "code countryRegion" "owner owner" "name shortName" "companyPhone postalCode" "address address" "faxNumber companyEmail" "website backupEmail" "otherMethod interests" "created archiveCreator" "nature industry" "source customerType" "creditGrade importedCreditGrade" "bank account" "taxId mnemonic" "englishName businessStatus" "remark remark"; }
}
</style>
