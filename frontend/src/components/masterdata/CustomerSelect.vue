<template>
  <el-select
    :model-value="modelValue"
    filterable
    clearable
    remote
    remote-show-suffix
    default-first-option
    :remote-method="load"
    :loading="loading"
    :placeholder="placeholder || t('common.selectCustomer')"
    style="width:100%"
    @focus="load('')"
    @update:model-value="change"
  >
    <el-option v-for="item in options" :key="item.id" :value="item.id" :label="customerOptionLabel(item)" />
    <template v-if="search.trim()" #footer>
      <SupplierNameCheck kind="customer" :name="search" selecting @choose="item => selectExisting(item.id)" />
      <el-button v-if="auth.can('masterdata:customer:write')" link @click="startCreate">{{ $t('workflowText.findOrCreateCustomer') }}</el-button>
    </template>
  </el-select>
  <CreateCustomerDialog v-if="creating" v-model:open="creating" selecting :initial-name="initialName" :can-manage-owners="false" @created="selectExisting" />
</template>
<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import CreateCustomerDialog from '../CreateCustomerDialog.vue'
import SupplierNameCheck from './SupplierNameCheck.vue'
import { useAuthStore } from '../../stores/auth'
import { get } from '../../api'
import { customerOptionLabel } from '../../lib/customerDisplay'
export interface CustomerOption { id:string; code:string; name:string; shortName:string; status:string }
const props=defineProps<{modelValue:string|number;placeholder?:string}>()
const emit=defineEmits<{ 'update:modelValue':[string|number]; selected:[CustomerOption|undefined] }>()
const {t}=useI18n();const loading=ref(false);const options=ref<CustomerOption[]>([])
const auth=useAuthStore()
const search=ref(''), initialName=ref(''), creating=ref(false)
function startCreate(){initialName.value=search.value.trim();creating.value=true}
async function selectExisting(id?:string){
  if (!id) return
  const {customer}=await get<{customer:CustomerOption}>('/customers/'+id)
  if (customer.status!=='ACTIVE') return
  options.value=[customer,...options.value.filter(item=>item.id!==customer.id)]
  change(customer.id)
}
// 公共选择器只读取可用客户，停用资料不会进入新业务单据。
let latestSearch = 0
async function load(keyword = '') {
  const request = ++latestSearch
  search.value = keyword
  loading.value = true
  try {
    const { customers = [] } = await get<{customers?:CustomerOption[]}>('/customers', {page:1, page_size:100, keyword, status:'ACTIVE'})
    if (request !== latestSearch) return
    const selected = options.value.find(row => row.id === String(props.modelValue))
    options.value = selected && !customers.some(row => row.id === selected.id) ? [selected, ...customers] : customers
  } finally {
    if (request === latestSearch) loading.value = false
  }
}
function change(value:string|number){emit('update:modelValue',value);emit('selected',options.value.find(item=>String(item.id)===String(value)))}
onMounted(()=>load())
</script>
