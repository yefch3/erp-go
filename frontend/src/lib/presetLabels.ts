import { uiText } from '../i18n'

// Only substitute known seed values. Custom names and edited fields stay verbatim.
const units: Record<string, string> = {
  "PCS": "个",
  "SET": "套",
  "CTN": "箱",
  "PR": "双",
  "KG": "千克",
  "TON": "吨",
  "CBM": "立方米",
  "M": "米",
}

export function unitName(unit: { code: string; name: string }) {
  return units[unit.code] === unit.name ? uiText('presets.' + unit.code) : unit.name
}

export function categoryName(category: { code: string; name: string }) {
  return category.code === 'DEFAULT' && category.name === '未分类'
    ? uiText('presets.uncategorized') : category.name
}

const customerOptions: Record<'sourceOptions' | 'ownerRoles', Record<string, string>> = {
  sourceOptions: { REFERRAL: '客户转介绍', EXHIBITION: '展会', WEBSITE: '网站', OUTREACH: '主动开发', OTHER: '其他' },
  ownerRoles: { SALES: '销售', FOLLOW_UP: '跟单', DOCUMENT: '单证', FINANCE: '财务', CUSTOMER_SERVICE: '客户服务' },
}

export function customerOptionLabel(group: keyof typeof customerOptions, option: { code: string; label: string }) {
  return customerOptions[group][option.code] === option.label
    ? uiText(`customerArchive.${group}.${option.code}`) : option.label
}

const approvalSteps: Record<string, string> = {
  "销售主管审批": "salesReview",
  "总经理审批": "generalReview",
  "直属上级审批": "managerReview",
  "上级的上级审批": "seniorReview",
  "直属上级确认": "managerConfirm",
  "上级确认": "leadConfirm",
  "部门负责人确认": "departmentConfirm",
  "财务负责人审批": "financeReview",
}

export function approvalStep(name: string) {
  return Object.hasOwn(approvalSteps, name) ? uiText('presets.' + approvalSteps[name]) : name
}

const inspectionLabels: Record<string, string> = {
  "未质检": "notInspected",
  "质检中": "inspecting",
  "质检全部合格": "passed",
  "质检有问题": "failed",
  "读取失败": "loadFailed",
}

export function inspectionLabel(name: string) {
  return Object.hasOwn(inspectionLabels, name) ? uiText('presets.' + inspectionLabels[name]) : name
}

type TemplateIdentity = { templateCode: string; name: string; createdByName?: string }

export function templateName(template: TemplateIdentity) {
  if (template.createdByName && template.createdByName !== 'system') return template.name
  if (template.templateCode === 'SYSTEM_DEFAULT' && template.name === '系统标准询盘模板') {
    return uiText('inquiryWorkspace.systemTemplates.default')
  }
  if (template.templateCode === 'STEEL_DETAILED_DIMENSIONS' && template.name === '钢材详细尺寸模板') {
    return uiText('inquiryWorkspace.systemTemplates.steelDetailed')
  }
  return template.name
}

export function templateDescription(description: string) {
  if (description === '系统内置标准列（毫米尺寸结构）') return uiText('presets.standardColumnsMM')
  if (description === '系统内置标准列') return uiText('presets.standardColumns')
  if (description === '厚度、壁厚、宽度、高度、直径和边长分别独立；不适用的尺寸留空') return uiText('presets.steelColumns')
  return description
}

const originalHeaders: Record<string, string> = {
  "product": "产品",
  "material_standard": "材质/标准",
  "grade": "牌号/等级",
  "thickness": "厚度/壁厚(mm)",
  "width": "宽度/直径/边长1(mm)",
  "custom.height_or_leg2": "高度/边长2(mm)",
  "length_or_form": "长度(mm)",
  "surface_requirement": "表面要求",
  "coating": "涂层/镀层",
  "tolerance": "公差",
  "coil_weight": "卷重(MT)",
  "coil_id": "卷内径(mm)",
  "packaging": "包装",
  "delivery": "交期",
  "payment_terms": "付款条件",
  "incoterm": "贸易术语",
  "port": "港口",
  "quantity_unit": "数量计量单位(MT/PCS等)",
  "remarks": "备注",
  "quantity": "数量",
  "unit_price": "单价",
  "total_price": "总价",
  "custom.thickness_mm": "厚度(mm)",
  "custom.wall_thickness_mm": "壁厚(mm)",
  "custom.width_mm": "宽度(mm)",
  "custom.height_mm": "高度(mm)",
  "custom.diameter_mm": "直径(mm)",
  "custom.leg1_mm": "边长1(mm)",
  "custom.leg2_mm": "边长2(mm)",
}

const specificHeaders: Record<string, string> = {
  thickness: 'presets.thickness',
  width: 'presets.width',
  unit_price: 'presets.price',
  total_price: 'presets.total',
}

export function templateFieldLabel(field: { fieldKey: string; displayName: string }) {
  const { fieldKey, displayName } = field
  if (!fieldKey || !displayName || originalHeaders[fieldKey] !== displayName) return displayName
  return uiText(specificHeaders[fieldKey] ?? 'inquiryProducts.fields.' + fieldKey)
}

const returnFields: Record<string, string> = {
  "产品规格": "productSpec",
  "数量与单位": "qtyUnit",
  "交期": "delivery",
  "付款条件": "terms",
  "贸易术语": "incoterms",
  "目的港": "destinationPort",
  "客户确认": "confirmation",
  "其他": "other",
}

export function returnFieldLabel(field: string) {
  return Object.hasOwn(returnFields, field) ? uiText('presets.' + returnFields[field]) : field
}

const departments: Record<string, string> = {
  "销售部": "salesDepartment",
  "采购部": "purchasingDepartment",
  "财务部": "financeDepartment",
  "物流部": "shippingDepartment",
  "质检部": "qualityDepartment",
}

export function departmentLabel(name: string) {
  return Object.hasOwn(departments, name) ? uiText('presets.' + departments[name]) : name
}
