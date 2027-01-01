<template>
  <section v-if="!hideEmpty || items.length || failed || loading" class="purchase-delivery-summary" v-loading="loading">
    <div class="summary-heading"><h3>{{ $t('workflowText.factoryDeliveries') }}</h3><el-button size="small" :loading="loading" @click="load">{{ $t('workflowText.refreshDeliveries') }}</el-button></div>
    <p>{{ $t('workflowText.readOnlyTotalsConfirmedByProcurementAcross') }}</p>
    <el-alert v-if="failed" :title="$t('workflowText.couldNotLoadFactoryDeliveriesRetry')" type="error" :closable="false"/>
    <el-table v-else :data="listSort.rows(items, { remainingQty: row => Math.max(0, Number(row.qty) - Number(row.deliveredQty)) })" @sort-change="listSort.change" size="small" :empty-text="$t('workflowText.noLinkedDirectShipmentOrders')">
      <el-table-column sortable="custom" prop="poNo" :label="$t('menu.purchaseOrders')" min-width="155"/>
      <el-table-column sortable="custom" prop="supplierName" :label="t('purchaseOrderContext.supplier')" min-width="155"/>
      <el-table-column sortable="custom" prop="productName" :label="$t('inquiryWorkspace.offer.product')" min-width="190" show-overflow-tooltip/>
      <el-table-column sortable="custom" prop="qty" :label="$t('purchaseFulfillment.quantity')" width="115" align="right"><template #default="{row}">{{row.qty}} {{row.uomCode}}</template></el-table-column>
      <el-table-column sortable="custom" prop="deliveredQty" :label="$t('workflowText.deliveredByFactory')" width="115" align="right"><template #default="{row}">{{row.deliveredQty}} {{row.uomCode}}</template></el-table-column>
      <el-table-column sortable="custom" prop="remainingQty" :label="$t('contracts.remaining')" width="110" align="right"><template #default="{row}">{{Math.max(0,Number(row.qty)-Number(row.deliveredQty))}} {{row.uomCode}}</template></el-table-column>
      <el-table-column :label="$t('dailyPrice.actions')" width="110"><template #default="{row}"><el-button link type="primary" @click="selectedId=row.orderId;opened=true">{{ $t('workflowText.viewDeliveryHistory') }}</el-button></template></el-table-column>
    </el-table>
    <PurchaseDeliveryDialog v-model="opened" :order-id="selectedId" read-only/>
  </section>
</template>
<script setup lang="ts">
import { useTableSort } from '../lib/tableSort'
import {ref,watch,onUnmounted} from 'vue'
import {useI18n} from 'vue-i18n'
import {get,quietErrors} from '../api'
import PurchaseDeliveryDialog from './PurchaseDeliveryDialog.vue'
const listSort = useTableSort()

const props=defineProps<{handoffId:string; hideEmpty?:boolean}>()
const {t}=useI18n()
type Item={orderId:string;poNo:string;supplierName:string;purchaseOrderRemark?:string;productName:string;qty:string;deliveredQty:string;uomCode:string}
const items=ref<Item[]>([]),loading=ref(false),failed=ref(false),opened=ref(false),selectedId=ref('')
let generation=0,alive=true
async function load(){const request=++generation;loading.value=true;failed.value=false;try{const d=await get<{items:Item[]}>(`/shipping/contract-handoffs/${props.handoffId}/purchase-deliveries`,{},quietErrors);if(alive&&request===generation)items.value=d.items??[]}catch{if(alive&&request===generation){items.value=[];failed.value=true}}finally{if(alive&&request===generation)loading.value=false}}
watch(()=>props.handoffId,()=>{opened.value=false;items.value=[];void load()},{immediate:true})
const timer=setInterval(()=>{if(!loading.value)void load()},15000)
onUnmounted(()=>{alive=false;generation++;clearInterval(timer)})
</script>
<style scoped>
.summary-heading{display:flex;align-items:center;justify-content:space-between;gap:12px}.summary-heading h3{font-size:16px;margin:0}.purchase-delivery-summary{margin:18px 0}.purchase-delivery-summary>p{font-size:13px;color:var(--el-text-color-secondary)}
</style>
