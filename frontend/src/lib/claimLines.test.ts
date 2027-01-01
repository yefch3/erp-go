import {describe,expect,it} from 'vitest'
import {approvalMonth,validMonth,duplicateLine,groupClaims,lineTotal,newLine,totals,validLine} from './claimLines'

describe('reimbursement detail and review',()=>{
  it('calculates a trip without floating point rounding',()=>{
    const lines=[[28,0],[28,0],[183,252],[138,180],[140,165],[68,0],[68,0]].map(([toll,fuel])=>({
      ...newLine(),toll:String(toll),fuel:String(fuel),
    }))
    expect(lineTotal('TRAVEL',lines)).toBe('1250.00')
    const l={...newLine(),quantity:'3',price:'0.10',other:'800'}
    expect(lineTotal('OFFICE_SUPPLIES',[l])).toBe('0.30')
    expect(lineTotal('OTHER',[l])).toBe('800.00')
    expect(validLine('OTHER',{...l,date:'2026-11-11',item:'item',other:'0.001'})).toBe(false)
  })
  it('creates independent copies and a return trip without amounts or receipts',()=>{
    const line={...newLine(),date:'2026-12-08',endDate:'2026-12-09',origin:'A',destination:'B',toll:'10',fuel:'1',other:'2',subtotal:'13.00'}
    const copy=duplicateLine(line)
    expect(copy.key).not.toBe(line.key)
    expect(lineTotal('TRAVEL',[copy])).toBe('13.00')
    const back=duplicateLine(line,'Return')
    expect(back.key).not.toBe(line.key)
    expect(back).toMatchObject({date:line.endDate,endDate:'',origin:'B',destination:'A',reason:'Return',toll:'',fuel:'',other:'',subtotal:''})
    expect(validLine('TRAVEL',back)).toBe(false)
  })
  it('keeps currencies separate',()=>{
    expect(totals([{currency:'CNY',amount:'1250'},{currency:'USD',amount:'50.5'},{currency:'CNY',amount:'436'}])).toBe('CNY 1686.00 · USD 50.50')
  })
  it('groups only claims by employee ID, never by name',()=>{
    const row=(submitterId:string,id:string,bizType='TRAVEL_REIMBURSEMENT')=>({
      instance:{id,bizType,submittedAt:'2027-01-02T01:00:00Z',submitterId,submitterName:'Lee',bizId:id,bizSummary:'',bizNo:id},task:{id,nodeName:''},
    })
    const grouped=groupClaims([row('1','1'),row('1','2','CONTRACT'),row('2','3'),row('1','4')])
    expect(grouped.map(r=>r.claims?.length)).toEqual([2,undefined,1])
  })
  it('groups by explicit year and month, falling back to Shanghai submission time for legacy claims',()=>{
    const row=(id:string,month?:string)=>({
      instance:{id,submitterId:'1',submitterName:'Lee',bizId:id,bizNo:id,bizType:'TRAVEL_REIMBURSEMENT',
        submittedAt:'2026-12-31T16:01:00Z',bizSummary:JSON.stringify({reimbursement_month:month,expense_date:'2026-11-30'})},
      task:{id,nodeName:''},
    })
    const rows=[row('1','2026-12'),row('2','2027-01'),row('3','2026-01'),row('4','2026-12'),row('5')]
    expect(approvalMonth(rows[4])).toBe('2027-01')
    expect(groupClaims(rows).map(g=>g.claims?.map(r=>r.task.id))).toEqual([['1','4'],['2','5'],['3']])
    expect(['0000-01','2026-13','2026-1',''].some(validMonth)).toBe(false)
  })
})
