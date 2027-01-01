export function newLine() {
  return {
    key: Array.from(globalThis.crypto.getRandomValues(new Uint8Array(16)),v=>v.toString(16).padStart(2,'0')).join(''), date: '', endDate: '', origin: '', destination: '', item: '',
    reason: '', toll: '', fuel: '', other: '', quantity: '', price: '', remark: '', subtotal: '',
  }
}
export type ClaimLine = ReturnType<typeof newLine>
export function columns(type: string): (keyof ClaimLine)[] {
  if (type === 'TRAVEL') return ['date','origin','destination','reason','toll','fuel','other','remark']
  if (type === 'OFFICE_SUPPLIES') return ['date','item','quantity','price','remark']
  return ['date','item','reason','other','remark']
}
export function duplicateLine(line: ClaimLine, returnPurpose?: string): ClaimLine {
  const copy = newLine()
  if (returnPurpose !== undefined) {
    return {...copy, date:line.endDate || line.date, origin:line.destination,
      destination:line.origin, reason:returnPurpose}
  }
  return {...line, key:copy.key, subtotal:''}
}
export function cents(value: string) {
  if (!/^\d{1,16}(\.\d{1,2})?$/.test(value)) return -1n
  const [whole, fractional=''] = value.split('.')
  return BigInt(whole)*100n + BigInt(fractional.padEnd(2,'0'))
}
export function money(n: bigint) {
  return n < 0n ? '—' : (n/100n).toString() + '.' + (n%100n).toString().padStart(2,'0')
}
export function subtotal(type: string, line: ClaimLine) {
  if (type === 'OFFICE_SUPPLIES') {
    return /^\d{1,16}$/.test(line.quantity) ? BigInt(line.quantity)*cents(line.price) : -1n
  }
  const amounts = (type==='TRAVEL' ? [line.toll,line.fuel,line.other] : [line.other]).map(x=>cents(x||'0'))
  return amounts.some(x=>x<0n) ? -1n : amounts.reduce((a,b)=>a+b,0n)
}
export function lineTotal(type: string, lines: ClaimLine[]) {
  const values = lines.map(l=>subtotal(type,l))
  return values.some(v=>v<0n) ? '—' : money(values.reduce((a,b)=>a+b,0n))
}
export function validLine(type:string,l:ClaimLine) {
  if (!l.date || subtotal(type,l)<=0n) return false
  return type==='TRAVEL' ? !!(l.origin.trim() && l.destination.trim() && (!l.endDate || l.endDate>=l.date)) : !!l.item.trim()
}
export function totals(rows: {currency:string;amount:string}[]) {
  const sums = new Map<string,bigint>()
  for (const r of rows) {
    const amount = cents(r.amount)
    if (amount < 0n || !r.currency) return '—'
    sums.set(r.currency,(sums.get(r.currency)??0n)+amount)
  }
  return Array.from(sums,([code,n])=>code+' '+money(n)).join(' · ')
}

export interface ApprovalRow {
  instance: { submitterId:string; submitterName:string; bizType:string; bizId:string; bizSummary:string; id:string; bizNo:string }
  task: { id:string; nodeName:string }
}
export function groupClaims<T extends ApprovalRow>(rows:T[]) {
  const groups = new Map<string,T[]>()
  const result: (T & {claims?: T[]})[] = []
  for (const row of rows) {
    const {bizType,submitterId,bizId} = row.instance
    if (bizType!=='TRAVEL_REIMBURSEMENT') {result.push(row);continue}
    const key = submitterId && submitterId!=='0' ? submitterId : 'claim-'+bizId
    const group = groups.get(key)
    if (group) group.push(row)
    else {
      const claims = [row]
      groups.set(key,claims)
      result.push({...row,claims})
    }
  }
  return result
}
export function claimSummary(row:ApprovalRow) {
  try {return JSON.parse(row.instance.bizSummary) || {}} catch {return {}}
}
