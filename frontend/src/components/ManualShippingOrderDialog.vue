<template>
  <el-dialog v-model="visible" :title="form.id ? $t('workflowText.editHistoricalShippingOrder') : $t('workflowText.recordHistoricalShippingOrder')" width="min(1160px, 96vw)" top="3vh" class="manual-shipping-dialog" :close-on-click-modal="false" destroy-on-close>
    <el-form label-position="top" size="small" @submit.prevent>
      <section class="form-section">
        <div class="section-heading"><h3>{{ $t('workflowText.historicalOrderDetails') }}</h3><span>{{ linkedAtLoad ? $t('workflowText.existingLinkRetainedEnterOtherDetailsManually') : $t('workflowText.salesContractNumberForReferenceOnlyNo') }}</span><el-tag v-if="form.id" size="small" type="info">{{ form.manualOrderNo }}</el-tag></div>
        <div class="fields contract-fields">
          <el-form-item :label="$t('workflowText.salesContractNoOptional')"><el-input v-model="form.contractNo" :disabled="linkedAtLoad" maxlength="50" :placeholder="$t('workflowText.enterOriginalSalesContractNo')" /></el-form-item>
          <el-form-item :label="$t('workflowText.customerShortNameOptional')"><el-input v-model="form.customerName" maxlength="200" :placeholder="$t('workflowText.enterCustomerShortName')" /></el-form-item>
          <el-form-item v-if="!form.id" :label="$t('workflowText.historicalShippingOrderNoOptional')"><el-input v-model="form.manualOrderNo" maxlength="80" :placeholder="$t('suppliers.autoCode')" /></el-form-item>
        </div>
      </section>
      <section class="form-section">
        <div class="section-heading"><h3>{{ $t('workflowText.shippingAndPayment') }}</h3><span>{{ $t('workflowText.bothPortsAreRequiredDatesCanBe') }}</span></div>
        <div class="fields">
          <el-form-item :label="$t('shipping.loadingPort')" required><el-input v-model="form.portOfLoading" maxlength="100" :placeholder="$t('workflowText.eGShanghai')" /></el-form-item>
          <el-form-item :label="$t('historicalShipping.port')" required><el-input v-model="form.portOfDischarge" maxlength="100" :placeholder="$t('workflowText.eGLosAngeles')" /></el-form-item>
          <el-form-item :label="$t('workflowText.forwarderLogisticsProviderCanAddLater')"><el-select v-model="form.finalForwarderId" clearable filterable :placeholder="$t('workflowText.selectContractedForwarder')" @change="selectParty('forwarder')"><el-option v-for="p in forwarders" :key="p.id" :value="String(p.id)" :label="p.name" /></el-select></el-form-item>
          <el-form-item :label="$t('workflowText.actualCarrierOptional')"><el-select v-model="form.actualCarrierId" clearable filterable :placeholder="$t('workflowText.ifKnownAndDifferentFromTheForwarder')" @change="selectParty('carrier')"><el-option v-for="p in carriers" :key="p.id" :value="String(p.id)" :label="p.name" /></el-select></el-form-item>
        </div>
        <div class="fields date-fields">
          <el-form-item :label="$t('workflowText.estimatedDepartureOptional')"><el-date-picker v-model="form.finalEtd" value-format="YYYY-MM-DD" :placeholder="$t('workflowText.selectDate')" /></el-form-item>
          <el-form-item :label="$t('workflowText.estimatedArrivalOptional')"><el-date-picker v-model="form.finalEta" value-format="YYYY-MM-DD" :placeholder="$t('workflowText.selectDate')" /></el-form-item>
          <el-form-item :label="$t('workflowText.contractETAOptional')"><el-date-picker v-model="form.contractExpectedArrival" type="datetime" value-format="YYYY-MM-DD HH:mm" format="YYYY-MM-DD HH:mm" :placeholder="$t('workflowText.selectLocalDateAndTimeAtDestination')" /></el-form-item>
        </div>
        <div class="fields payment-fields">
          <el-form-item :label="$t('bankTransactions.currency')"><el-select v-model="form.finalCurrency"><el-option v-for="c in ['USD','CNY','EUR','GBP','CAD','AUD','HKD']" :key="c" :value="c" /></el-select></el-form-item>
          <el-form-item :label="$t('workflowText.shippingCostCanAddLater')"><el-input v-model="form.finalFreightAmount" inputmode="decimal" :placeholder="$t('workflowText.enterTotalCost')" /></el-form-item>
          <el-form-item :label="$t('workflowText.paymentTermsCanAddLater')"><el-autocomplete v-model="form.paymentTerms" :fetch-suggestions="suggestPaymentTerms" :placeholder="t('shipping.paymentTermsPlaceholder')" clearable :debounce="0" /></el-form-item>
          <el-form-item :label="t('shipping.optionalLogisticsContractNo')"><el-input v-model="form.forwarderContractNo" maxlength="80" :placeholder="$t('workflowText.enterOriginalShippingContractNo')" /></el-form-item>
          <el-form-item :label="$t('receivableDue.closeNote')" class="note-field"><el-input v-model="orderNote" type="textarea" :rows="2" :placeholder="$t('workflowText.addShippingQuotationOrOtherNotes')" /></el-form-item>
        </div>
      </section>
      <section class="form-section">
        <div class="section-heading"><h3>{{ $t('workflowText.cargoDetails') }}</h3><span>{{ $t('workflowText.optionalEachEnteredLineRequiresProductQuantity') }}</span><el-button size="small" @click="form.cargoItems.push(emptyLine())">{{ $t('workflowText.addProduct') }}</el-button></div>
        <div class="cargo-scroll">
          <ColumnFillRegion :rows="form.cargoItems" :fields="cargoFields">
            <el-table :data="form.cargoItems" size="small" border class="cargo-lines" :empty-text="$t('workflowText.clickAddProductToBegin')">
              <el-table-column :label="$t('workflowText.productName')" min-width="210"><template #default="{row,$index}"><el-input v-model="row.productName" :aria-label="$t('workflowText.rowProduct', { p0: $index+1 })" maxlength="200" :placeholder="$t('workflowText.enterProductName')" /></template></el-table-column>
              <el-table-column :label="$t('quality.sourceSpec')" min-width="180"><template #default="{row,$index}"><el-input v-model="row.specification" :aria-label="$t('workflowText.rowSpecification', { p0: $index+1 })" :placeholder="$t('workflowText.eG3Mm1500Mm')" /></template></el-table-column>
              <el-table-column :label="$t('inquiryWorkspace.offer.quantity')" width="90"><template #default="{row,$index}"><el-input v-model="row.quantity" :aria-label="$t('workflowText.rowQuantity', { p0: $index+1 })" inputmode="decimal" :placeholder="$t('workflowText.greaterThan0')" /></template></el-table-column>
              <el-table-column :label="$t('contractRepair.unit')" width="85"><template #default="{row,$index}"><el-input v-model="row.uomCode" :aria-label="$t('workflowText.rowUnit', { p0: $index+1 })" maxlength="20" placeholder="MT / PCS" /></template></el-table-column>
              <el-table-column :label="$t('receivableDue.closeNote')" min-width="150"><template #default="{row,$index}"><el-input v-model="row.remark" :aria-label="$t('workflowText.rowNotes', { p0: $index+1 })" :placeholder="$t('workflowText.cargoDescription')" /></template></el-table-column>
              <el-table-column :label="$t('dailyPrice.actions')" width="65"><template #default="{$index}"><el-button link type="danger" :aria-label="$t('workflowText.removeRow', { p0: $index+1 })" @click="removeLine($index)">{{ $t('quality.removeFile') }}</el-button></template></el-table-column>
            </el-table>
          </ColumnFillRegion>
        </div>
      </section>
    </el-form>
    <template #footer><div class="dialog-footer"><span>{{ $t('workflowText.opensShippingSchedulesWithoutCreatingApprovalOr') }}</span><div><el-button :disabled="saving" @click="visible=false">{{ $t('masterDelete.close') }}</el-button><el-button type="primary" :loading="saving" @click="save">{{ $t('workflowText.createAndOpenSchedules') }}</el-button></div></div></template>
  </el-dialog>
</template>

<script setup lang="ts">
import { uiText } from '../i18n'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { get, post } from '../api'
import ColumnFillRegion from './ColumnFillRegion.vue'
import { manualCargoError, manualCargoLines, type ManualCargoLine } from '../lib/manualShippingForm'
import { quoteNoteText } from '../lib/shippingInquiryView'
const { t }=useI18n()
interface ManualOrder { linkedContractId:string; id:string;manualOrderNo:string;contractNo:string;customerName:string;portOfLoading:string;portOfDischarge:string;finalForwarderId:string;finalForwarderName:string;actualCarrierId:string;actualCarrierName:string;finalServiceOption:string;finalCurrency:string;finalFreightAmount:string;finalEtd:string;finalEta:string;contractExpectedArrival:string;paymentTerms:string;forwarderContractNo:string;remark:string;cargoItems:ManualCargoLine[];scheduleId?:string;amountMissing?:boolean }
const props=defineProps<{modelValue:boolean;orderId?:string;forwarders:{id:string;name:string}[];carriers:{id:string;name:string}[]}>()
const emit=defineEmits<{ 'update:modelValue':[boolean];saved:[scheduleId:string] }>()
const visible=computed({get:()=>props.modelValue,set:v=>emit('update:modelValue',v)}),saving=ref(false)
const emptyLine=():ManualCargoLine=>({productCode:'',productName:'',specification:'',quantity:'',uomCode:'',remark:''})
const emptyForm=():ManualOrder=>({linkedContractId:'0',id:'',manualOrderNo:'',contractNo:'',customerName:'',portOfLoading:'',portOfDischarge:'',finalForwarderId:'',finalForwarderName:'',actualCarrierId:'',actualCarrierName:'',finalServiceOption:'',finalCurrency:'USD',finalFreightAmount:'',finalEtd:'',finalEta:'',contractExpectedArrival:'',paymentTerms:'',forwarderContractNo:'',remark:'',cargoItems:[emptyLine()]})
const form=reactive(emptyForm()),linkedAtLoad=ref(false)
const orderNote=computed({get:()=>quoteNoteText(form.finalServiceOption,form.remark),set:(value:string)=>{form.finalServiceOption='';form.remark=value}})
const cargoFields=[{key:'productName',column:0},{key:'specification',column:1},{key:'quantity',column:2},{key:'uomCode',column:3},{key:'remark',column:4}]
let openRequest=0
watch(()=>props.modelValue,async open=>{
 const request=++openRequest;saving.value=false;if(!open)return
 Object.assign(form,emptyForm());linkedAtLoad.value=false
 if(props.orderId){saving.value=true;try{const r=await get<{handoff:ManualOrder}>(`/shipping/contract-handoffs/${props.orderId}`);if(request!==openRequest)return;Object.assign(form,r.handoff,{cargoItems:r.handoff.cargoItems?.length?r.handoff.cargoItems.map(c=>({...c})):[emptyLine()]});linkedAtLoad.value=Number(form.linkedContractId||0)>0;if(form.amountMissing)form.finalFreightAmount='';if(form.finalForwarderId==='0')form.finalForwarderId='';if(form.actualCarrierId==='0')form.actualCarrierId=''}catch(e){if(request===openRequest)visible.value=false;throw e}finally{if(request===openRequest)saving.value=false}}
})
function removeLine(index:number){form.cargoItems.splice(index,1);if(!form.cargoItems.length)form.cargoItems.push(emptyLine())}
function selectParty(kind:'forwarder'|'carrier'){if(kind==='forwarder')form.finalForwarderName=props.forwarders.find(p=>String(p.id)===form.finalForwarderId)?.name||'';else form.actualCarrierName=props.carriers.find(p=>String(p.id)===form.actualCarrierId)?.name||''}
function suggestPaymentTerms(query:string,callback:(items:{value:string}[])=>void){const values=[t('shipping.paymentTermAdvance'),t('shipping.paymentTermBeforeShipment'),t('shipping.paymentTermBlCopy'),t('shipping.paymentTermArrival'),t('shipping.paymentTermNet30')];callback(values.filter(value=>value.toLocaleLowerCase().includes(query.trim().toLocaleLowerCase())).map(value=>({value})))}
async function save(){
 if(saving.value)return
 if(!form.portOfLoading.trim()||!form.portOfDischarge.trim()){ElMessage.warning(uiText('workflowText.enterOriginAndDestinationPorts'));return}
 const cargoError=manualCargoError(form.cargoItems, row => t('presets.cargoLine', { row }));if(cargoError){ElMessage.warning(cargoError);return}
 saving.value=true
 try{const result=await post<{order:ManualOrder}>('/shipping/manual-orders',{order:{...form,id:form.id||'0',finalForwarderId:form.finalForwarderId||'0',actualCarrierId:form.actualCarrierId||'0',finalEtd:form.finalEtd||'',finalEta:form.finalEta||'',contractExpectedArrival:form.contractExpectedArrival||'',cargoItems:manualCargoLines(form.cargoItems)}});ElMessage.success(uiText('workflowText.historicalOrderCreatedOpeningSchedules'));visible.value=false;emit('saved',result.order.scheduleId||'')}finally{saving.value=false}
}
</script>

<style scoped>
:global(.manual-shipping-dialog .el-dialog__body) {
  max-height: calc(94vh - 112px);
  overflow-y: auto;
  padding: 4px 2px 8px;
}
:global(.manual-shipping-dialog .el-dialog__header) { padding-bottom: 8px; }
:global(.manual-shipping-dialog .el-dialog__footer) { border-top: 1px solid var(--el-border-color-lighter); padding-top: 9px; }
.form-section + .form-section { border-top: 1px solid var(--el-border-color-lighter); margin-top: 9px; padding-top: 9px; }
.section-heading { display: flex; align-items: center; flex-wrap: wrap; gap: 4px 12px; margin-bottom: 5px; }
.section-heading h3 { margin: 0; color: var(--el-text-color-primary); font-size: 14px; font-weight: 600; }
.section-heading > span, .dialog-footer > span { color: var(--el-text-color-secondary); font-size: 12px; }
.section-heading > .el-button, .section-heading > .el-tag { margin-left: auto; }
.fields { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 0 12px; }
.contract-fields, .date-fields { grid-template-columns: repeat(3, minmax(0, 1fr)); }
.payment-fields { grid-template-columns: minmax(90px, .55fr) minmax(0, .85fr) repeat(2, minmax(0, 1.3fr)); }
.fields :deep(.el-select), .fields :deep(.el-date-editor), .fields :deep(.el-autocomplete) { width: 100%; }
.fields :deep(.el-form-item) { margin-bottom: 7px; }
.fields :deep(.el-form-item__label) { font-size: 12px; line-height: 17px; margin-bottom: 3px; }
.note-field { grid-column: 1 / -1; }
.cargo-scroll { overflow-x: auto; }
.cargo-lines { min-width: 830px; --el-table-header-bg-color: var(--el-fill-color-light); }
.cargo-lines :deep(.el-table__cell) { padding: 3px 0; }
.cargo-lines :deep(.cell) { padding-inline: 6px; }
.dialog-footer { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 6px 12px; }
.dialog-footer > div { margin-left: auto; white-space: nowrap; }
@media (max-width: 800px) {
  .fields { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 500px) {
  .fields { grid-template-columns: minmax(0, 1fr); }
}
</style>
