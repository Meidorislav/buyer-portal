export type OrderStage =
  | 'received'
  | 'matching'
  | 'offer_review'
  | 'invoice_pending'
  | 'invoice_issued'
  | 'invoice_paid'
  | 'awaiting_delivery'
  | 'delivered'

export type PaymentStatus = 'unpaid' | 'paid'

export type OrderAction =
  | 'approve_offer'
  | 'return_for_matching'
  | 'issue_invoice'
  | 'download_invoice'

export interface OrderSummary {
  number: string
  stage: OrderStage
  paymentStatus: PaymentStatus
}

export interface Payer {
  name: string
  inn: string
  kpp: string | null
  address: string
  email: string | null
}

interface OrderItemBase {
  id: number
  lineNumber: number
  clientName: string
  quantity: number
  unit: string
}

interface PendingItem extends OrderItemBase {
  status: 'pending'
  supplierName: null
  supplierSku: null
  unitPriceKopecks: null
  lineTotalKopecks: null
  shippingEta: null
}

interface MatchedItem extends OrderItemBase {
  status: 'matched'
  supplierName: string
  supplierSku: string | null
  unitPriceKopecks: number
  lineTotalKopecks: number
  shippingEta: string | null
}

export type OrderItem = PendingItem | MatchedItem

export interface OrderDetails extends OrderSummary {
  currency: string
  payer: Payer
  items: OrderItem[]
  processedCount: number
  totalCount: number
  totalKopecks: number
  totalIsPreliminary: boolean
  completedStages: ('created' | OrderStage)[]
  nextStage: OrderStage | null
  availableActions: OrderAction[]
  invoiceUrl?: string
}

export type OfferDecision =
  | { decision: 'approve'; itemIds?: never }
  | { decision: 'reject'; itemIds: readonly [number, ...number[]] }
