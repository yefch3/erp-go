<template>
  <el-dialog v-model="open" :title="$t('workflowText.updateShipmentProgress')" width="620px" destroy-on-close>
    <el-alert :title="$t('workflowText.recordArrivalsDeparturesOrThePortUnderway')" type="info" :closable="false" show-icon class="progress-hint" />
    <el-form ref="formRef" :model="form" :rules="rules" label-width="110px">
      <el-form-item :label="$t('workflowText.portCall')" prop="routeNodeId"><el-select v-model="form.routeNodeId" style="width:100%"><el-option v-for="n in nodes" :key="n.id" :value="n.id" :label="`${n.sequenceNo}. ${n.portName}`" /></el-select></el-form-item>
      <el-form-item :label="$t('workflowText.progressUpdate')" prop="action"><el-select v-model="form.action" style="width:100%"><el-option :label="$t('workflowText.sailingTo')" value="APPROACH"/><el-option :label="$t('purchaseFulfillment.shippingStatuses.ARRIVED')" value="ARRIVE"/><el-option :label="$t('purchaseFulfillment.shippingStatuses.SAILED')" value="DEPART"/><el-option :label="$t('workflowText.skipThisPort')" value="SKIP"/><el-option :label="$t('workflowText.updateDestinationETA')" value="UPDATE_ETA"/></el-select></el-form-item>
      <el-form-item v-if="['ARRIVE','DEPART'].includes(form.action)" :label="form.action==='ARRIVE'?$t('workflowText.actualArrivalATA'):$t('workflowText.actualDepartureATDLabel')"><el-date-picker v-model="form.actualTime" type="datetime" value-format="YYYY-MM-DDTHH:mm:ssZ" :placeholder="$t('workflowText.leaveBlankForCurrentTime')" style="width:100%" /></el-form-item>
      <template v-if="form.action==='UPDATE_ETA'">
        <el-form-item :label="$t('workflowText.latestETA')" prop="latestEta"><el-date-picker v-model="form.latestEta" type="date" value-format="YYYY-MM-DD" style="width:100%" /></el-form-item>
        <el-form-item :label="$t('workflowText.scope')"><el-radio-group v-model="form.impactType"><el-radio value="SCHEDULE">{{ $t('workflowText.entireVoyage') }}</el-radio><el-radio value="PORT">{{ $t('shipping.port') }}</el-radio><el-radio value="LEG">{{ $t('workflowText.leg') }}</el-radio></el-radio-group></el-form-item>
        <el-form-item v-if="form.impactType==='LEG'" :label="$t('workflowText.affectedLeg')"><div class="leg-select"><el-select v-model="form.fromNodeId" :placeholder="$t('workflowText.origin')"><el-option v-for="n in nodes" :key="n.id" :value="n.id" :label="n.portName" /></el-select><span>→</span><el-select v-model="form.toNodeId" :placeholder="$t('workflowText.destination')"><el-option v-for="n in nodes" :key="n.id" :value="n.id" :label="n.portName" /></el-select></div></el-form-item>
        <el-form-item :label="$t('workflowText.delayReason')"><el-select v-model="form.reasonCode" style="width:100%"><el-option :label="$t('workflowText.weather')" value="WEATHER"/><el-option :label="$t('workflowText.portCongestion')" value="PORT_CONGESTION"/><el-option :label="$t('workflowText.mechanicalFailure')" value="MECHANICAL"/><el-option :label="$t('workflowText.unplannedPortCall')" value="TEMPORARY_CALL"/><el-option :label="$t('customerArchive.customerTypeOptions.OTHER')" value="OTHER"/></el-select></el-form-item>
      </template>
      <el-form-item :label="$t('customerArchive.remark')"><el-input v-model="form.note" type="textarea" :rows="2" /></el-form-item>
    </el-form>
    <template #footer><slot name="help" /><el-button @click="open=false">{{ $t('masterDelete.close') }}</el-button><el-button type="primary" :loading="saving" @click="save">{{ $t('workflowText.updateProgress') }}</el-button></template>
  </el-dialog>
</template>

<script setup lang="ts">
import { uiText } from '../i18n'
import { computed, reactive, ref, watch } from 'vue'
import type { FormInstance,FormRules } from 'element-plus'
import { ElMessage } from 'element-plus'
import { post } from '../api'
import type { ShippingRouteNode } from '../shipping'
const props=defineProps<{modelValue:boolean;scheduleId:string;routeVersion:number;nodes:ShippingRouteNode[]}>();const emit=defineEmits<{ 'update:modelValue':[boolean];saved:[] }>()
const open=computed({get:()=>props.modelValue,set:v=>emit('update:modelValue',v)});const saving=ref(false);const formRef=ref<FormInstance>()
const empty=()=>({routeNodeId:'',action:'APPROACH',actualTime:'',latestEta:'',reasonCode:'OTHER',impactType:'SCHEDULE',affectedNodeId:'',fromNodeId:'',toNodeId:'',note:''});const form=reactive(empty())
const rules:FormRules={routeNodeId:[{required:true,get message() { return uiText('workflowText.selectPort') }}],action:[{required:true}],latestEta:[{validator:(_:unknown,v:string,done:(e?:Error)=>void)=>form.action==='UPDATE_ETA'&&!v?done(new Error(uiText('workflowText.selectLatestETA'))):done()}]}
watch(open,v=>{if(v)Object.assign(form,empty(),{routeNodeId:props.nodes[0]?.id??''})})
function automaticReason(){const port=props.nodes.find(node=>String(node.id)===String(form.routeNodeId))?.portName||'所选港口';return ({APPROACH:`正在驶向${port}`,ARRIVE:`${port}已到港`,DEPART:`${port}已离港`,SKIP:`跳过${port}`,UPDATE_ETA:'更新目的港预计到港时间（ETA）'} as Record<string,string>)[form.action]||'更新船期进度'}
async function save(){if(!await formRef.value?.validate().catch(()=>false))return;if(form.action==='UPDATE_ETA'&&form.impactType==='LEG'&&(!form.fromNodeId||!form.toNodeId)){ElMessage.warning(uiText('workflowText.selectAffectedLeg'));return}saving.value=true;try{await post(`/shipping/schedules/${props.scheduleId}/progress`,{...form,reason:automaticReason(),routeVersion:props.routeVersion,affectedNodeId:form.impactType==='PORT'?form.routeNodeId:'0',fromNodeId:form.impactType==='LEG'?form.fromNodeId:'0',toNodeId:form.impactType==='LEG'?form.toNodeId:'0'});ElMessage.success(uiText('workflowText.shipmentProgressUpdated'));open.value=false;emit('saved')}finally{saving.value=false}}
</script>
<style scoped>.progress-hint{margin-bottom:18px}.leg-select{display:flex;align-items:center;gap:8px;width:100%}.leg-select .el-select{flex:1}</style>
