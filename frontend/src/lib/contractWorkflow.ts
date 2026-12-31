import { uiText } from '../i18n'

export const contractOperations = [
 {action:'delete', get label() { return uiText('presets.delete') }, get description() { return uiText('presets.deleteHint') }},
 {action:'withdraw', get label() { return uiText('presets.withdraw') }, get description() { return uiText('presets.withdrawHint') }},
 {action:'void', get label() { return uiText('presets.void') }, get description() { return uiText('presets.voidHint') }},
 {action:'pause', get label() { return uiText('presets.pause') }, get description() { return uiText('presets.pauseHint') }},
 {action:'resume', get label() { return uiText('presets.resume') }, get description() { return uiText('presets.resumeHint') }},
 {action:'change', get label() { return uiText('presets.change') }, get description() { return uiText('presets.changeHint') }},
 {action:'terminate', get label() { return uiText('presets.terminate') }, get description() { return uiText('presets.terminateHint') }},
 {action:'complete', get label() { return uiText('presets.complete') }, get description() { return uiText('presets.completeHint') }},
] as const
export type ContractAction=typeof contractOperations[number]['action']
export function contractActionUnavailable(action:ContractAction,c:{status:string;entrySource?:string;quotationId?:string;quoteNo?:string;currentVersionId?:string;versionStatus?:string;versionNo?:number}):string{
 const signed=!!c.currentVersionId&&c.currentVersionId!=='0'
 const state=c.status
 switch(action){
 case 'delete':return state==='DRAFT'&&!signed&&!c.quoteNo&&(!c.quotationId||c.quotationId==='0')?'':uiText('presets.deleteUnavailable')
 case 'withdraw':return state==='PENDING_APPROVAL'?'':uiText('presets.withdrawUnavailable')
 case 'void':return !signed&&['DRAFT','PENDING_SIGN','REJECTED'].includes(state)?'':uiText('presets.voidUnavailable')
 case 'pause':return ['EXECUTING','EFFECTIVE'].includes(state)?'':uiText('presets.pauseUnavailable')
 case 'resume':return state==='PAUSED'?'':uiText('presets.resumeUnavailable')
 case 'change':return ['EXECUTING','EFFECTIVE'].includes(state)&&c.versionStatus==='APPROVED'?'':uiText('presets.changeUnavailable')
 case 'terminate':return state==='TERMINATING'?'':['EXECUTING','EFFECTIVE','PAUSED'].includes(state)&&c.versionStatus==='APPROVED'?'':uiText('presets.terminateUnavailable')
 case 'complete':return ['EXECUTING','EFFECTIVE','TERMINATED'].includes(state)&&c.versionStatus==='APPROVED'?'':uiText('presets.completeUnavailable')
 }
}
