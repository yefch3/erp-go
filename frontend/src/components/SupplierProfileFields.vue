<template>
  <div class="profile-fields">
    <div class="profile-grid">
      <el-form-item class="field-nameZh" :label="t('suppliers.nameZh')">
        <el-input v-model="model.nameZh" />
        <slot name="name-zh-feedback" />
      </el-form-item>
      <el-form-item class="field-shortName" :label="t('suppliers.shortName')"><el-input v-model="model.shortName" /></el-form-item>
      <el-form-item class="field-code" :label="t('suppliers.code')"><el-input :model-value="code || t('suppliers.generatedCode')" readonly /></el-form-item>
      <el-form-item class="field-country" :label="t('suppliers.country')">
        <el-select v-model="model.countryCode" filterable clearable>
          <el-option v-for="country in countries" :key="country.code" :label="country.name" :value="country.code" />
        </el-select>
      </el-form-item>
      <el-form-item class="field-owners" :label="t('suppliers.owners')"><slot name="owners" /></el-form-item>
      <el-form-item class="field-nameEn" :label="t('suppliers.nameEn')">
        <el-input v-model="model.nameEn" />
        <slot name="name-en-feedback" />
      </el-form-item>
      <el-form-item class="field-taxId" :label="t('suppliers.taxId')"><el-input v-model="model.taxId" /></el-form-item>
      <el-form-item class="field-currency" :label="t('suppliers.currency')">
        <el-select v-model="currencyCode" filterable allow-create default-first-option :placeholder="t('suppliers.currencyPlaceholder')">
          <el-option v-for="currency in ['USD', 'EUR', 'CNY', 'GBP']" :key="currency" :label="currency" :value="currency" />
        </el-select>
      </el-form-item>
      <el-form-item class="field-paymentTerm" :label="t('suppliers.paymentTerm')">
        <el-select v-model="model.paymentTerm" filterable allow-create default-first-option clearable :placeholder="t('suppliers.paymentTermPicker')">
          <el-option v-for="option in payments" :key="option.code" :label="option.label" :value="option.code" />
        </el-select>
      </el-form-item>
      <el-form-item class="field-credit" :label="t('credit.tab')">
        <el-dropdown trigger="click" :disabled="ratingDisabled" @command="selectRating">
          <button type="button" class="rating-field" :disabled="ratingDisabled" :aria-label="t('credit.tab')">
            <span>{{ grade || t('credit.neverRated') }}</span><span aria-hidden="true">▾</span>
          </button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item v-for="value in canRate ? grades : []" :key="value" :command="value">{{ value }}</el-dropdown-item>
              <el-dropdown-item v-if="!code && grade" command="clear">{{ t('suppliers.removeEntry') }}</el-dropdown-item>
              <el-dropdown-item v-if="code" command="history" :divided="canRate">{{ t('suppliers.ratingHistory') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </el-form-item>
      <el-form-item class="field-businessType" :label="t('suppliers.businessType')">
        <el-checkbox-group v-model="model.businessTypes">
          <el-checkbox v-for="option in roles" :key="option.code" :value="option.code">{{ roleLabel(option.code) }}</el-checkbox>
        </el-checkbox-group>
      </el-form-item>
      <el-form-item class="field-mainProducts" :label="t('suppliers.mainProducts')"><el-input v-model="model.mainProducts" /></el-form-item>
      <div class="profile-notes">
        <el-form-item :label="t('suppliers.profileAddress')"><el-input v-model="model.address" type="textarea" :autosize="{ minRows: 2 }" /></el-form-item>
        <el-form-item :label="t('suppliers.remark')"><el-input v-model="model.remark" type="textarea" :autosize="{ minRows: 2 }" /></el-form-item>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ElMessageBox } from 'element-plus'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { countryOptions } from '../lib/countries'
import type { LookupOption } from '../lib/supplierDetailLookups'
import type { SupplierProfile } from '../lib/supplierProfile'

const model = defineModel<SupplierProfile>({ required: true })
const props = defineProps<{ code?: string; grade?: string; basis?: string; canRate?: boolean; ratingDisabled?: boolean; businessOptions: LookupOption[]; payments: LookupOption[]; roleLabel: (role: string) => string }>()
const { t, locale } = useI18n()
const emit = defineEmits<{ rate: [grade: string, basis: string]; history: [] }>()
const grades = ['A','B','C','D']
async function selectRating(command: string) {
  if (command === 'history') { emit('history'); return }
  if (!props.canRate || props.ratingDisabled) return
  if (command === 'clear') { emit('rate', '', ''); return }
  try {
    const result = await ElMessageBox.prompt(t('credit.basis'), t('credit.tab') + ' · ' + command, {
      inputType: 'textarea', inputValue: props.basis || '',
      inputValidator: value => !!value?.trim() || t('credit.basisRequired'),
      confirmButtonText: t('common.save'), cancelButtonText: t('common.cancel'),
    })
    emit('rate', command, result.value.trim())
  } catch { /* cancelled */ }
}
const currencyCode = computed({
  get: () => model.value.currency,
  set: (value: string) => { model.value.currency = value.trim().toUpperCase() },
})
const countries = computed(() => countryOptions(locale.value))
const roles = computed(() => {
  const known = new Set(props.businessOptions.map(({ code }) => code))
  return [...props.businessOptions, ...model.value.businessTypes.filter(code => !known.has(code)).map(code => ({ code, label: code }))]
})
</script>

<style scoped>
.profile-fields { container-type: inline-size; }
.profile-grid { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 10px 12px; align-items: end; }
.profile-grid :deep(.el-form-item) { margin: 0; min-width: 0; }
.profile-grid :deep(.el-form-item__label) { height: auto; line-height: 1.25; margin-bottom: 4px; white-space: normal; overflow-wrap: anywhere; color: #526578; }
.profile-grid :deep(.el-form-item__content) { min-width: 0; }
.profile-grid :deep(.el-select) { width: 100%; }
.profile-grid :deep(.el-checkbox-group) { display: flex; flex-wrap: wrap; gap: 2px 12px; }
.profile-grid :deep(.el-checkbox) { height: auto; min-height: 24px; max-width: 100%; margin: 0; }
.profile-grid :deep(.el-checkbox__label) { white-space: normal; overflow-wrap: anywhere; }
.field-credit :deep(.el-dropdown) { width: 100%; }
.rating-field { width:100%; min-height:24px; display:flex; align-items:center; justify-content:space-between; border:1px solid var(--el-border-color); border-radius:4px; background:white; color:var(--el-text-color-regular); padding:0 8px; font:inherit; cursor:pointer; }
.profile-grid :deep(.owner-picker) { height:24px; white-space:nowrap; overflow:hidden; text-overflow:ellipsis; }
.field-mainProducts { grid-column: span 2; align-self: start; }
.field-businessType { grid-column: span 3; align-self: start; }
.profile-notes { grid-column: 1 / -1; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px 12px; }
@container (max-width: 900px) {
  .profile-grid { grid-template-columns: repeat(2,minmax(0,1fr)); }
  .field-businessType, .field-mainProducts { grid-column: 1 / -1; }
}
@container (max-width: 480px) {
  .profile-grid, .profile-notes { grid-template-columns: minmax(0, 1fr); }
}
</style>
