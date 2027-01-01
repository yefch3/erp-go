<template>
  <div class="product-toolbar" :class="{'product-toolbar--compact':compact}">
    <el-input v-model="search" :placeholder="t('inquiryProducts.search')" clearable @input="page=1" />
    <div class="product-summary"><span><b>{{ products.length }}</b> {{ t('inquiryProducts.items') }}</span><span>{{ t('inquiryProducts.totalDemand') }} <b>{{ productTotal(products,'quantity','unit') }}</b></span><span v-if="!combineQuantity||productTotal(products,'weight')!=='—'">{{ t('inquiryProducts.totalWeight') }} {{ productTotal(products,'weight') }}</span><span v-if="!combineQuantity||productTotal(products,'volume')!=='—'">{{ t('inquiryProducts.totalVolume') }} {{ productTotal(products,'volume') }}</span></div>
    <div v-if="$slots.actions" class="product-toolbar__actions"><slot name="actions"/></div>
  </div>
  <div v-if="editable" class="product-fill-toolbar">
    <span>{{ t('inquiryProducts.fillHint') }}</span>
    <template v-if="selectedRows.length>1">
      <strong>{{ t('inquiryProducts.selectedCells', { count: selectedRows.length }) }}</strong>
      <button type="button" class="fill-down-action" @click="fillDownSelection">{{ t('inquiryProducts.fillDownAction') }}</button>
    </template>
    <button v-if="undoBatch" type="button" class="undo-fill" @click="undoLastFill">{{ t('inquiryProducts.undoFill') }}</button>
  </div>
  <div ref="gridElement" class="product-grid" :class="{'product-grid--compact':compact}" @keydown="onGridKeydown">
    <table :style="{width:`max(100%, ${tableWidth}px)`}">
      <colgroup>
        <col v-if="cargoIds" style="width:56px" />
        <col v-for="field in tableFields" :key="field.fieldKey" :style="{width:`${columnWidths[field.fieldKey]}px`}" />
        <col v-if="editable" style="width:68px" />
      </colgroup>
      <thead>
        <tr>
          <th v-if="cargoIds" scope="col">{{t('inquiryProducts.select')}}</th>
          <th v-for="field in tableFields" :key="field.fieldKey" scope="col" :class="{'product-sticky':field.fieldKey==='product'}" :style="field.fieldKey==='product'?{left:cargoIds?'56px':'0'}:undefined" :aria-sort="editable ? undefined : productSort.direction(field.fieldKey) || 'none'">
            <button v-if="!editable" type="button" class="field-sort" @click.stop="productSort.toggle(field.fieldKey)">
              {{ fieldLabel(field) }} <span :class="{ active: productSort.direction(field.fieldKey) }">{{ productSort.indicator(field.fieldKey) }}</span>
            </button>
            <template v-else>{{fieldLabel(field)}}</template><span v-if="field.isRequired && !combineQuantity" class="required-mark"> *</span></th>
          <th v-if="editable" scope="col">{{t('common.actions')}}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in visibleRows" :key="rowKey(row)">
          <td v-if="cargoIds"><el-checkbox :model-value="cargoIds.includes(row.id)" @change="choose(row.id,!!$event)" /></td>
          <td v-for="field in tableFields" :key="field.fieldKey" :data-row-key="rowKey(row)" :data-field-key="field.fieldKey" :class="{'product-sticky':field.fieldKey==='product','cell-selected':editable&&isSelected(row,field.fieldKey)}" :style="field.fieldKey==='product'?{left:cargoIds?'56px':'0'}:undefined" @pointerdown="startCellDrag($event,row,field.fieldKey)" @pointermove="moveCellDrag" @pointerup="endCellDrag" @pointercancel="cancelCellDrag" @dblclick="openCellOnDoubleClick(row,field.fieldKey)">
            <div class="product-cell">
              <template v-if="editable&&editingCell===cellKey(row,field.fieldKey)">
                <el-date-picker v-if="field.dataType==='DATE'" :ref="setEditInput" :model-value="value(row,field.fieldKey)" value-format="YYYY-MM-DD" type="date" @update:model-value="setValue(row,field.fieldKey,String($event||''))" @change="stopEditing" @blur="stopEditing"/>
                <el-input v-else :ref="setEditInput" class="inline-editor" :model-value="value(row,field.fieldKey)" :type="field.dataType==='NUMBER'?'number':multilineField(field)?'textarea':'text'" :autosize="multilineField(field)?field.fieldKey==='remarks'?{minRows:1}:{minRows:1,maxRows:8}:undefined" :aria-label="fieldLabel(field)" @update:model-value="setValue(row,field.fieldKey,String($event??''))" @blur="stopEditing" @keydown.esc="stopEditing"/>
              </template>
              <button v-else-if="editable" type="button" class="cell-preview" :class="{'cell-preview--empty':!value(row,field.fieldKey),'cell-preview--clamped':field.fieldKey==='remarks'&&!isTextExpanded(row,field.fieldKey)}" :aria-label="`${fieldLabel(field)}：${value(row,field.fieldKey)||'—'}`" @click="selectCell($event,row,field.fieldKey)">{{value(row,field.fieldKey)||'—'}}</button>
              <ComparisonSpecification v-else-if="mergedDescriptionField===field.fieldKey" class="product-description" :product-name="combineQuantity ? freightSpecification(row) : value(row,'product')" :text="productDescription(row)" :hide-name="!combineQuantity || !freightSpecification(row)"/>
              <ClampedText v-else-if="compact&&field.fieldKey==='remarks'" :text="value(row,field.fieldKey)||'—'" :lines="2"/>
              <span v-else-if="combineQuantity&&field.fieldKey==='quantity'" class="quantity-with-unit">{{ [value(row,'quantity'),value(row,'quantity_unit')].filter(Boolean).join(' ') || '—' }}</span>
              <span v-else class="cell-value" :class="{'cell-value--clamped':field.fieldKey==='remarks'&&!isTextExpanded(row,field.fieldKey)}">{{value(row,field.fieldKey)||'—'}}</span>
              <button v-if="(!compact||editable)&&field.fieldKey==='remarks'&&canExpandText(row,field.fieldKey)&&editingCell!==cellKey(row,field.fieldKey)" type="button" class="cell-expand" @click="toggleText(row,field.fieldKey)">{{isTextExpanded(row,field.fieldKey)?t('inquiryProducts.collapseText'):t('inquiryProducts.expandText')}}</button>
            </div>
          </td>
          <td v-if="editable"><el-button link type="danger" @click="$emit('remove',products.indexOf(row))">{{t('common.remove')}}</el-button></td>
        </tr>
        <tr v-if="!visibleRows.length"><td class="product-grid-empty" :colspan="tableFields.length+(cargoIds?1:0)+(editable?1:0)">{{t('inquiryProducts.empty')}}</td></tr>
      </tbody>
    </table>
  </div>
  <div class="table-footer"><el-pagination v-model:current-page="page" v-model:page-size="size" :page-sizes="[20,50,100]" :total="filtered.length" layout="total, sizes, prev, pager, next"/></div>
</template>
<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import {computed,nextTick,onBeforeUnmount,onMounted,ref,watch} from 'vue'
import {ElMessage} from 'element-plus'
import {useI18n} from 'vue-i18n'
import ClampedText from './ClampedText.vue'
import {freightSpecification} from '../lib/inquiryList'
import ComparisonSpecification from './ComparisonSpecification.vue'
import {formatProductDescription} from '../lib/productDescription'
import type {TemplateField} from '../lib/inquiryTemplates'
import {productTemplateValue,setProductTemplateValue,productTotal,type Product} from '../lib/inquiryWorkspace'
import {inquiryProductFields,planInquiryColumns} from '../lib/inquiryProductLayout'
import {fillProductColumn,firstSelectedValue,rowsBetween} from '../lib/inquiryColumnFill'
const props=defineProps<{products:Product[];editable?:boolean;cargoIds?:string[];fields?:TemplateField[];compact?:boolean;inlineDescription?:boolean;combineQuantity?:boolean}>()
const emit=defineEmits<{remove:[index:number];'update:cargoIds':[ids:string[]]}>()
const {t,te}=useI18n()
const search=ref(''),page=ref(1),size=ref(100)
const gridElement=ref<HTMLElement|null>(null),gridWidth=ref(1000)
let gridObserver:ResizeObserver|undefined
onMounted(()=>{
 if(!gridElement.value)return
 gridWidth.value=gridElement.value.clientWidth
 gridObserver=new ResizeObserver(entries=>{gridWidth.value=entries[0]?.contentRect.width||gridWidth.value})
 gridObserver.observe(gridElement.value)
})
onBeforeUnmount(()=>gridObserver?.disconnect())
const editingCell=ref(''),expandedTextCells=ref<string[]>([])
const selectedRows=ref<Product[]>([]),selectedField=ref(''),anchorRow=ref<Product|null>(null),activeRow=ref<Product|null>(null)
let cellDrag:{start:Product;key:string;initial:Product[];add:boolean;moved:boolean}|null=null
let suppressNextCellClick=false
const undoBatch=ref<{key:string;previous:{row:Product;value:string}[]}|null>(null)
let editOriginalValue=''
const rowKeys=new WeakMap<Product,string>()
let nextRowKey=0
function rowKey(row:Product){let key=rowKeys.get(row);if(!key){key=`inquiry-row-${++nextRowKey}`;rowKeys.set(row,key)}return key}
const editInput=ref<{focus:()=>void;select?:()=>void}|null>(null)
function setEditInput(instance:unknown){editInput.value=instance as {focus:()=>void;select?:()=>void}|null}
const fallbackFields:TemplateField[]=[
 {fieldKey:'product',displayName:'产品',sortOrder:1,isRequired:true,defaultValue:'',dataType:'TEXT',isCustom:false,isCore:true},
 {fieldKey:'specification',displayName:'规格',sortOrder:2,isRequired:false,defaultValue:'',dataType:'TEXT',isCustom:false,isCore:false},
 {fieldKey:'quantity',displayName:'数量',sortOrder:3,isRequired:true,defaultValue:'',dataType:'NUMBER',isCustom:false,isCore:true},
 {fieldKey:'quantity_unit',displayName:'单位',sortOrder:4,isRequired:true,defaultValue:'',dataType:'TEXT',isCustom:false,isCore:true},
 {fieldKey:'delivery',displayName:'交货要求',sortOrder:5,isRequired:false,defaultValue:'',dataType:'TEXT',isCustom:false,isCore:false},
 {fieldKey:'weight',displayName:'重量',sortOrder:6,isRequired:false,defaultValue:'',dataType:'NUMBER',isCustom:false,isCore:false},
 {fieldKey:'volume',displayName:'体积',sortOrder:7,isRequired:false,defaultValue:'',dataType:'NUMBER',isCustom:false,isCore:false},
 {fieldKey:'packaging',displayName:'包装方式',sortOrder:8,isRequired:false,defaultValue:'',dataType:'TEXT',isCustom:false,isCore:false},
 {fieldKey:'package_quantity',displayName:'包装数量',sortOrder:9,isRequired:false,defaultValue:'',dataType:'NUMBER',isCustom:false,isCore:false},
 {fieldKey:'remarks',displayName:'备注',sortOrder:10,isRequired:false,defaultValue:'',dataType:'TEXT',isCustom:false,isCore:false},
]
const allFields=computed(()=>inquiryProductFields(props.products,props.fields?.length?props.fields:fallbackFields,!!props.editable))
const mergedDescriptionField=computed(()=>{
 if((!props.compact&&!props.inlineDescription)||props.editable)return ''
 return allFields.value.some(field=>field.fieldKey==='product')
  ?'product'
  :allFields.value.find(field=>!separateDescriptionFields.has(field.fieldKey))?.fieldKey||''
})
const separateDescriptionFields=new Set(['quantity','quantity_unit','unit'])
const hasQuantity=computed(()=>allFields.value.some(field=>field.fieldKey==='quantity'))
const displayFields=computed(()=>mergedDescriptionField.value
 ?allFields.value.filter(field=>field.fieldKey===mergedDescriptionField.value||separateDescriptionFields.has(field.fieldKey)&&!(props.combineQuantity&&hasQuantity.value&&field.fieldKey!=='quantity'))
 :allFields.value)
function productDescription(row:Product){
 return formatProductDescription(value(row,'product'),allFields.value
  .filter(field=>field.fieldKey!=='product'&&!separateDescriptionFields.has(field.fieldKey))
  .map(field=>({key:field.fieldKey,label:field.displayName,value:value(row,field.fieldKey)})))
}
const columnPlan=computed(()=>planInquiryColumns(displayFields.value,props.products,Object.fromEntries(displayFields.value.map(field=>[field.fieldKey,fieldLabel(field)])),gridWidth.value,(props.cargoIds?56:0)+(props.editable?68:0)))
const tableFields=computed(()=>columnPlan.value.columns)
const columnWidths=computed(()=>columnPlan.value.widths)
const tableWidth=computed(()=>columnPlan.value.totalWidth)
const filtered=computed(()=>{const needle=search.value.trim().toLowerCase();return props.products.filter(p=>!needle||allFields.value.some(f=>productTemplateValue(p,f.fieldKey).toLowerCase().includes(needle)))})
const productSort = useTableSort(() => { page.value = 1 })
const orderedProducts = computed(() => {
  const key = productSort.current.value.prop
  if (props.editable || !key) return filtered.value
  return productSort.rows(filtered.value, { [key]: row => value(row, key) })
})
const visibleRows=computed(()=>orderedProducts.value.slice((page.value-1)*size.value,page.value*size.value))
watch(()=>props.editable,()=>{clearSelection()})
watch(()=>props.products,()=>{clearSelection()})
watch([search,page,size],()=>{clearSelection()})
function choose(id:string,yes:boolean){const ids=props.cargoIds||[];emit('update:cargoIds',yes?[...new Set([...ids,id])]:ids.filter(x=>x!==id))}
function value(product:Product,key:string){return productTemplateValue(product,key)}
function setValue(product:Product,key:string,value:string){setProductTemplateValue(product,key,value)}
function multilineField(field:TemplateField){
 return field.dataType==='TEXT'&&['product','material_standard','specification','remarks'].includes(field.fieldKey)
}
function cellKey(product:Product,key:string){return `${rowKey(product)}:${key}`}
function clearSelection(){editingCell.value='';selectedRows.value=[];selectedField.value='';anchorRow.value=null;activeRow.value=null}
function isSelected(product:Product,key:string){return selectedField.value===key&&selectedRows.value.includes(product)}
function startCellDrag(event:PointerEvent,product:Product,key:string){
  if(!props.editable||event.button!==0||event.shiftKey||editingCell.value===cellKey(product,key))return
  if(!(event.target as Element).closest('.cell-preview'))return
  const add=event.ctrlKey||event.metaKey
  const initial=add&&selectedField.value===key?[...selectedRows.value]:[]
  cellDrag={start:product,key,initial,add,moved:false}
  selectedRows.value=add?[...new Set([...initial,product])]:[product]
  selectedField.value=key
  activeRow.value=product
  editingCell.value=''
  ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
}
function moveCellDrag(event:PointerEvent){
  if(!cellDrag)return
  const cell=document.elementFromPoint(event.clientX,event.clientY)?.closest('td[data-row-key][data-field-key]') as HTMLElement|null
  if(!cell||cell.dataset.fieldKey!==cellDrag.key)return
  const target=visibleRows.value.find(row=>rowKey(row)===cell.dataset.rowKey)
  if(!target)return
  if(target!==cellDrag.start)cellDrag.moved=true
  const range=rowsBetween(visibleRows.value,cellDrag.start,target)
  selectedRows.value=cellDrag.add?[...new Set([...cellDrag.initial,...range])]:range
}
function endCellDrag(event:PointerEvent){
  if(!cellDrag)return
  moveCellDrag(event)
  const {start,key,initial,add,moved}=cellDrag
  cellDrag=null
  if(add&&!moved){
    selectedRows.value=initial.includes(start)?initial.filter(row=>row!==start):[...initial,start]
  }
  anchorRow.value=start
  activeRow.value=start
  ;((event.currentTarget as HTMLElement).querySelector('.cell-preview') as HTMLElement|null)?.focus({preventScroll:true})
  suppressNextCellClick=true
  window.setTimeout(()=>{suppressNextCellClick=false},0)
}
function cancelCellDrag(){if(cellDrag){cellDrag=null;clearSelection()}}
function selectCell(event:MouseEvent,product:Product,key:string){
  if(suppressNextCellClick){suppressNextCellClick=false;return}
  if(event.shiftKey&&anchorRow.value&&selectedField.value===key){
    const range=rowsBetween(visibleRows.value,anchorRow.value,product)
    if(range.length){selectedRows.value=range;activeRow.value=product;editingCell.value='';return}
  }
  if((event.ctrlKey||event.metaKey)&&selectedField.value===key){
    selectedRows.value=selectedRows.value.includes(product)?selectedRows.value.filter(row=>row!==product):[...selectedRows.value,product]
    activeRow.value=product
    editingCell.value=''
    return
  }
  selectedRows.value=[product]
  selectedField.value=key
  anchorRow.value=product
  activeRow.value=product
  editingCell.value=''
}
function fillSelection(sourceValue:string){
  if(selectedRows.value.length<2||!selectedField.value)return
  const key=selectedField.value
  undoBatch.value={key,previous:selectedRows.value.map(row=>({row,value:row===activeRow.value&&editingCell.value===cellKey(row,key)?editOriginalValue:value(row,key)}))}
  const count=fillProductColumn(selectedRows.value,key,sourceValue)
  stopEditing()
  ElMessage.success(t('inquiryProducts.filledCells',{count}))
}
function undoLastFill(){
  if(!undoBatch.value)return
  const {key,previous}=undoBatch.value
  for(const item of previous)setValue(item.row,key,item.value)
  undoBatch.value=null
  ElMessage.success(t('inquiryProducts.fillUndone'))
}
function fillCurrentSelection(){
  if(!props.editable||selectedRows.value.length<2||!activeRow.value||!selectedField.value)return
  fillSelection(value(activeRow.value,selectedField.value))
}
function fillDownSelection(){
  if(!props.editable||selectedRows.value.length<2||!selectedField.value)return
  fillSelection(firstSelectedValue(visibleRows.value,selectedRows.value,selectedField.value))
}
function onGridKeydown(event:KeyboardEvent){
  if(!props.editable)return
  const modifier=event.ctrlKey||event.metaKey
  if(modifier&&event.key.toLowerCase()==='z'&&!editingCell.value&&undoBatch.value){event.preventDefault();undoLastFill();return}
  if(modifier&&selectedRows.value.length>1&&event.key==='Enter'){
    event.preventDefault()
    event.stopPropagation()
    fillCurrentSelection()
  }else if(modifier&&selectedRows.value.length>1&&event.key.toLowerCase()==='d'){
    event.preventDefault()
    event.stopPropagation()
    fillDownSelection()
  }else if(!modifier&&!editingCell.value&&activeRow.value&&selectedField.value&&event.key==='F2'){
    event.preventDefault();startEditing(activeRow.value,selectedField.value)
  }else if(!modifier&&!event.altKey&&!editingCell.value&&activeRow.value&&selectedField.value&&event.key.length===1){
    event.preventDefault()
    const row=activeRow.value,key=selectedField.value
    startEditing(row,key)
    setValue(row,key,event.key)
  }
}
function openCellOnDoubleClick(product:Product,key:string){
 if(!props.editable||editingCell.value===cellKey(product,key))return
 selectedRows.value=[product];selectedField.value=key;anchorRow.value=product;activeRow.value=product
 startEditing(product,key)
}
function startEditing(product:Product,key:string,selectValue=false){
 editOriginalValue=value(product,key)
 editingCell.value=cellKey(product,key)
 void nextTick(()=>{editInput.value?.focus();if(selectValue)editInput.value?.select?.()})
}
function stopEditing(){editingCell.value=''}
function isTextExpanded(product:Product,key:string){return expandedTextCells.value.includes(cellKey(product,key))}
function toggleText(product:Product,key:string){
 const cell=cellKey(product,key)
 expandedTextCells.value=isTextExpanded(product,key)?expandedTextCells.value.filter(item=>item!==cell):[...expandedTextCells.value,cell]
}
function canExpandText(product:Product,key:string){
 const text=value(product,key)
 const visualLength=Array.from(text).reduce((length,char)=>length+(/[^\x00-\x7f]/.test(char)?2:1),0)
 return visualLength>280||text.split('\n').length>8
}
function fieldLabel(field:TemplateField){if(props.combineQuantity&&field.fieldKey==='quantity')return t('inquiryWorkspace.list.quantityUnit');if(field.fieldKey===mergedDescriptionField.value)return t('inquiryWorkspace.list.productDetails');if(props.compact&&field.fieldKey==='quantity_unit')return t('inquiryProducts.fields.unit');const key=`inquiryProducts.fields.${field.fieldKey}`;return te(key)?t(key):field.displayName}
</script>
<style scoped>
.field-sort { border: 0; padding: 0; background: none; font: inherit; color: inherit; cursor: pointer; }
.field-sort span { color: var(--el-text-color-placeholder); font-size: 10px; }
.field-sort span.active { color: var(--el-color-primary); }
.product-grid{width:100%;overflow-x:auto;border:1px solid var(--el-border-color-lighter);border-radius:5px}
.product-grid table{width:100%;table-layout:fixed;border-collapse:collapse;font-size:13px}
.product-grid th,.product-grid td{max-width:360px;padding:7px 10px;border-right:1px solid var(--el-border-color-lighter);border-bottom:1px solid var(--el-border-color-lighter);white-space:pre-wrap;word-break:break-word;text-align:left;vertical-align:top}
.product-grid th{position:sticky;top:0;z-index:1;background:var(--el-fill-color-light);font-weight:600}
.product-grid td.cell-selected{background:#dff1fc;box-shadow:inset 0 0 0 2px #43a9df}
.product-grid td.cell-selected.product-sticky{background:#dff1fc}
.product-grid .product-sticky{position:sticky;z-index:2;background:#fff}
.product-grid th.product-sticky{z-index:3;background:var(--el-fill-color-light)}
.product-grid-empty{text-align:center!important;color:#8a99a4}
.product-cell{position:relative;min-width:0;color:#263f53;font-size:13px;line-height:20px}
.cell-preview,.cell-value{display:block;width:100%;min-height:24px;white-space:pre-wrap;overflow-wrap:anywhere;text-align:left;line-height:20px}
.cell-preview{padding:2px 0;border:0;background:transparent;color:inherit;font:inherit;cursor:cell;user-select:none;touch-action:none}
.cell-preview:hover{background:#f0f8fc}
.cell-preview:focus-visible,.cell-expand:focus-visible{outline:2px solid #55aee3;outline-offset:2px}
.cell-preview--empty{color:#9aaab5}
.cell-preview--clamped,.cell-value--clamped{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:8;overflow:hidden}
.cell-expand{display:block;margin-top:2px;padding:0;border:0;background:transparent;color:#1684c4;font-size:12px;line-height:18px;cursor:pointer}
.product-cell--numeric .cell-preview,.product-cell--numeric .cell-value{text-align:right}
.inline-editor{width:100%}
.inline-editor :deep(.el-textarea__inner),.inline-editor :deep(.el-input__wrapper){padding:3px 6px;border-radius:4px;box-shadow:0 0 0 1px #64b4e4 inset;background:#fff;color:#263f53;font-size:13px;line-height:20px}
.inline-editor :deep(.el-textarea__inner){resize:none;overflow-wrap:anywhere}
.product-toolbar{display:flex;gap:10px 18px;align-items:center;flex-wrap:wrap;margin:4px 0 14px;padding:12px 14px;background:#f5f9fb;border:1px solid #e0e9ef;border-radius:10px}.product-toolbar .el-input{width:250px}.product-summary{display:flex;gap:8px 18px;align-items:center;flex:1;flex-wrap:wrap;color:#617487;font-size:13px}.product-summary b{color:#173f59}.required-mark{color:#e45b65}.cell-value{color:#263f53}:deep(.el-table){--el-table-header-bg-color:#f4f8fa;--el-table-row-hover-bg-color:#f0f8fa}:deep(.el-table th.el-table__cell){color:#486174;font-weight:600}:deep(.el-input__wrapper){border-radius:6px;box-shadow:0 0 0 1px #d2dee7 inset}
.product-toolbar{margin:0 0 14px;padding:0;border:0;border-radius:0;background:transparent}
.product-fill-toolbar{display:flex;align-items:center;gap:10px;flex-wrap:wrap;margin:-5px 0 10px;color:#617487;font-size:12px}.product-fill-toolbar strong{color:#176994}
.undo-fill{padding:0;border:0;background:transparent;color:#1684c4;font:inherit;cursor:pointer}
.fill-down-action{padding:2px 8px;border:1px solid #b9def1;border-radius:4px;background:#edf8fe;color:#176994;font:inherit;cursor:pointer}
.product-grid .product-cell,.product-grid .cell-value{color:var(--el-text-color-regular)}
.table-footer{display:flex;justify-content:flex-end;margin-top:14px}
.el-pagination{margin:0;max-width:100%;overflow-x:auto}
@media(max-width:760px){.product-toolbar{align-items:flex-start}.product-toolbar .el-input{width:100%}.product-fill-toolbar{min-height:54px;align-content:flex-start}.table-footer{justify-content:flex-start}}

.product-toolbar--compact { gap:8px 12px; margin:0; padding:7px 10px; }
.product-toolbar--compact .el-input { width:min(205px,100%); }
.product-toolbar--compact .product-summary { gap:8px; font-size:12px; }
.product-toolbar__actions { display:flex; align-items:center; flex-wrap:wrap; gap:6px; margin-left:auto; }
.product-grid--compact table { font-size:12px; line-height:18px; }
.product-grid--compact th,.product-grid--compact td { padding:5px 8px; }
.product-grid--compact { border-width:1px 0 0; border-radius:0; }
.product-grid--compact .cell-value { min-height:18px; line-height:18px; }
.product-grid--compact :deep(.clamped-text__toggle) { margin-top:2px; }
.product-grid--compact+.table-footer { margin:0; padding:7px 10px; }
.quantity-with-unit {display:block;width:100%;text-align:right;font-variant-numeric:tabular-nums}
</style>
