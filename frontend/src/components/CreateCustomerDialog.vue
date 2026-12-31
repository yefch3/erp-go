<template>
  <el-dialog
    :model-value="open" @update:model-value="emit('update:open', $event)" :title="$t('customers.create')" class="create-customer-dialog" width="min(1540px, 96vw)" top="4vh"
    append-to-body :close-on-click-modal="false" :close-on-press-escape="!saving" :before-close="confirmClose"
  >
    <div ref="scrollArea" class="create-scroll">
      <section id="new-customer-profile" class="create-section">
        <el-form label-position="left" size="small" :disabled="saving" @submit.prevent>
          <div class="basic-fields" :class="{ 'stacked-labels': locale !== 'zh' }">
            <el-form-item :label="$t('customerArchive.code')" style="grid-area: code"><el-input v-model="profile.code" :disabled="locked" maxlength="50" :placeholder="$t('orders.autoCode')" /></el-form-item>
            <el-form-item :label="$t('customerArchive.countryRegion')" style="grid-area: countryRegion"><el-select v-model="profile.countryCode" :disabled="locked" filterable clearable><el-option v-for="country in countries" :key="country.code" :label="country.name" :value="country.code" /></el-select></el-form-item>
            <el-form-item :label="$t('customerArchive.owner')" style="grid-area: owner"><el-popover trigger="click" width="min(460px, 90vw)">
                <template #reference><el-button class="owner-trigger">{{ auth.employeeName }}{{ owners.length ? ' +' + owners.length : '' }} ▾</el-button></template>
                <div class="owner-popover">
                  <div class="section-heading">
                    <strong>{{ auth.employeeName }} {{ $t('workflowText.primarySalesContact') }}</strong>
                    <el-button v-if="canChooseEmployees" link type="primary" :loading="loadingEmployees" @click="addOwner">{{ $t('customerArchive.addOwner') }}</el-button>
                  </div>

                  <fieldset v-for="(row, index) in owners" :key="row.key" :disabled="row.saved">
                    <legend>{{ $t('customerArchive.owner') }} {{ index + 1 }}</legend>
                    <div class="owner-fields">
                      <el-form-item :label="$t('managerReport.employee')" required>
                        <el-select v-model="row.data.employeeId" :disabled="row.saved" filterable>
                          <el-option v-for="person in employees" :key="person.id" :value="String(person.id)" :label="person.name + (person.departmentName ? ' · ' + person.departmentName : '')" />
                        </el-select>
                      </el-form-item>
                      <el-form-item :label="$t('workflowText.responsibilities')" required>
                        <el-select v-model="row.data.responsibilityCode" :disabled="row.saved">
                          <el-option v-for="item in responsibilityOptions" :key="item.code" :value="item.code" :label="customerOptionLabel('ownerRoles', item)" />
                        </el-select>
                      </el-form-item>
                      <el-form-item :label="$t('receivableDue.effectiveDate')">
                        <el-date-picker v-model="row.data.startDate" :disabled="row.saved" value-format="YYYY-MM-DD" />
                      </el-form-item>
                      <el-form-item :label="$t('customerArchive.toDate')">
                        <el-date-picker v-model="row.data.endDate" :disabled="row.saved" value-format="YYYY-MM-DD" />
                      </el-form-item>
                      <div class="row-actions">
                        <el-checkbox :model-value="row.data.isPrimary" :disabled="row.saved" @change="setPrimary(owners, row, $event === true)">{{ $t('customerArchive.primaryOwner') }}</el-checkbox>
                        <el-button v-if="!row.saved" link type="danger" @click="owners.splice(index, 1)">{{ $t('quality.removeFile') }}</el-button>
                        <span v-else class="saved-mark">{{ $t('inquiryWorkspace.quotes.saved') }}</span>
                      </div>
                    </div>
                  </fieldset>
                </div>
              </el-popover></el-form-item>
            <el-form-item :label="$t('customerArchive.name')" style="grid-area: name" required><el-input v-model="profile.name" :disabled="locked" maxlength="200" /><SupplierNameCheck ref="companyNameCheck" v-if="open && !locked" kind="customer" :name="profile.name.trim()" :selecting="selecting" @choose="useExisting" /></el-form-item>
            <el-form-item :label="$t('customerArchive.shortName')" style="grid-area: shortName"><el-input v-model="profile.shortName" :disabled="locked" maxlength="100" /></el-form-item>
            <el-form-item :label="$t('customerArchive.companyPhone')" style="grid-area: companyPhone"><el-input v-model="company.companyPhone" :disabled="basicSaved" maxlength="50" /></el-form-item>
            <el-form-item :label="$t('customerArchive.address')" style="grid-area: address"><el-input v-model="company.address" :disabled="basicSaved" maxlength="500" /></el-form-item>
            <el-form-item :label="$t('customerArchive.postalCode')" style="grid-area: postalCode"><el-input v-model="company.postalCode" :disabled="basicSaved" maxlength="30" /></el-form-item>
            <el-form-item :label="$t('customerArchive.faxNumber')" style="grid-area: faxNumber"><el-input v-model="company.faxNumber" :disabled="basicSaved" maxlength="50" /></el-form-item>
            <el-form-item :label="$t('customerArchive.companyEmail')" style="grid-area: companyEmail"><el-input v-model="company.companyEmail" :disabled="basicSaved" maxlength="200" /></el-form-item>
            <el-form-item :label="$t('customerArchive.website')" style="grid-area: website"><el-input v-model="profile.website" :disabled="locked" /></el-form-item>
            <el-form-item v-for="field in archiveFields" :key="field.area" :label="$t('customerArchive.' + field.area)" :style="{ gridArea: field.area }">
              <el-input v-model="archiveDraft[field.label]" :disabled="basicSaved" maxlength="500" />
            </el-form-item>
            <el-form-item :label="$t('customerArchive.createdAt')" style="grid-area: created"><el-input :model-value="$t('workflowText.generatedOnSave')" readonly /></el-form-item>
            <el-form-item :label="$t('customerArchive.archiveCreator')" style="grid-area: archiveCreator"><el-input v-model="company.archiveCreator" :disabled="basicSaved" maxlength="100" /></el-form-item>
            <el-form-item :label="$t('customerArchive.industry')" style="grid-area: industry"><el-input v-model="profile.industry" :disabled="locked" /></el-form-item>
            <el-form-item :label="$t('customerArchive.source')" style="grid-area: source"><el-select v-model="profile.source" :disabled="locked" filterable clearable><el-option v-for="item in options.sources" :key="item.code" :label="customerOptionLabel('sourceOptions', item)" :value="item.code" /></el-select></el-form-item>
            <el-form-item :label="$t('customerArchive.customerType')" style="grid-area: customerType"><el-select v-model="profile.customerType" :disabled="locked" filterable clearable><el-option v-for="item in options.customerTypes" :key="item.code" :label="te('customerArchive.customerTypeOptions.' + item.code) ? t('customerArchive.customerTypeOptions.' + item.code) : item.label" :value="item.code" /></el-select></el-form-item>
            <el-form-item :label="$t('customerArchive.creditGrade')" style="grid-area: creditGrade"><el-select v-model="company.creditGrade" :disabled="basicSaved" filterable clearable><el-option v-for="grade in ['A', 'B', 'C', 'D']" :key="grade" :value="grade" /></el-select></el-form-item>
            <el-form-item :label="$t('customerArchive.taxId')" style="grid-area: taxId"><el-input v-model="profile.taxId" :disabled="locked" /></el-form-item>
            <el-form-item :label="$t('customerArchive.remark')" style="grid-area: remark"><el-input v-model="profile.remark" :disabled="locked" type="textarea" :rows="2" /></el-form-item>
            <el-form-item :label="$t('customerArchive.englishName')" style="grid-area: englishName"><el-input v-model="profile.englishName" :disabled="locked" /><SupplierNameCheck ref="englishNameCheck" v-if="open && !locked && profile.englishName.trim() !== profile.name.trim()" kind="customer" :name="profile.englishName.trim()" :selecting="selecting" @choose="useExisting" /></el-form-item>
            <el-form-item :label="$t('customerArchive.businessStatus')" style="grid-area: businessStatus"><el-select v-model="profile.businessStatus" :disabled="locked"><el-option :label="$t('customerArchive.PROSPECT')" value="PROSPECT" /><el-option :label="$t('customerArchive.COOPERATING')" value="COOPERATING" /><el-option :label="$t('customerArchive.PAUSED')" value="PAUSED" /><el-option :label="$t('customerArchive.INACTIVE')" value="INACTIVE" /></el-select></el-form-item>
          </div>
        </el-form>
      </section>
      <section id="new-customer-contacts" class="create-section">
        <CustomerContactsEditor :contacts="contactRows" :can-write="!saving && !onlyFilesPending" draft :save-row="stageContact" :delete-row="removeContact" />
      </section>
      <el-form size="small" :disabled="saving" @submit.prevent>
        <section id="new-customer-documents" class="create-section">
          <div class="section-heading">
            <h3>{{ $t('customerArchive.attachments') }} <span v-if="files.length" class="attachment-count">{{ files.length }} {{ $t('workflowText.files') }}</span></h3>
            <el-button plain type="primary" @click="fileInput?.click()">{{ $t('inquiryWorkspace.quotes.addAttachment') }}</el-button>
            <input ref="fileInput" type="file" multiple hidden @change="selectFiles" />
          </div>
          <p v-if="!files.length" class="muted">{{ $t('workflowText.setAReminderDateForEachAttachment') }}</p>
          <p v-else class="muted">{{ $t('workflowText.optionalAReminderWillAppearInMy') }}</p>
          <div
            v-for="(row, index) in files"
            :id="'new-customer-file-' + row.key"
            :key="row.key"
            class="upload-row"
            :class="{ 'upload-row--new': recentFileKeys.has(row.key) && !row.saved }"
          >
            <span class="filename">{{ row.data.file.name }}</span>
            <div class="attachment-reminder">
              <label :for="'customer-attachment-date-' + row.key">{{ $t('suppliers.reminderDate') }}</label>
              <el-date-picker
                :id="'customer-attachment-date-' + row.key"
                v-model="row.data.reminderDate"
                :disabled="row.saved"
                :placeholder="$t('workflowText.selectDate')"
                value-format="YYYY-MM-DD"
              />
            </div>
            <span v-if="row.data.error" class="error-text">{{ row.data.error }}</span>
            <span v-if="row.saved" class="saved-mark">{{ $t('workflowText.uploaded') }}</span>
            <el-button v-else link type="danger" @click="files.splice(index, 1)">{{ $t('quality.removeFile') }}</el-button>
          </div>
        </section>
      </el-form>
    </div>
    <template #footer>
      <div class="create-footer">
        <p class="error-text" role="status">{{ saveError }}</p>
        <el-button :disabled="saving" @click="confirmClose(() => emit('update:open', false))">{{ locked ? $t('inquiryWorkspace.offer.closeSpecification') : $t('masterDelete.close') }}</el-button>
        <el-button type="primary" :loading="saving" @click="save">{{ submitLabel }}</el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { customerOptionLabel } from '../lib/presetLabels'
import { uiText } from '../i18n'
import { computed, nextTick, reactive, ref, shallowRef, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { get, http, post, put, quietErrors } from '../api'
import SupplierNameCheck from './masterdata/SupplierNameCheck.vue'
import CustomerContactsEditor from './CustomerContactsEditor.vue'
import { archiveFields } from '../lib/customerArchive'
import { countryName, countryOptions } from '../lib/countries'
import { customerContactInput, validateCustomerContact, validateCustomerProfile } from '../lib/customerForms'
import { announceReminderChanged } from '../lib/homeReminders'
import { newIdempotencySession, withIdempotency } from '../lib/idempotency'
import { confirmPossibleDuplicates, type DuplicateCandidate } from '../lib/masterDataDuplicates'
import { useAuthStore } from '../stores/auth'

const props = defineProps<{ open: boolean; canManageOwners: boolean; selecting?:boolean; initialName?:string }>()
const emit = defineEmits<{ 'update:open': [open: boolean]; created: [id?: string] }>()
const { t, te, locale } = useI18n()
const auth = useAuthStore()

const emptyProfile = () => ({
  code: '', name: '', shortName: '', englishName: '', countryCode: '', timezone: '',
  businessStatus: 'PROSPECT', customerType: '', source: '', industry: '', website: '',
  primaryLanguage: '', tags: [] as string[], remark: '', registeredName: '', registrationNo: '',
  taxId: '', currency: 'USD',
  paymentTerm: '', creditCurrency: '', creditStatus: 'NORMAL',
})
const emptyCompany = () => ({ archiveCreator: '', companyPhone: '', faxNumber: '', companyEmail: '', creditGrade: '', address: '', postalCode: '' })
const profile = reactive(emptyProfile())
const company = reactive(emptyCompany())
const archiveDraft = reactive<Record<string,string>>({})
const newOwner = () => ({ employeeId: '', responsibilityCode: 'SALES', isPrimary: false, startDate: '', endDate: '' })

let nextRowKey = 0
function pending<T>(data: T) {
  return { data, saved: false, key: ++nextRowKey, session: newIdempotencySession() }
}
type Pending<T> = ReturnType<typeof pending<T>>
type ContactInput = ReturnType<typeof customerContactInput>
const contacts = ref<Pending<ContactInput>[]>([])
const contactRows = computed(() => contacts.value.map(row => ({ ...row.data, id: String(row.key), status: 'ACTIVE', saved: row.saved })))
function stageContact(id: string | null, contact: ContactInput) {
  const row = contacts.value.find(item => String(item.key) === id)
  if (contact.isPrimary) contacts.value.forEach(item => { item.data.isPrimary = false })
  if (row) row.data = contact
  else contacts.value.push(pending(contact))
}
function removeContact(id: string) {
  contacts.value = contacts.value.filter(row => String(row.key) !== id)
}
const owners = ref<Pending<ReturnType<typeof newOwner>>[]>([])
const files = ref<Pending<{ file: File; reminderDate: string; error: string }>[]>([])
const recentFileKeys = ref(new Set<number>())

interface Option { code: string; label: string }
interface Employee { id: string | number; name: string; departmentName?: string }
const options = reactive({ customerTypes: [] as Option[], sources: [] as Option[], responsibilities: [] as Option[] })
const responsibilityOptions = computed(() => options.responsibilities.length ? options.responsibilities : [{ code: 'SALES', label: uiText('customerArchive.ownerRoles.SALES') }])
const countries = computed(() => countryOptions(locale.value))
const canReadEmployees = computed(() => auth.can('iam:employee:read'))
const canChooseEmployees = computed(() => canReadEmployees.value || props.canManageOwners)
const employees = ref<Employee[]>([])
const loadingEmployees = ref(false)
const fileInput = ref<HTMLInputElement>()
const scrollArea = ref<HTMLElement>()
const customerId = ref('')
const locked = computed(() => Boolean(customerId.value))
const saving = ref(false)
const basicSaved = ref(false)
const checkedDuplicates = ref(false)
const onlyFilesPending = ref(false)
const saveError = ref('')
const submitLabel = computed(() => onlyFilesPending.value ? uiText('workflowText.retryAttachments') : locked.value ? uiText('suppliers.retrySave') : uiText('workflowText.saveCustomer'))
const createSession = newIdempotencySession()
const basicSession = newIdempotencySession()
const createSnapshot = shallowRef<ReturnType<typeof primaryFields>>()

function resetForm() {
  Object.assign(profile, emptyProfile())
  Object.assign(company, emptyCompany())
  company.archiveCreator = auth.employeeName
  for (const field of archiveFields) archiveDraft[field.label] = ''
  contacts.value = []
  owners.value = []
  files.value = []
  recentFileKeys.value.clear()
  customerId.value = ''
  basicSaved.value = false
  checkedDuplicates.value = false
  onlyFilesPending.value = false
  saveError.value = ''
  createSnapshot.value = undefined
  for (const session of [createSession, basicSession]) session.reset()
}

async function loadOptions() {
  const categories = {
    customerTypes: 'CUSTOMER_TYPE', sources: 'CUSTOMER_SOURCE',
    responsibilities: 'CUSTOMER_OWNER_RESPONSIBILITY',
  } as const
  await Promise.allSettled((Object.keys(categories) as (keyof typeof categories)[]).map(async (key) => {
    options[key] = (await get<{ options: Option[] }>('/options', { category: categories[key] })).options || []
  }))
}
watch(() => props.open, (open) => {
  if (!open) return
  resetForm()
  profile.name = props.initialName || ''
  void loadOptions()
  void nextTick(() => scrollArea.value?.scrollTo({ top: 0 }))
}, { immediate: true })

const companyNameCheck = ref<InstanceType<typeof SupplierNameCheck>>()
const englishNameCheck = ref<InstanceType<typeof SupplierNameCheck>>()

function useExisting(item: {id:string}) {
  emit('update:open', false)
  emit('created', item.id)
}

function jump(section: string) {
  scrollArea.value?.querySelector('#new-customer-' + section)?.scrollIntoView({ block: 'start', behavior: 'smooth' })
}
async function addOwner() {
  if (loadingEmployees.value) return
  if (!employees.value.length) {
    loadingEmployees.value = true
    try {
      const res = canReadEmployees.value
        ? await get<{ employees: Employee[] }>('/employees', { page: 1, page_size: 200, employment_status: 'ACTIVE' })
        : await get<{ employees: Employee[] }>('/customers/owner-options')
      employees.value = res.employees || []
    } catch {
      return
    } finally {
      loadingEmployees.value = false
    }
  }
  if (props.open) owners.value.push(pending(newOwner()))
}
function setPrimary<T extends { isPrimary: boolean }>(rows: Pending<T>[], row: Pending<T>, checked: boolean) {
  if (checked) {
    for (const other of rows) {
      other.data.isPrimary = false
    }
  }
  row.data.isPrimary = checked
}
async function selectFiles(event: Event) {
  const input = event.target as HTMLInputElement
  const added = []
  for (const file of Array.from(input.files || [])) {
    if (!file.size || file.size > 10 * 1024 * 1024) {
      ElMessage.warning(file.name + uiText('workflowText.isEmptyOrExceeds10MB'))
      continue
    }
    added.push(pending({ file, reminderDate: '', error: '' }))
  }
  input.value = ''
  if (!added.length) return
  files.value.push(...added)
  recentFileKeys.value = new Set(added.map((row) => row.key))
  ElMessage.success(uiText('workflowText.added') + added.length + uiText('workflowText.filesToUploadAfterSaving'))
  await nextTick()
  scrollArea.value?.querySelector('#new-customer-file-' + added[0].key)?.scrollIntoView({ block: 'start' })
}
function validate(): boolean {
  const report = (section: string, message: string) => {
    saveError.value = message
    jump(section)
    return false
  }
  if (!profile.name.trim()) return report('profile', uiText('customerArchive.nameRequired'))
  const profileError = validateCustomerProfile(profile)
  if (profileError) return report('profile', t('customers.' + profileError))
  if (company.companyEmail.trim() && validateCustomerContact({ name: profile.name, email: company.companyEmail })) {
    return report('profile', uiText('workflowText.invalidCompanyEmail'))
  }
  const ownerKeys = new Set([auth.employeeId + ':SALES'])
  for (const row of owners.value) {
    const { employeeId, responsibilityCode, startDate, endDate } = row.data
    if (!employeeId || !responsibilityCode) return report('profile', uiText('workflowText.selectAnEmployeeAndRoleForEach'))
    if (startDate && endDate && endDate < startDate) return report('profile', uiText('workflowText.endDatePrecedesStartDate'))
    const key = employeeId + ':' + responsibilityCode
    if (ownerKeys.has(key)) return report('profile', uiText('workflowText.enterEachEmployeeRoleOnceYouAre'))
    ownerKeys.add(key)
  }
  return true
}
function primaryFields() {
  return {
    name: profile.name.trim(), countryCode: profile.countryCode,
    country: profile.countryCode ? countryName(profile.countryCode, locale.value) : '',
    address: company.address.trim(), currency: profile.currency, paymentTerm: profile.paymentTerm || '', remark: profile.remark,
  }
}
function errorText(error: unknown) {
  const response = error as { response?: { data?: { message?: string } }; message?: string }
  return response.response?.data?.message || response.message || uiText('workflowText.pleaseRetry')
}

async function saveRows<T>(rows: Pending<T>[], url: string, label: string, body: (data: T) => object) {
  for (const [index, row] of rows.entries()) {
    if (row.saved) continue
    try {
      await post(url, body(row.data), withIdempotency(row.session, quietErrors))
      row.saved = true
    } catch (error) {
      throw new Error(label + ' ' + (index + 1) + uiText('workflowText.failedToSave') + errorText(error))
    }
  }
}

async function saveDocuments(url: string) {
  for (const row of files.value) {
    if (row.saved) continue
    const { file, reminderDate } = row.data
    const body = new FormData()
    body.set('title', file.name)
    body.set('expiresOn', reminderDate || '')
    body.set('remindDays', '0')
    body.set('reminderEnabled', String(Boolean(reminderDate)))
    body.set('file', file)
    row.data.error = ''
    try {
      await http.post(url, body, withIdempotency(row.session, { ...quietErrors, timeout: 120000 }))
      row.saved = true
      announceReminderChanged()
    } catch (error) {
      row.data.error = uiText('workflowText.uploadFailed') + errorText(error)
    }
  }
}

async function save() {
  if (saving.value || !auth.can('masterdata:customer:write') || !validate()) return
  saving.value = true
  saveError.value = ''
  try {
    if (!customerId.value) {
      const matches = await Promise.all([companyNameCheck.value?.lookup(), englishNameCheck.value?.lookup()])
      if (matches.some(match => match?.exists)) {
        saveError.value = uiText('workflowText.companyAlreadyRegisteredSeeTheMessageBelow')
        return
      }
    }
    if (!customerId.value && !checkedDuplicates.value) {
      const { candidates } = await get<{ candidates: DuplicateCandidate[] }>('/customers/duplicates', {
        name: profile.name.trim(), email: contacts.value.find((row) => row.data.isPrimary)?.data.email || contacts.value[0]?.data.email,
        tax_id: profile.taxId.trim() || undefined,
      })
      try {
        await confirmPossibleDuplicates(candidates || [], t)
      } catch {
        return
      }
      checkedDuplicates.value = true
    }
    if (!customerId.value) {
      const main = primaryFields()
      const { customer } = await post<{ customer: { id: string } }>('/customers', {
        ...profile, ...main, creditLimitMinor: '0',
      }, withIdempotency(createSession, quietErrors))
      customerId.value = customer.id
      createSnapshot.value = main
    }

    const url = '/customers/' + customerId.value
    const main = createSnapshot.value!
    if (!basicSaved.value) {
      const customFields = Object.fromEntries(Object.entries(archiveDraft).map(([key, value]) => [key, value.trim()]).filter(([, value]) => value))
      const { basic } = await put<{ basic: { customFields?: Record<string,string> } }>(url + '/basic', { basic: {
        ...company, code: profile.code, name: main.name, shortName: profile.shortName,
        countryRegion: main.country, countryCode: main.countryCode, customFields,
        customerType: profile.customerType, source: profile.source,
      } }, withIdempotency(basicSession, quietErrors))
      if (Object.entries(customFields).some(([key, value]) => basic.customFields?.[key] !== value)) {
        throw new Error(uiText('workflowText.someAdditionalDetailsWereNotSaved'))
      }
      basicSaved.value = true
    }
    await saveRows(contacts.value, url + '/contacts', uiText('inquiryWorkspace.detail.contact'), contact => ({ contact }))
    await saveRows(owners.value, url + '/owners', uiText('customerArchive.owner'), (data) => ({
      owner: { ...data, startDate: data.startDate || '', endDate: data.endDate || '' },
    }))

    await saveDocuments(url + '/documents')
    const failures = files.value.filter((row) => !row.saved).length
    if (failures) {
      onlyFilesPending.value = true
      saveError.value = uiText('workflowText.customerSaved') + failures + uiText('workflowText.uploadsFailedRetryHere')
      jump('documents')
      return
    }
    emit('created', customerId.value)
    emit('update:open', false)
    ElMessage.success(t('customers.created'))
  } catch (error) {
    if (!customerId.value && error && (error as { response?: { status?: number } }).response?.status === 400) {
      checkedDuplicates.value = false
    }
    saveError.value = (customerId.value ? uiText('workflowText.customerCreatedSaveTheRemainingDetails') : uiText('workflowText.couldNotSaveCustomer')) + errorText(error)
  } finally {
    saving.value = false
  }
}

async function confirmClose(done: () => void) {
  if (saving.value) return
  if (customerId.value) {
    try {
      await ElMessageBox.confirm(uiText('suppliers.closePartial'), uiText('workflowText.closeNewCustomerForm'), {
        type: 'warning', confirmButtonText: uiText('inquiryWorkspace.offer.closeSpecification'), cancelButtonText: uiText('workflowText.continueEditing'),
      })
    } catch {
      return
    }
    emit('created')
  }
  done()
}
</script>

<style scoped src="./customerArchiveGrid.css"></style>
<style scoped>
.basic-fields:not(.stacked-labels) :deep(.el-form-item) {
  grid-template-columns: min(84px, 42%) minmax(0, 1fr);
}
.basic-fields:not(.stacked-labels) :deep(.el-form-item__label) {
  height: auto;
  min-height: 24px;
  line-height: 18px;
  align-items: center;
}
.basic-fields.stacked-labels :deep(.el-form-item) {
  grid-template-columns: minmax(0, 1fr);
  align-content: start;
}
.basic-fields.stacked-labels :deep(.el-form-item__label) {
  height: auto;
  line-height: 18px;
  padding: 0 0 3px;
  overflow-wrap: anywhere;
}
.create-scroll {
  max-height: calc(92dvh - 118px);
  overflow: auto;
  padding-inline: 2px 12px;
}
.create-section { padding: 14px 0 4px; scroll-margin-top: 62px; }
.create-section + .create-section { border-top: 1px solid #dce7f4; }
.create-section h3 { margin: 0 0 9px; font-size: 16px; color: #173b52; }
.section-heading { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; }
.owner-fields { display: grid; grid-template-columns: repeat(2, minmax(0,1fr)); gap: 8px; }
.owner-popover { max-height: 55vh; overflow: auto; }
.owner-trigger { width: 100%; justify-content: flex-start; overflow: hidden; }
fieldset { min-width: 0; margin: 0 0 12px; padding: 8px 12px 0; border: 1px solid #dce7f4; border-radius: 6px; }
legend { padding-inline: 5px; font-size: 13px; color: #205573; }
.row-actions, .upload-row, .create-footer { display: flex; align-items: center; gap: 8px; }
.row-actions { flex-wrap: wrap; }
.attachment-count { margin-inline-start: 6px; color: var(--el-text-color-secondary); font-size: 13px; font-weight: 400; }
.upload-row {
  flex-wrap: wrap;
  min-height: 36px;
  margin-bottom: 6px;
  padding: 4px 8px;
  border-radius: 5px;
  scroll-margin-top: 76px;
}
.upload-row--new { background: #edf6fb; }
.upload-row .filename { min-width: min(240px, 100%); overflow-wrap: anywhere; }
.attachment-reminder { display: flex; align-items: center; flex-wrap: wrap; gap: 4px 8px; }
.attachment-reminder label { color: var(--el-text-color-regular); font-size: 13px; }
.attachment-reminder :deep(.el-date-editor) { width: 150px; }
.create-footer { justify-content: flex-end; flex-wrap: wrap; }
.create-footer .el-button + .el-button { margin-left: 0; }
.create-footer p { flex: 1 1 240px; margin: 0; text-align: start; }
.muted { margin: 0 0 10px; color: var(--el-text-color-secondary); font-size: 13px; }
.error-text { font-size: 13px; color: var(--el-color-danger-dark-2); }
.saved-mark { font-size: 12px; color: var(--el-color-success-dark-2); }
</style>
