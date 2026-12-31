<template>
  <div v-if="result?.exists" class="name-check" role="status">
    <template v-if="result.accessible?.length">
      {{ $t('workflowText.youAlreadyHaveARecordForThis') }}
      <el-button v-for="item in result.accessible" :key="item.id" link type="primary"
        :disabled="selecting && item.status !== 'ACTIVE'" @click="emit('choose', item)">
        {{ selecting ? $t('workflowText.select') : $t('workflowText.open') }} {{ item.code }} · {{ item.name }}
      </el-button>
    </template>
    <template v-else>
      {{ $t('workflowText.thisCompanyIsAlreadyRegistered') }}
      <span v-if="result.pending"> {{ $t('workflowText.requestedTrackUnderMyTodosMyRequests') }} <el-button link @click="lookup()">{{ $t('platform.dlRefresh') }}</el-button></span>
      <el-button v-else link type="primary" :loading="sending" @click="apply">{{ $t('workflowText.requestSharedOwnership') }}</el-button>
    </template>
  </div>
</template>
<script setup lang="ts">
import { ref, watch } from 'vue'
import { get, post } from '../../api'

interface Match { id:string; name:string; code:string; status:string }
interface Result { exists:boolean; pending:boolean; accessible?:Match[] }
const props=defineProps<{name:string; selecting?:boolean; kind?:"customer"|"supplier"}>()
const emit=defineEmits<{choose:[Match]}>()
const result=ref<Result>()
const sending=ref(false)
let generation=0
async function lookup(name=props.name) {
  const current=++generation
  const data=name.trim() ? await get<Result>(`/${props.kind || 'supplier'}s/name-match`,{name}) : undefined
  if(current===generation && props.name===name) result.value=data
  return data
}
watch(()=>props.name, (name,_,cleanup)=>{
  generation++
  result.value=undefined
  const timer=setTimeout(()=>{void lookup(name).catch(()=>{})},350)
  cleanup(()=>clearTimeout(timer))
},{immediate:true})
async function apply(){
  if (sending.value || !result.value || result.value.pending) return
  const name=props.name
  sending.value=true
  try {
    await post(`/${props.kind || 'supplier'}-ownership`,{name})
    if(props.name===name && result.value) {
      generation++
      result.value.pending=true
    }
  } finally {sending.value=false}
}
defineExpose({lookup})
</script>
<style scoped>.name-check{font-size:13px;padding:4px 0;color:var(--el-text-color-regular)}</style>
