import type { Payer } from '../types'

export function PayerDetails({ payer }: { payer: Payer }) {
  const fields = [
    ['Плательщик', payer.name],
    ['ИНН', payer.inn],
    ['КПП', payer.kpp],
    ['Адрес', payer.address],
    ['Электронная почта', payer.email],
  ]
  return (
    <dl className="divide-y divide-line text-sm">
      {fields.map(([label, value]) => (
        <div key={label} className="grid gap-1 py-4 sm:grid-cols-[12rem_1fr]">
          <dt className="text-sm text-muted sm:leading-6">{label}</dt>
          <dd className="font-medium wrap-anywhere">{value ?? '—'}</dd>
        </div>
      ))}
    </dl>
  )
}
