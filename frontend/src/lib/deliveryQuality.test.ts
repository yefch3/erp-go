import { describe, expect, it } from 'vitest'
import { hasPassedDeliveryInspection, orderInspectionTag, type DeliveryQualityTask } from './deliveryQuality'

const passed = (): DeliveryQualityTask => ({
  status: 'COMPLETED',
  lines: [{ requestedQty: '10.0000', qualifiedQty: '10', finalResult: 'PASS' }],
})

describe('delivery inspection feedback', () => {
  it('distinguishes waiting and ongoing work from recorded defects and full acceptance', () => {
    const pending = { requestedQty: '10', qualifiedQty: '0', finalResult: 'PENDING' }
    expect(orderInspectionTag([]).label).toBe('未质检')
    expect(orderInspectionTag([{ status: 'WAITING', lines: [pending] }]).label).toBe('未质检')
    expect(orderInspectionTag([{ status: 'IN_PROGRESS', lines: [pending] }]).label).toBe('质检中')
    for (const finalResult of ['PARTIAL', 'FAIL']) {
      expect(orderInspectionTag([{ status: 'IN_PROGRESS', lines: [{ ...pending, finalResult }] }]).label).toBe('质检有问题')
    }
    expect(orderInspectionTag([{ ...passed(), status: 'REINSPECTION' }]).label).toBe('质检有问题')
    expect(orderInspectionTag([passed()]).label).toBe('质检全部合格')
  })

  it('does not label missing or empty inspections as passed', () => {
    expect(hasPassedDeliveryInspection([])).toBe(false)
    expect(hasPassedDeliveryInspection([{ status: 'COMPLETED', lines: [] }])).toBe(false)
  })

  it.each(['WAITING', 'IN_PROGRESS', 'REINSPECTION'])('blocks %s even with stale passed lines', status => {
    expect(hasPassedDeliveryInspection([{ ...passed(), status }])).toBe(false)
  })

  it('blocks unresolved defects and administrative completion', () => {
    expect(hasPassedDeliveryInspection([{ ...passed(), procurementHandlingStatus: 'PENDING' }])).toBe(false)
    for (const result of ['PENDING', 'PARTIAL', 'FAIL']) {
      expect(hasPassedDeliveryInspection([{ status: 'COMPLETED', lines: [
        { requestedQty: '10', qualifiedQty: '8', finalResult: result },
      ] }])).toBe(false)
    }
  })

  it('requires every task and its full inspected quantity to pass', () => {
    expect(hasPassedDeliveryInspection([passed()])).toBe(true)
    expect(hasPassedDeliveryInspection([passed(), { ...passed(), status: 'WAITING' }])).toBe(false)
    expect(hasPassedDeliveryInspection([{ status: 'COMPLETED', lines: [
      { requestedQty: '10', qualifiedQty: '9', finalResult: 'PASS' },
    ] }])).toBe(false)
  })
})
