<template>
  <div ref="grid" :class="{'editor-scroll':editable}" class="line-scroll">
    <table class="lines" :style="layout" :class="{travel:type==='TRAVEL',editing:editable}">
      <colgroup v-if="widths.length">
        <col v-for="(width,index) in widths" :key="index" :style="{width:width+'px'}" />
      </colgroup>
      <thead><tr>
        <th class="index">#</th>
        <th v-for="(col,index) in fields" :key="col" :class="[col,{numeric:numeric.includes(col)}]">
          {{ label(col) }}
          <span v-if="editable" class="grip" tabindex="0" role="separator" aria-orientation="vertical"
            :aria-label="t('customerArchive.resizeColumn',{column:label(col)})"
            :title="t('customerArchive.resizeColumn',{column:label(col)})"
            :aria-valuenow="widths[index+1]" @pointerdown.prevent="beginResize($event,index+1)"
            @pointermove="resize" @lostpointercapture="drag=null" @dblclick="widths=[]"
            @keydown.left.prevent="nudge(index+1,-10)" @keydown.right.prevent="nudge(index+1,10)"
            @keydown.home.prevent="widths=[]" />
        </th>
        <th class="actions">{{ editable?t('common.actions'):t('workflowText.expenseReceipts') }}</th>
      </tr></thead>
      <tbody>
        <tr v-for="(line,i) in lines" :key="line.key">
          <td class="index">{{ i+1 }}</td>
          <td v-for="col in fields" :key="col" :class="[col,{numeric:numeric.includes(col)}]">
            <strong v-if="col==='subtotal'">{{ editable ? money(subtotal(type,line)) : line.subtotal }}</strong>
            <template v-else-if="col==='date'">
              <el-popover v-if="editable" trigger="click" placement="bottom-start" :width="232" :disabled="disabled">
                <template #reference>
                  <button type="button" class="cell-date" :class="{empty:!line.date}" :disabled="disabled"
                    :data-field="col" :aria-label="(i+1)+' '+label(col)" @keydown="navigate($event,i,col)">
                    <el-icon><Calendar /></el-icon>{{ dateText(line)||tr('chooseDate') }}
                  </button>
                </template>
                <div class="date-picker">
                  <label>{{ tr('dateLabel') }}
                    <input type="date" v-model="line.date" :disabled="disabled" @change="fixRange(line)" />
                  </label>
                  <label v-if="type==='TRAVEL'">{{ tr('endDate') }}
                    <input type="date" v-model="line.endDate" :min="line.date" :disabled="disabled"/>
                  </label>
                </div>
              </el-popover>
              <template v-else>{{ dateText(line) }}</template>
            </template>
            <input v-else-if="editable" :data-field="col" :value="display(line,col)" :disabled="disabled"
              :placeholder="col==='reason'?tr('optional'):numeric.includes(col)?'—':''" :aria-label="(i+1)+' '+label(col)"
              :inputmode="col==='quantity'?'numeric':numeric.includes(col)?'decimal':'text'"
              @input="line[col]=($event.target as HTMLInputElement).value"
              @focus="focusInput($event,line,col)" @blur="active=''" @keydown="navigate($event,i,col)" />
            <template v-else>{{ display(line,col)||'—' }}</template>
          </td>
          <td v-if="editable" class="tools">
            <button type="button" :title="tr('duplicate')" :aria-label="tr('duplicate')" :disabled="disabled||lines.length>=500"
              @click="emit('duplicate',i,false)"><el-icon><CopyDocument /></el-icon></button>
            <button v-if="type==='TRAVEL'" type="button" :title="tr('addReturn')" :aria-label="tr('addReturn')"
              :disabled="disabled||lines.length>=500||!line.origin.trim()||!line.destination.trim()"
              @click="emit('duplicate',i,true)"><el-icon><RefreshLeft /></el-icon></button>
            <button type="button" class="remove" :title="locked(line.key)?tr('attached'):t('common.remove')" :aria-label="t('common.remove')"
              :disabled="disabled||lines.length===1||locked(line.key)" @click="emit('remove',i)"><el-icon><Delete /></el-icon></button>
          </td>
          <td v-else>
            <a v-for="f in files?.filter(x=>x.lineKey===line.key)" :key="f.id" href="#" @click.prevent="emit('open',f)">{{ f.fileName }}</a>
          </td>
        </tr>
      </tbody>
      <tfoot><tr>
        <td colspan="2">{{ tr('total') }}</td>
        <td v-for="col in fields.slice(1)" :key="col" class="numeric">
          {{ col==='subtotal'||(type==='OTHER' && col==='other') ? lineTotal(type,lines)
            : type==='TRAVEL' && ['toll','fuel','other'].includes(col) ? columnTotal(col) : '' }}
        </td>
        <td></td>
      </tr></tfoot>
    </table>
  </div>
</template>
<script setup lang="ts">
import {computed,ref,watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {Calendar,CopyDocument,RefreshLeft,Delete} from '@element-plus/icons-vue'
import {columns,subtotal,money,cents,lineTotal,type ClaimLine} from '../lib/claimLines'
const {t}=useI18n()
const tr=(key:string)=>t('reimbursementExpense.'+key)
const props=defineProps<{type:string;lines:ClaimLine[];editable?:boolean;disabled?:boolean;files?:Record<string,any>[]}>()
const emit=defineEmits<{remove:[index:number];open:[file:Record<string,any>];duplicate:[index:number,roundTrip:boolean]}>()
const fields=computed(()=>{
  const result=columns(props.type)
  if(props.type!=='OTHER')result.splice(result.indexOf('remark'),0,'subtotal')
  return result
})
const numeric=['toll','fuel','other','quantity','price','subtotal']
const locked=(key:string)=>!!props.files?.some(f=>f.lineKey===key)
const grid=ref<HTMLDivElement>()
const widths=ref<number[]>([])
const layout=computed(()=>widths.value.length
  ? {tableLayout:'fixed' as const,width:widths.value.reduce((a,b)=>a+b,0)+'px'} : undefined)
let drag:{pointer:number;index:number;x:number;width:number}|null=null
watch(()=>props.type,()=>{widths.value=[];drag=null})
function measure(){
  if(!widths.value.length && grid.value){
    widths.value=Array.from(grid.value.querySelectorAll('thead th'),th=>th.getBoundingClientRect().width)
  }
}
function beginResize(event:PointerEvent,index:number){
  if(event.button!==0)return
  measure()
  ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
  drag={pointer:event.pointerId,index,x:event.clientX,width:widths.value[index]}
}
function setWidth(index:number,value:number){
  const col=fields.value[index-1]
  const minimum=col==='date'?165:numeric.includes(col)?80:90
  widths.value[index]=Math.min(800,Math.max(minimum,value))
}
function resize(event:PointerEvent){
  if(drag?.pointer===event.pointerId)setWidth(drag.index,drag.width+event.clientX-drag.x)
}
function nudge(index:number,delta:number){
  measure()
  setWidth(index,widths.value[index]+delta)
}
const active=ref('')
function display(line:ClaimLine,col:keyof ClaimLine){
  const value=line[col]
  if(!value || !numeric.includes(col) || col==='quantity' || active.value===line.key+col)return value
  const amount=cents(value)
  return amount<0n?value:money(amount)
}
function dateText(line:ClaimLine){
  const {date,endDate}=line
  if(props.type!=='TRAVEL'||!endDate||endDate===date)return date.replaceAll('-','/')
  const end=date.slice(0,4)===endDate.slice(0,4)?endDate.slice(5):endDate
  return date.replaceAll('-','/')+' – '+end.replaceAll('-','/')
}
function fixRange(line:ClaimLine){
  if(line.endDate<line.date)line.endDate=''
}
function focusInput(event:FocusEvent,line:ClaimLine,col:keyof ClaimLine){
  active.value=line.key+col
  const input=event.target as HTMLInputElement
  if(numeric.includes(col)){
    input.value=line[col]
    input.select()
  }
}
function focusCell(index:number,col:keyof ClaimLine){
  const row=grid.value?.querySelectorAll('tbody tr')[index]
  row?.querySelector<HTMLElement>('[data-field="'+col+'"]')?.focus()
}
defineExpose({focusCell})
function navigate(event:KeyboardEvent,index:number,col:keyof ClaimLine){
  if(event.isComposing || col==='subtotal')return
  const step=event.shiftKey?-1:1
  if(event.key==='Enter' && col!=='date'){
    event.preventDefault()
    focusCell(index+step,col)
  }
  if(event.key==='Tab'){
    const inputs=fields.value.filter(c=>c!=='subtotal')
    const next=inputs.indexOf(col)+step
    const row=index+Math.floor(next/inputs.length)
    if(row<0||row>=props.lines.length)return
    event.preventDefault()
    focusCell(row,inputs[(next+inputs.length)%inputs.length])
  }
}
function columnTotal(col:keyof ClaimLine){
  const amounts=props.lines.map(line=>cents(line[col]||'0'))
  return amounts.some(n=>n<0n)?'—':money(amounts.reduce((a,b)=>a+b,0n))
}
function label(col:string) {
  if(col==='reason')return tr(props.type==='TRAVEL'?'tripDetail':'expenseDetail')
  if (col==='other' && props.type==='OTHER') return t('supplierRecon.entryAmount')
  return tr(col==='date'?'dateLabel':col)
}
</script>
<style scoped>
.line-scroll{overflow:auto;max-height:348px;border:1px solid #d9e4ec;border-radius:7px;scroll-padding-block:38px}
.lines{width:100%;border-spacing:0;font-size:13px;color:#254059;line-height:1.4;font-variant-numeric:tabular-nums}
.lines th,.lines td{padding:7px 9px;border-bottom:1px solid #e6edf3;text-align:left;overflow-wrap:anywhere}
.lines th{background:#f3f7fb;color:#45617b;position:sticky;top:0;z-index:1;white-space:nowrap;font-weight:600}
.lines tfoot td{background:#edf7ff;color:#156396;font-weight:600;position:sticky;bottom:0;border-bottom:none}
.lines .index,.lines .actions,.lines .tools{text-align:center}
.lines .index{width:32px;color:#71879a;padding-inline:3px}
.lines .numeric{text-align:right;white-space:nowrap}
.lines .subtotal{color:#174c74;min-width:68px}
.lines .date{white-space:nowrap;width:1%}
.lines .actions{width:1%;min-width:74px}
.lines a{display:block;min-width:74px;color:var(--el-color-primary)}
.editor-scroll{max-height:none;overflow-x:auto;border-color:#c3d3df;border-radius:5px}
.editing th,.editing tbody td{border-bottom-color:#d1dfe9}
.editing th:not(:last-child),.editing tbody td:not(:last-child){border-right:1px solid #d7e3eb}
.grip{position:absolute;right:0;inset-block:0;width:8px;cursor:col-resize;touch-action:none;user-select:none}
.grip:hover,.grip:focus-visible,.grip:active{box-shadow:inset -3px 0 #3289cd}
.editing[style] th{white-space:normal}
.editing[style] .cell-date{min-width:0;white-space:normal}
.editing[style] input{min-width:0}
.lines.editing{font-size:var(--compact-list-text,12px);color:#30455b}
.editing th{background:#f3faff;color:#30455b;font-weight:600;padding-block:8px}
.editing tfoot td{background:#f3faff;color:#214461;padding-block:8px}
.editing .subtotal{color:#156396}
.editing strong{font-weight:600}
.editing .index{width:40px}
.editing tbody td{padding:0}
.editing tbody td.subtotal{padding:0 9px}
.editing tbody tr:hover{background:#f0fbf6}
.editing tbody tr:focus-within{background:#eff8ff}
.editing input,.cell-date{box-sizing:border-box;width:100%;min-width:88px;height:34px;border:0;background:transparent;padding:0 9px;font:inherit;color:inherit;outline:none;border-radius:0}
.editing .numeric input{min-width:74px;text-align:right}
.editing input:focus,.cell-date:focus{box-shadow:inset 0 0 0 1.5px #329bee;background:white}
.editing input::placeholder,.cell-date.empty{color:#98aabb}
.cell-date{cursor:pointer;display:flex;align-items:center;gap:6px;min-width:124px;white-space:nowrap}
.cell-date i{color:#7593ae}
.date-picker{display:grid;gap:10px}
.date-picker label{display:grid;gap:4px;font-size:12px}
.date-picker input{border:1px solid #9eb3c7;border-radius:5px;padding:6px;color:#244666;font:inherit}
.tools{white-space:nowrap}
.tools button{border:0;border-radius:4px;cursor:pointer;background:transparent;color:#72869b;padding:6px;font-size:15px;line-height:1;vertical-align:middle}
.tools button:hover:not(:disabled){background:#dcefff;color:#147ecc}
.tools button.remove:hover:not(:disabled){background:#ffe7e7;color:#ce4040}
.tools button:disabled{opacity:.32;cursor:not-allowed}
</style>
