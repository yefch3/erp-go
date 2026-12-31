import { importText } from './importText'
import type { DirectSheet } from './attachmentExcel'
import type { InquiryTemplate, TemplateField } from './inquiryTemplates'
import { applyTemplateDefaults, blankProduct, setProductTemplateValue, type Product } from './inquiryWorkspace'

function normalized(value:string):string{return value.replace(/^\uFEFF/,'').trim().toLocaleLowerCase()}

function templateAccepts(headers:string[],template:InquiryTemplate):boolean{
 const expected=new Set((template.fields||[]).map(field=>normalized(field.displayName)))
 const seen=new Set<string>()
 for(const header of headers){const key=normalized(header);if(!key||seen.has(key)||!expected.has(key))return false;seen.add(key)}
 return true
}

export function selectImportTemplate(headers:string[],templates:InquiryTemplate[],requestedId=''):InquiryTemplate{
 const active=templates.filter(template=>template.status==='ACTIVE'&&(template.fields?.length||0)>0)
 if(requestedId){const selected=active.find(template=>String(template.id)===requestedId);if(!selected)throw new Error(importText('inactive'));if(!templateAccepts(headers,selected))throw new Error(importText('unsupported'));return selected}
 const knownHeaders=new Set(active.flatMap(template=>(template.fields||[]).map(field=>normalized(field.displayName))))
 const unknown=headers.filter(header=>!knownHeaders.has(normalized(header)))
 if(unknown.length)throw new Error(importText('unknown', { headers: unknown.join('、') }))
 const matches=active.filter(template=>templateAccepts(headers,template))
 if(matches.length===1)return matches[0]
 const defaults=matches.filter(template=>template.isDefault)
 if(defaults.length===1)return defaults[0]
 if(matches.length>1)throw new Error(importText('multiple'))
 throw new Error(importText('unrecognized'))
}

export function productsFromImportedSheet(sheet:DirectSheet,template:InquiryTemplate):Product[]{
 if(sheet.totalRows>10000)throw new Error(importText('maxRows'))
 const columns=new Map<string,number>()
 sheet.columns.forEach((header,index)=>columns.set(normalized(header),index))
 const fields=(template.fields||[]).slice().sort((a,b)=>a.sortOrder-b.sortOrder)
 const products:Product[]=[]
 for(const cells of sheet.rows){
  if(!cells.some(cell=>cell.trim()!==''))continue
  const product=blankProduct();applyTemplateDefaults(product,fields)
  for(const field of fields){const index=columns.get(normalized(field.displayName));if(index!==undefined)setProductTemplateValue(product,field.fieldKey,(cells[index]||'').trim()||field.defaultValue)}
  products.push(product)
 }
 if(!products.length)throw new Error(importText('noRows'))
 return products
}

export function importFieldSummary(field:TemplateField):string{return `${field.displayName}${field.isRequired?' *':''}`}
