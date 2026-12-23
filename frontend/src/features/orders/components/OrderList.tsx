import { ChevronRight } from 'lucide-react'
import { Link } from 'react-router-dom'
import { stages } from '../presentation'
import type { OrderSummary } from '../types'

interface OrderListProps {
  orders: OrderSummary[]
  selected?: string
}

export function OrderList({ orders, selected }: OrderListProps) {
  return (
    <nav aria-label="Список заявок">
      {orders.map(({ number, stage }) => {
        const { label, icon: Icon } = stages[stage]
        return (
          <Link
            key={number}
            to={`/orders/${encodeURIComponent(number)}`}
            aria-current={number === selected ? 'page' : undefined}
            className="order-link"
          >
            <Icon size={18} aria-hidden />
            <span className="min-w-0 grow">
              <span className="block font-medium wrap-anywhere">№ {number}</span>
              <span className="mt-0.5 block text-sm text-muted">{label}</span>
            </span>
            <ChevronRight className="text-muted lg:hidden" size={16} aria-hidden />
          </Link>
        )
      })}
    </nav>
  )
}
