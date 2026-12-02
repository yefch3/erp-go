export interface DeliveryQualityTask {
  status: string
  procurementHandlingStatus?: string
  lines: Array<{
    requestedQty: string
    qualifiedQty: string
    finalResult: string
  }>
}

// This is an early UI explanation. The delivery service rechecks the current
// order, inspection evidence and quantities before accepting the operation.
export function hasPassedDeliveryInspection(tasks: readonly DeliveryQualityTask[]): boolean {
  return tasks.length > 0 && tasks.every(task =>
    task.status === 'COMPLETED' && task.procurementHandlingStatus !== 'PENDING' &&
    task.lines.length > 0 && task.lines.every(line => {
      const requested = Number(line.requestedQty)
      const qualified = Number(line.qualifiedQty)
      return line.finalResult === 'PASS' && Number.isFinite(requested) && requested > 0 &&
        Number.isFinite(qualified) && qualified >= requested
    }),
  )
}

export function orderInspectionTag(tasks: readonly DeliveryQualityTask[]) {
  if (hasPassedDeliveryInspection(tasks)) return { label: '质检全部合格', type: 'success' } as const
  if (tasks.some(task => task.status === 'REINSPECTION' || task.procurementHandlingStatus === 'PENDING' ||
    task.lines.some(line => ['PARTIAL', 'FAIL'].includes(line.finalResult)))) {
    return { label: '质检有问题', type: 'warning' } as const
  }
  if (tasks.some(task => task.status !== 'WAITING')) return { label: '质检中', type: 'primary' } as const
  return { label: '未质检', type: 'info' } as const
}
