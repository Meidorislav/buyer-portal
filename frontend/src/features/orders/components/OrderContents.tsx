import { currencyFormatter, quantityFormatter } from '../presentation'
import type { OrderDetails } from '../types'

export function OrderContents({ order }: { order: OrderDetails }) {
  const money = currencyFormatter(order.currency)
  if (!order.items.length) return <p className="p-6 text-muted">В заявке пока нет товаров</p>

  return (
    <table className="contents-table w-full text-left tabular-nums">
      <caption className="sr-only">Товары в заявке № {order.number}</caption>
      <thead>
        <tr>
          <th scope="col">№</th>
          <th scope="col">Наименование</th>
          <th scope="col">Кол-во</th>
          <th scope="col">Цена</th>
          <th scope="col">Сумма</th>
        </tr>
      </thead>
      <tbody>
        {order.items.map((item) => (
          <tr key={item.id}>
            <td className="text-sm text-muted">{item.lineNumber}</td>
            <th scope="row" className="font-normal wrap-anywhere">{item.clientName}</th>
            <td className="quantity">{quantityFormatter.format(item.quantity)} {item.unit}</td>
            {item.status === 'matched' ? (
              <>
                <td className="price">{money.format(item.unitPriceKopecks / 100)}</td>
                <td className="font-medium">{money.format(item.lineTotalKopecks / 100)}</td>
              </>
            ) : (
              <td colSpan={2} className="text-sm text-muted">Ожидает подбора</td>
            )}
          </tr>
        ))}
      </tbody>
    </table>
  )
}
