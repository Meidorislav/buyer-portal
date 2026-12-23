import { useLayoutEffect, useRef, useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Check, CircleCheck, LoaderCircle, RotateCcw, X } from 'lucide-react'
import { ApiError } from '../../../shared/api/client'
import { Button } from '../../../shared/ui/Button'
import { submitOfferDecision } from '../api/orders'
import { currencyFormatter, quantityFormatter } from '../presentation'
import type { OfferDecision, OrderDetails } from '../types'
import './OfferReview.css'

type Decision = OfferDecision['decision']

function errorMessage(error: Error) {
  if (error instanceof ApiError) {
    if (error.status === 409) return 'Заявка уже изменилась. Проверьте её текущий статус.'
    if (error.status === 400) return 'Не удалось сохранить решение. Проверьте выбранные позиции.'
  }
  return 'Не удалось получить подтверждение от сервера. Проверьте статус заявки перед повторной отправкой.'
}

interface DecisionDialogProps {
  order: OrderDetails
  mode: Decision
  pending: boolean
  error: Error | null
  onSubmit: (decision: OfferDecision) => void
  onDismiss: () => void
}

function DecisionDialog({ order, mode, pending, error, onSubmit, onDismiss }: DecisionDialogProps) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [selected, setSelected] = useState<number[]>([])
  const approve = mode === 'approve'
  const money = currencyFormatter(order.currency)

  useLayoutEffect(() => {
    const element = dialog.current!
    element.showModal()
    return () => element.close()
  }, [])

  function toggle(id: number) {
    setSelected((ids) => ids.includes(id) ? ids.filter((value) => value !== id) : [...ids, id])
  }

  function submit() {
    if (pending) return
    if (approve) {
      onSubmit({ decision: 'approve' })
    } else {
      const [first, ...rest] = selected
      if (first !== undefined) onSubmit({ decision: 'reject', itemIds: [first, ...rest] })
    }
  }

  return (
    <dialog
      ref={dialog}
      className="decision-dialog"
      aria-labelledby="decision-title"
      aria-describedby="decision-description"
      aria-busy={pending}
      onCancel={(event) => {
        event.preventDefault()
        if (!pending) onDismiss()
      }}
    >
      <header>
        <div className="flex items-start justify-between gap-2">
          <div>
            <p className="mb-1 text-sm text-muted">Заявка № {order.number}</p>
            <h2 id="decision-title">{approve ? 'Подтвердить предложение?' : 'Вернуть на подбор'}</h2>
          </div>
          <Button size="icon" variant="ghost" aria-label="Закрыть" disabled={pending} onClick={onDismiss}>
            <X size={18} />
          </Button>
        </div>
        <p id="decision-description" className="mt-2 text-sm text-muted">
          {approve
            ? 'Вы подтверждаете все позиции. По ним мы выставим счёт.'
            : 'Отметьте позиции, для которых нужно подобрать замену. Остальные товары сохранятся.'}
        </p>
      </header>

      <ul className="decision-items" aria-label="Позиции предложения">
        {order.items.map((item) => {
          const description = (
            <span className="grid min-w-0 gap-1 wrap-anywhere">
              <span className="font-medium">№ {item.lineNumber} · {item.clientName}</span>
              <span className="text-sm text-muted">{item.supplierName}</span>
              <span className="text-sm tabular-nums">
                {quantityFormatter.format(item.quantity)} {item.unit}
                {item.lineTotalKopecks !== null && ` · ${money.format(item.lineTotalKopecks / 100)}`}
              </span>
            </span>
          )
          return (
            <li key={item.id}>
              {approve ? <div>{description}</div> : (
                <label>
                  <input
                    type="checkbox"
                    checked={selected.includes(item.id)}
                    disabled={pending}
                    onChange={() => toggle(item.id)}
                  />
                  {description}
                </label>
              )}
            </li>
          )
        })}
      </ul>

      <footer>
        <div className="flex items-baseline justify-between gap-2 text-sm" role="status">
          {approve ? (
            <>Сумма счёта <strong className="text-lg">{money.format(order.totalKopecks / 100)}</strong></>
          ) : (
            <>Выбрано позиций <strong>{selected.length} из {order.items.length}</strong></>
          )}
        </div>
        {error && <p className="mt-3 text-sm" role="alert">{errorMessage(error)}</p>}
        <div className="decision-buttons">
          <Button className="decision-primary" disabled={pending || (!approve && !selected.length)} onClick={submit}>
            {pending && <LoaderCircle size={16} className="animate-spin" aria-hidden />}
            {pending ? 'Отправляем…' : approve ? 'Подтвердить' : 'Вернуть на подбор'}
          </Button>
          <Button disabled={pending} onClick={onDismiss}>Отмена</Button>
        </div>
      </footer>
    </dialog>
  )
}

export function OfferReview({ order }: { order: OrderDetails }) {
  const [review, setReview] = useState<{ mode: Decision; order: OrderDetails } | null>(null)
  const client = useQueryClient()
  const decision = useMutation({
    mutationFn: (body: OfferDecision) => submitOfferDecision(order.number, body),
    // Refresh both the summary and the full order, including decisions made in another tab.
    onSettled: () => client.invalidateQueries({ queryKey: ['orders'] }),
  })

  const canApprove = order.availableActions.includes('approve_offer')
  const canReturn = order.availableActions.includes('return_for_matching')

  function submit(body: OfferDecision) {
    decision.mutate(body, {
      onSettled: (_, error) => {
        if (!error || (error instanceof ApiError && error.status === 409)) {
          setReview(null)
          window.scrollTo(0, 0)
        }
      },
    })
  }

  if (decision.isSuccess && decision.data.stage === order.stage) {
    return (
      <p className="mt-3 flex items-center gap-2 text-sm font-medium" role="status">
        <CircleCheck size={17} aria-hidden />
        {decision.variables.decision === 'approve'
          ? 'Предложение подтверждено. Счёт выставлен.'
          : 'Выбранные позиции возвращены на подбор.'}
      </p>
    )
  }

  if (!canApprove && !canReturn) {
    return decision.error && <p className="mt-3 text-sm" role="alert">{errorMessage(decision.error)}</p>
  }

  return (
    <>
      <div className="decision-buttons">
        {canApprove && (
          <Button className="decision-primary" aria-haspopup="dialog" onClick={() => setReview({ mode: 'approve', order })}>
            <Check size={17} aria-hidden />Подтвердить предложение
          </Button>
        )}
        {canReturn && (
          <Button aria-haspopup="dialog" onClick={() => setReview({ mode: 'reject', order })}>
            <RotateCcw size={16} aria-hidden />Вернуть на подбор
          </Button>
        )}
      </div>
      {review?.order === order && (
        <DecisionDialog
          order={order}
          mode={review.mode}
          pending={decision.isPending}
          error={decision.error}
          onSubmit={submit}
          onDismiss={() => {
            decision.reset()
            setReview(null)
          }}
        />
      )}
    </>
  )
}
