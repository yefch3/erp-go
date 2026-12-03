<template>
  <section v-if="error && visible" role="alert">{{ error }} <el-button link @click="reload">重试</el-button></section>
  <section v-if="visible && rows.length">
    <h3>{{ label }}共同负责申请</h3>
    <el-table :data="rows" size="small">
      <el-table-column prop="name" label="公司名称"/>
      <el-table-column prop="applicant" label="申请人"/>
      <el-table-column v-if="rows.some(row=>row.reason)" prop="reason" label="申请理由"/>
      <el-table-column label="申请时间"><template #default="{row}">{{ new Date(row.createdAt).toLocaleString() }}</template></el-table-column>
      <el-table-column label="处理结果"><template #default="{row}">
        {{ labels[row.status] }} {{ row.decisionReason }}
        <router-link v-if="row.status==='APPROVED' && Number(selectedId(row))>0" :to="`/basic/${kind}s/${selectedId(row)}`">打开{{ label }}</router-link>
      </template></el-table-column>
      <el-table-column v-if="tab==='pending'" label="操作"><template #default="{row}">
        <el-button link type="primary" @click="open(row)">处理申请</el-button>
      </template></el-table-column>
    </el-table>
  </section>
  <el-dialog :model-value="!!current" append-to-body :title="`处理${label}共同负责申请`" width="min(560px,95vw)" @close="current=undefined">
    <template v-if="current">
      <p>{{ current.applicant }} 申请共同负责「{{current.name}}」</p>
      <p v-if="current.reason">{{current.reason}}</p>
      <el-form label-position="top">
        <el-form-item :label="`加入的${label}档案`"><el-select v-model="supplier" placeholder="选择对应档案">
          <el-option v-for="s in current.candidates" :key="s.id" :value="s.id" :disabled="s.status!=='ACTIVE'" :label="[s.code,s.name,s.country,s.owners].filter(Boolean).join(' · ')"/>
        </el-select></el-form-item>
        <el-form-item label="处理说明（驳回时必填）"><el-input v-model="reason" type="textarea" maxlength="1000"/></el-form-item>
      </el-form>
    </template>
    <template #footer>
      <el-button :disabled="busy || !reason.trim()" @click="decide(false)">驳回</el-button>
      <el-button type="primary" :disabled="busy || !supplier" @click="decide(true)">同意加入</el-button>
    </template>
  </el-dialog>
</template>
<script setup lang="ts">
import { computed,onMounted,onUnmounted,ref,watch } from 'vue'
import { get,post,quietErrors } from '../../api'
import { useAuthStore } from '../../stores/auth'
interface Candidate {id:string;code:string;name:string;country:string;status:string;owners?:string}
interface Item {requestId:string;name:string;applicant:string;reason:string;status:string;decisionReason:string;createdAt:string;selectedCustomerId?:string;selectedSupplierId?:string;candidates?:Candidate[]}
const props=withDefaults(defineProps<{kind?:'customer'|'supplier';tab:string;version:number;keyword:string;moduleFilter:string;statusFilter:string}>(), {kind:"supplier"})
const label=computed(()=>props.kind==="customer"?"客户":"供应商")
const endpoint=computed(()=>`/${props.kind}-ownership`)
function selectedId(row:Item){return props.kind==="customer"?row.selectedCustomerId:row.selectedSupplierId}
const emit=defineEmits<{count:[number]}>()
const auth=useAuthStore()
const reviewer=computed(()=>auth.can( `masterdata:${props.kind}:approve_shared_owner`))
const pending=ref<Item[]>([]),mine=ref<Item[]>([]),current=ref<Item>()
const error=ref(''),supplier=ref(''),reason=ref(''),busy=ref(false)
const labels:Record<string,string>={PENDING:'待审批',APPROVED:'已批准',REJECTED:'已驳回'}
const visible=computed(()=>!props.moduleFilter && (props.tab==='submitted'||props.tab==='pending'&&reviewer.value))
const rows=computed(()=>(props.tab==='pending'?pending.value:mine.value).filter(row=>
 (!props.statusFilter||props.tab==='pending'||props.statusFilter===row.status) && [row.name,row.applicant,row.reason].some(v=>v.includes(props.keyword.trim()))))
let version=0
async function reload(){
  const id=++version
  try {
    const [queue,submitted]=await Promise.all([
      reviewer.value?get<{requests?:Item[]}>(endpoint.value,{review:true},quietErrors):undefined,
      props.tab==='submitted'?get<{requests?:Item[]}>(endpoint.value,{},quietErrors):undefined
    ])
    if(version!==id)return
    pending.value=queue?.requests||[]
    mine.value=submitted?.requests||[]
    emit('count',pending.value.length)
    error.value=''
  } catch {if(version===id)error.value=label.value+"共同负责申请读取失败"}
}
function open(row:Item){
  current.value=row
  const active=row.candidates?.filter(s=>s.status==='ACTIVE') || []
  supplier.value=active.length===1?active[0].id:''
  reason.value=''
}
async function decide(approve:boolean){
  if(!current.value||busy.value)return
  busy.value=true
  try{
    await post(endpoint.value+"/decision",{requestId:current.value.requestId,[props.kind==="customer"?"selectedCustomerId":"selectedSupplierId"]:supplier.value||'0',approve,reason:reason.value})
    current.value=undefined
  }finally{busy.value=false;await reload()}
}
watch(()=>[props.tab,props.version,reviewer.value],reload,{immediate:true})
let timer:ReturnType<typeof setInterval>
onMounted(()=>{timer=setInterval(()=>{if(!document.hidden)void reload()},30000)})
onUnmounted(()=>{clearInterval(timer);version++})
</script>
