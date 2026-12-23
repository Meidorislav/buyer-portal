import { requestJson, requestPdf } from '../../../shared/api/client.ts'
import type { OfferDecision, OrderDetails, OrderSummary } from '../types.ts'

const ordersPath = '/api/v1/orders'

function orderPath(orderNumber: string) {
  return `${ordersPath}/${encodeURIComponent(orderNumber)}`
}

export function listOrders(signal?: AbortSignal) {
  return requestJson<OrderSummary[]>(ordersPath, { signal })
}

export function getOrder(orderNumber: string, signal?: AbortSignal) {
  return requestJson<OrderDetails>(orderPath(orderNumber), { signal })
}

export function submitOfferDecision(
  orderNumber: string,
  decision: OfferDecision,
  signal?: AbortSignal,
) {
  return requestJson<OrderSummary>(`${orderPath(orderNumber)}/offer-decision`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(decision),
    signal,
  })
}

export function getInvoice(orderNumber: string, signal?: AbortSignal) {
  return requestPdf(`${orderPath(orderNumber)}/invoice`, signal)
}

export function resetDemo() {
  return requestJson<{ ok: boolean }>('/api/v1/demo/reset', { method: 'POST' })
}
