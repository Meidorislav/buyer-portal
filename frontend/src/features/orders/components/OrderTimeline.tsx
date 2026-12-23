import { Check } from 'lucide-react'
import type { OrderDetails, OrderStage } from '../types'

// The API supplies the completed, current and next stages, but not the remaining path.
const path: { id: 'created' | OrderStage; label: string }[] = [
  { id: 'created', label: 'Заявка сформирована' },
  { id: 'received', label: 'Заявка получена' },
  { id: 'matching', label: 'Подбор товаров' },
  { id: 'offer_review', label: 'Согласование предложения' },
  { id: 'invoice_pending', label: 'Подготовка счёта' },
  { id: 'invoice_issued', label: 'Счёт выставлен' },
  { id: 'invoice_paid', label: 'Счёт оплачен' },
  { id: 'awaiting_delivery', label: 'Ожидается доставка' },
  { id: 'delivered', label: 'Товар доставлен' },
]

export function OrderTimeline({ order }: { order: OrderDetails }) {
  const index = path.findIndex(({ id }) => id === order.stage)
  return (
    <section className="surface timeline" aria-labelledby="timeline-heading">
      <div className="flex items-baseline justify-between gap-2">
        <h2 id="timeline-heading">Ход заявки</h2>
        <span className="text-sm text-muted">Этап {index + 1} из {path.length}</span>
      </div>
      <ol className="mt-4">
        {path.map(({ id, label }) => {
          const done = order.completedStages.includes(id)
          const current = id === order.stage
          const next = id === order.nextStage
          return (
            <li key={id} aria-current={current ? 'step' : undefined} className={done ? 'done' : undefined}>
              <span className="marker" aria-hidden>{done && <Check size={12} />}</span>
              <span>
                {done && <span className="sr-only">Пройдено. </span>}
                {label}
              </span>
              {current && <span className="step-tag">Сейчас</span>}
              {next && <span className="text-xs">Далее</span>}
            </li>
          )
        })}
      </ol>
    </section>
  )
}
