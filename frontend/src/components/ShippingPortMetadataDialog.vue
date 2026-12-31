<template>
 <el-dialog v-model="open" :title="$t('workflowText.correctPortCodeAndTimeZone')" width="min(560px,94vw)" :close-on-click-modal="false" destroy-on-close>
  <el-alert :title="$t('workflowText.correctThePortReferenceOnlyThePort')" type="info" :closable="false"/>
  <el-form label-position="top" style="margin-top:16px">
   <el-form-item :label="$t('workflowText.portToCorrect')"><el-radio-group v-model="terminal" @change="portId=''">
    <el-radio-button value="ORIGIN">{{ $t('shipping.loadingPort') }}</el-radio-button><el-radio-button value="DESTINATION">{{ $t('historicalShipping.port') }}</el-radio-button>
   </el-radio-group></el-form-item>
   <p>{{ $t('workflowText.currentPort') }}<b>{{terminal==='ORIGIN'?schedule.portOfLoading:schedule.portOfDischarge}}</b></p>
   <p class="current">{{ $t('workflowText.currentCodeTimeZone') }}{{terminal==='ORIGIN'?schedule.loadingPortCode:schedule.dischargePortCode}} / {{terminal==='ORIGIN'?schedule.loadingPortTimezone:schedule.dischargePortTimezone}}</p>
   <el-form-item :label="$t('workflowText.correctPortRecord')" required><PortSelect v-model="portId" :placeholder="$t('workflowText.selectTheCorrectRecordByPortName')"/></el-form-item>
   <el-form-item :label="$t('workflowText.reasonForCorrection')" required><el-input v-model="reason" type="textarea" :rows="2" :placeholder="$t('workflowText.explainTheIncorrectCodeOrTimeZone')"/></el-form-item>
  </el-form>
  <template #footer><el-button :disabled="saving" @click="open=false">{{ $t('masterDelete.close') }}</el-button><el-button type="primary" :loading="saving" @click="save">{{ $t('workflowText.saveCorrection') }}</el-button></template>
 </el-dialog>
</template>
<script setup lang="ts">
import { uiText } from '../i18n'
import {computed,ref,watch} from 'vue'
import {ElMessage} from 'element-plus'
import {post} from '../api'
import type {ShippingSchedule} from '../shipping'
import PortSelect from './masterdata/PortSelect.vue'
const props=defineProps<{modelValue:boolean;schedule:ShippingSchedule}>()
const emit=defineEmits<{'update:modelValue':[boolean];saved:[]}>()
const open=computed({get:()=>props.modelValue,set:value=>emit('update:modelValue',value)})
const terminal=ref('DESTINATION'),portId=ref<string|number>(''),reason=ref(''),saving=ref(false)
watch(()=>props.modelValue,value=>{if(value){terminal.value='DESTINATION';portId.value='';reason.value=''}})
async function save(){if(!Number(portId.value)||!reason.value.trim()){ElMessage.warning(uiText('workflowText.selectTheCorrectPortAndExplainThe'));return}if(saving.value)return;saving.value=true
 try{await post(`/shipping/schedules/${props.schedule.id}/port-metadata`,{terminal:terminal.value,portId:String(portId.value),routeVersion:props.schedule.routeVersion,reason:reason.value.trim()});ElMessage.success(uiText('workflowText.portCodeAndTimeZoneCorrected'));open.value=false;emit('saved')}finally{saving.value=false}}
</script>
<style scoped>.current{font-size:13px;color:#71828e;overflow-wrap:anywhere}</style>

