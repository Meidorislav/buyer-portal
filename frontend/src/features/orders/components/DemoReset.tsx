import { useEffect } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { RotateCcw } from 'lucide-react'
import { Button } from '../../../shared/ui/Button'
import { resetDemo } from '../api/orders'

export function DemoReset() {
  const client = useQueryClient()
  const { mutate, reset, isPending, isSuccess, isError } = useMutation({
    mutationFn: resetDemo,
    onSuccess: () => client.resetQueries({ queryKey: ['orders'] }),
  })

  useEffect(() => {
    if (!isSuccess) return
    const timer = window.setTimeout(reset, 3500)
    return () => window.clearTimeout(timer)
  }, [isSuccess, reset])

  const feedback = isError ? 'Не удалось сбросить демо. Попробуйте ещё раз.'
    : isSuccess ? 'Заявка № 853935 снова на согласовании.' : null

  return (
    <div className="demo-reset mt-6 grid justify-items-center gap-2 text-center">
      <Button onClick={() => mutate()} disabled={isPending} aria-describedby="demo-hint">
        <RotateCcw size={16} aria-hidden className={isPending ? 'animate-spin' : ''} />
        {isPending ? 'Сбрасываем…' : 'Сбросить демо'}
      </Button>
      <p id="demo-hint" role="status" className="max-w-72 text-xs leading-relaxed text-muted">
        {feedback ?? (
          <span className="demo-hint">
            Вернёт заявку № 853935 на согласование и удалит её счёт. Можно снова проверить подтверждение и возврат на подбор.
          </span>
        )}
      </p>
    </div>
  )
}
