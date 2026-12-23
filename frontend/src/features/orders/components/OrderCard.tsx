import { useEffect, useState } from 'react'
import * as Tabs from '@radix-ui/react-tabs'
import { Check, Copy, Download, Info } from 'lucide-react'
import { Button } from '../../../shared/ui/Button'
import { currencyFormatter, stages } from '../presentation'
import type { OrderDetails } from '../types'
import { OrderTimeline } from './OrderTimeline'
import { OrderContents } from './OrderContents'
import { OfferReview } from './OfferReview'
import { PayerDetails } from './PayerDetails'

function CopyNumber({ number }: { number: string }) {
  const [feedback, setFeedback] = useState('')
  useEffect(() => {
    if (!feedback) return
    const timeout = setTimeout(() => setFeedback(''), 2000)
    return () => clearTimeout(timeout)
  }, [feedback])

  async function copy() {
    try {
      await navigator.clipboard.writeText(number)
      setFeedback('Номер скопирован')
    } catch {
      setFeedback('Не удалось скопировать')
    }
  }
  return (
    <span className="relative">
      <Button variant="ghost" size="icon" aria-label="Скопировать номер" title="Скопировать номер" onClick={copy}>
        {feedback === 'Номер скопирован' ? <Check size={18} /> : <Copy size={18} />}
      </Button>
      <span role="status" className="absolute top-full right-0 z-10 rounded-xl bg-ink px-3 py-2 text-sm whitespace-nowrap text-page empty:hidden">
        {feedback}
      </span>
    </span>
  )
}

function stageNote(order: OrderDetails) {
  switch (order.stage) {
    case 'received': return 'Заявка у менеджера. Дальше он подберёт товары поставщиков.'
    case 'matching': return 'После подбора всех товаров сумма может измениться. Затем вы сможете согласовать предложение.'
    case 'offer_review': return 'Подтвердите предложение, чтобы получить счёт, или верните неподходящие позиции на подбор.'
    case 'invoice_pending': return 'Предложение согласовано. После подготовки счёта вы сможете скачать его в PDF.'
    case 'invoice_issued': return 'После подтверждения оплаты начнётся подготовка к доставке.'
    case 'invoice_paid': return 'Оплата подтверждена. Следующий этап — доставка.'
    case 'awaiting_delivery': return 'Ожидаем доставку. После получения товара менеджер отметит заявку как доставленную.'
    case 'delivered': return 'Товар доставлен. Все этапы пройдены.'
  }
}

export function OrderCard({ order }: { order: OrderDetails }) {
  const { label, tone } = stages[order.stage]
  return (
    <article className="order-card" aria-labelledby="order-number">
      <header className="surface overview">
        <div className="panel-title flex flex-wrap items-center gap-x-3 gap-y-1">
          <div className="flex min-w-0 items-center gap-1">
            <h1 id="order-number" className="wrap-anywhere">Заявка № {order.number}</h1>
            <CopyNumber number={order.number} />
          </div>
          <span data-tone={tone} className="stage-label">{label}</span>
        </div>
        <div className="panel-body">
          <dl className="summary">
            <div>
              <dt>{order.totalIsPreliminary ? 'Предварительная сумма' : 'Итоговая сумма'}</dt>
              <dd>
                {order.processedCount > 0
                  ? currencyFormatter(order.currency).format(order.totalKopecks / 100)
                  : <span className="text-xl">Пока неизвестна</span>}
              </dd>
            </div>
            <div>
              <dt>Подобрано</dt>
              <dd>{order.processedCount} из {order.totalCount}</dd>
            </div>
            <div>
              <dt>Оплата</dt>
              <dd>{order.paymentStatus === 'paid' ? 'Оплачено' : 'Не оплачено'}</dd>
            </div>
          </dl>
          <p className="notice">
            <Info size={16} aria-hidden />{stageNote(order)}
          </p>
          <OfferReview order={order} />
          {order.availableActions.includes('download_invoice') && order.invoiceUrl && (
            <Button asChild className="mt-4 w-full sm:w-auto">
              <a href={order.invoiceUrl} download>
                <Download size={17} aria-hidden />
                Скачать счёт (PDF)
              </a>
            </Button>
          )}
        </div>
      </header>
      <OrderTimeline order={order} />
      <Tabs.Root defaultValue="items" className="surface order-data min-w-0">
        <Tabs.List aria-label="Данные заявки" className="flex gap-1 border-b border-line">
          <Tabs.Trigger value="items" className="order-tab">
            Товары <span className="tab-count">{order.totalCount}</span>
          </Tabs.Trigger>
          <Tabs.Trigger value="payer" className="order-tab">Реквизиты</Tabs.Trigger>
        </Tabs.List>
        <Tabs.Content value="items"><OrderContents order={order} /></Tabs.Content>
        <Tabs.Content value="payer"><PayerDetails payer={order.payer} /></Tabs.Content>
      </Tabs.Root>
    </article>
  )
}
