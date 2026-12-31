import { importText } from './importText'
export const contractImportHeaders = ['产品名称', '规格', '数量', '单位', '对客单价']
export type ContractImportLine = {productId:string;productName:string;spec:string;qty:string;uomCode:string;unitPrice:string}
export function parseContractRows(rows: unknown[][]) {
 const errors:string[]=[];const items:ContractImportLine[]=[]
 const headers=(rows[0]||[]).map(v=>String(v??'').trim())
 const columns=contractImportHeaders.map(h=>headers.indexOf(h))
 for(const h of ['产品名称','数量','单位','对客单价']) {
  if(!headers.includes(h)) errors.push(importText('missingColumn', { name: h }))
  else if(headers.filter(v=>v===h).length>1) errors.push(importText('duplicateColumn', { name: h }))
 }
 if(errors.length)return{items,errors}
 for(let i=1;i<rows.length;i++){
  const row=rows[i];if(row.every(v=>v==null||String(v).trim()===''))continue
  const [productName,spec,qty,uomCode,unitPrice]=columns.map(c=>c<0?'':String(row[c]??'').trim())
  const problems:string[]=[]
  if(!productName)problems.push(importText('noProduct'))
  if(!uomCode)problems.push(importText('noUnit'))
  if(!/^\d+(\.\d+)?$/.test(qty)||!Number.isFinite(Number(qty))||Number(qty)<=0)problems.push(importText('positive'))
  if(!/^\d+(\.\d+)?$/.test(unitPrice)||!Number.isFinite(Number(unitPrice))||Number(unitPrice)<0)problems.push(importText('price'))
  if(!Number.isFinite(Number(qty)*Number(unitPrice)))problems.push(importText('overflow'))
  if(problems.length)errors.push(importText('row', { index: i + 1, details: problems.join(importText('separator')) }))
  else items.push({productId:'0',productName,spec,qty,uomCode,unitPrice})
 }
 if(!items.length&&!errors.length)errors.push(importText('emptySheet'))
 if(items.length>1000)errors.push(importText('lineLimit'))
 return{items,errors}
}
