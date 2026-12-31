import { expect, it, vi } from 'vitest'
import { scheduleLookup } from './scheduleLookup'
import { fields, type ImportRow, type ScheduleValues } from './scheduleImport'

const get = vi.hoisted(() => vi.fn())
vi.mock('../api', () => ({ get, quietErrors: {} }))
const user = { employeeId: '7', employeeName: 'QA', can: () => true }
function sample(): ImportRow {
  const values = Object.fromEntries(fields.map(key => [key, ''])) as ScheduleValues
  return { line: 2, errors: [], values: { ...values, portOfLoading: 'cnsha', portOfDischarge: 'Rotterdam' } }
}

it('matches exact active directory records and reuses lookups only within a single import', async () => {
  const ports = [{ id: '1', unlocode: 'CNSHA', nameZh: '上海' }, { id: '2', nameEn: 'Rotterdam' }]
  get.mockResolvedValue({ ports })
  const resolve = scheduleLookup(user, 'zh', key => key)
  const first = sample()
  expect(await resolve(first)).toEqual({ loadingPortId: '1', dischargePortId: '2', responsibleEmployeeId: '7' })
  expect(first.values.responsibleName).toBe('QA')
  await resolve(sample())
  expect(get).toHaveBeenCalledTimes(2)
  get.mockResolvedValue({ ports: [...ports, { id: '3', nameEn: 'Rotterdam' }] })
  const ambiguous = sample()
  await scheduleLookup(user, 'zh', key => key)(ambiguous)
  expect(ambiguous.errors).toEqual(['unmatched'])
})

it('resolves employee and customer codes and deduplicates a supplier with both roles', async () => {
  get.mockResolvedValue({ ports: [{ id: '1', unlocode: 'CNSHA' }, { id: '2', nameEn: 'Rotterdam' }],
    employees: [{ id: '12', name: 'Alice', employeeNo: 'E12' }], customers: [{ id: '8', code: 'CU08', name: 'Demo' }],
    suppliers: [{ id: '9', name: 'Ocean' }] })
  const row = sample()
  Object.assign(row.values, { responsibleName: 'E12', customerName: 'CU08', carrierForwarder: 'Ocean' })
  expect(await scheduleLookup(user, 'en', key => key)(row)).toMatchObject({ responsibleEmployeeId: '12', customerId: '8', carrierId: '9' })
  expect(row.values.responsibleName).toBe('Alice')
  expect(row.errors).toEqual([])
})
