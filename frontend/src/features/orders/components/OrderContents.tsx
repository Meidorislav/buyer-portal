import { Truck } from 'lucide-react'
import { currencyFormatter, quantityFormatter } from '../presentation'
import type { OrderDetails, OrderItem } from '../types'
import './OrderContents.css'

function SupplierOffer({ item }: { item: OrderItem }) {
  if (item.status === 'pending') {
    return <span className="stage-label" data-tone="amber">Ожидает подбора</span>
  }

  return (
    <>
      <span className="product-name">{item.supplierName}</span>
      {item.supplierSku && <span className="sku">Арт. {item.supplierSku}</span>}
      <div className="shipping">
        <Truck size={16} aria-hidden />
        <span>
          <span className="shipping-label">Отгрузка</span>
          {item.shippingEta || 'Срок уточняется'}
        </span>
      </div>
    </>
  )
}

export function OrderContents({ order }: { order: OrderDetails }) {
  const money = currencyFormatter(order.currency)
  if (!order.items.length) return <p className="p-6 text-muted">В заявке пока нет товаров</p>

  return (
    <table className="contents-table w-full text-left tabular-nums">
      <caption className="sr-only">Товары в заявке № {order.number}</caption>
      <thead>
        <tr>
          <th scope="col">№</th>
          <th scope="col">В заявке</th>
          <th scope="col">Предложение поставщика</th>
          <th scope="col" className="text-right">Сумма</th>
        </tr>
      </thead>
      <tbody>
        {order.items.map((item) => (
          <tr key={item.id}>
            <td className="line-number">
              <span className="mobile-label" aria-hidden>№ </span>{item.lineNumber}
            </td>
            <th scope="row" className="request">
              <span className="mobile-label" aria-hidden>В заявке</span>
              <span className="product-name">{item.clientName}</span>
            </th>
            <td className="offer">
              <span className="mobile-label" aria-hidden>Предложение поставщика</span>
              <SupplierOffer item={item} />
            </td>
            <td>
              <div className="line-amount">
                <span className="text-muted">
                  <span className="sr-only">Количество </span>
                  {quantityFormatter.format(item.quantity)} {item.unit}
                  {item.status === 'matched' && (
                    <>
                      <span aria-hidden> × </span>
                      <span className="sr-only">Цена за единицу </span>
                      {money.format(item.unitPriceKopecks / 100)}
                    </>
                  )}
                </span>
                {item.status === 'matched' ? (
                  <strong className="font-semibold">
                    <span className="sr-only">Сумма </span>
                    {money.format(item.lineTotalKopecks / 100)}
                  </strong>
                ) : (
                  <span className="text-muted">
                    <span className="mobile-label">Цена и сумма пока неизвестны</span>
                    <span className="desktop-label">Пока неизвестно</span>
                  </span>
                )}
              </div>
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
