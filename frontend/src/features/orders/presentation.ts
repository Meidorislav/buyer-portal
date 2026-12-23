import { ClipboardCheck, PackageCheck, PackageSearch, ReceiptText, Truck } from 'lucide-react'
import type { OrderStage } from './types'

export const stages = {
  received: { label: 'Заявка получена', icon: ClipboardCheck, tone: 'blue' },
  matching: { label: 'Подбор товаров', icon: PackageSearch, tone: 'blue' },
  offer_review: { label: 'На согласовании', icon: ClipboardCheck, tone: 'amber' },
  invoice_pending: { label: 'Готовим счёт', icon: ReceiptText, tone: 'blue' },
  invoice_issued: { label: 'Счёт выставлен', icon: ReceiptText, tone: 'teal' },
  invoice_paid: { label: 'Счёт оплачен', icon: ReceiptText, tone: 'teal' },
  awaiting_delivery: { label: 'Ожидается доставка', icon: Truck, tone: 'blue' },
  delivered: { label: 'Доставлено', icon: PackageCheck, tone: 'teal' },
} satisfies Record<OrderStage, { label: string; icon: typeof Truck; tone: string }>

export function currencyFormatter(currency: string) {
  return new Intl.NumberFormat('ru-RU', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  })
}

export const quantityFormatter = new Intl.NumberFormat('ru-RU')
