import { useEffect, useState, useSyncExternalStore } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { ChevronLeft, RefreshCw, Search, SearchX } from 'lucide-react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { getOrder, listOrders } from '../features/orders/api/orders'
import { DemoReset } from '../features/orders/components/DemoReset'
import { OrderCard } from '../features/orders/components/OrderCard'
import { OrderList } from '../features/orders/components/OrderList'
import { ApiError } from '../shared/api/client'
import { Appearance, useAppearance } from '../app/Appearance'
import { Button } from '../shared/ui/Button'

const wideScreen = window.matchMedia('(min-width: 64rem)')

function subscribeToWidth(notify: () => void) {
  wideScreen.addEventListener('change', notify)
  return () => wideScreen.removeEventListener('change', notify)
}

function normalizeNumber(value: string) {
  return value.replace(/[№#\s]/g, '').toLowerCase()
}

function Details({ number }: { number: string }) {
  const query = useQuery({
    queryKey: ['orders', number],
    queryFn: ({ signal }) => getOrder(number, signal),
  })
  if (query.isPending) return <p className="surface p-6" role="status">Загружаем заявку…</p>
  if (query.isError) {
    const missing = query.error instanceof ApiError && query.error.status === 404
    return (
      <div role="alert" className="surface grid justify-items-start gap-4 p-6">
        {missing ? 'Заявка не найдена' : 'Не удалось загрузить заявку'}
        {missing
          ? <Button asChild><Link to="/orders">Все заявки</Link></Button>
          : <Button onClick={() => query.refetch()}>Повторить</Button>}
      </div>
    )
  }
  return <OrderCard order={query.data} />
}

export function OrdersPage() {
  const { number } = useParams()
  const appearance = useAppearance()
  const navigate = useNavigate()
  const splitView = useSyncExternalStore(subscribeToWidth, () => wideScreen.matches)
  const showList = splitView || !number
  const [search, setSearch] = useState('')
  const client = useQueryClient()
  const list = useQuery({
    queryKey: ['orders'],
    queryFn: ({ signal }) => listOrders(signal),
    enabled: showList,
  })
  const term = normalizeNumber(search)
  const orders = list.data?.filter((item) => normalizeNumber(item.number).includes(term)) ?? []
  const selected = number ?? (splitView ? orders[0]?.number : undefined)

  function filterOrders(value: string) {
    setSearch(value)
    if (number && !normalizeNumber(number).includes(normalizeNumber(value))) {
      navigate('/orders', { replace: true })
    }
  }

  useEffect(() => {
    window.scrollTo(0, 0)
    document.title = number ? `Заявка № ${number} · Plazma Online` : 'Мои заявки · Plazma Online'
  }, [number])

  const searchField = (
    <label className="glass-control search-field">
      <Search size={16} aria-hidden />
      <input type="search" aria-label="Поиск по номеру" placeholder="Поиск по номеру"
        value={search} onChange={(event) => filterOrders(event.target.value)} />
    </label>
  )

  return (
    <div className="portal" data-theme={appearance.mode}>
      <header className="topbar">
        <Link to="/orders" onClick={() => setSearch('')} className="brand">
          <svg width="26" height="24" viewBox="0 0 26 24" fill="none" stroke="currentColor" aria-hidden>
            <circle cx="10" cy="12" r="8" />
            <circle cx="16" cy="12" r="8" />
          </svg>
          Plazma Online
        </Link>
        {splitView && searchField}
        {!showList && (
          <Button asChild className="back">
            <Link to="/orders" onClick={() => setSearch('')}>
              <ChevronLeft size={15} />Все заявки
            </Link>
          </Button>
        )}
        <Appearance {...appearance} />
      </header>
      <main className="workspace">
        {showList && (
          <aside className="sidebar">
            <div className="flex items-center justify-between">
              <h2>Мои заявки <span className="text-muted">({orders.length})</span></h2>
              <Button
                variant="ghost" size="icon" title="Обновить заявки" aria-label="Обновить заявки"
                disabled={list.isFetching} onClick={() => client.invalidateQueries({ queryKey: ['orders'] })}
              >
                <RefreshCw size={16} className={list.isFetching ? 'animate-spin' : ''} />
              </Button>
            </div>
            {!splitView && searchField}
            {list.isPending ? (
              <p className="p-3 text-sm" role="status">Загружаем заявки…</p>
            ) : list.isError ? (
              <div className="grid gap-3 p-3" role="alert">
                Не удалось загрузить заявки
                <Button onClick={() => list.refetch()}>Повторить</Button>
              </div>
            ) : orders.length ? (
              <OrderList orders={orders} selected={selected} />
            ) : (
              <div className="grid justify-items-center gap-3 py-6 text-center text-sm" role="status">
                <SearchX className="text-muted" aria-hidden />
                {term ? 'Заявок с таким номером нет' : 'Заявок пока нет'}
                {term && <Button onClick={() => setSearch('')}>Сбросить поиск</Button>}
              </div>
            )}
            <DemoReset />
          </aside>
        )}
        {selected ? (
          <div className="document">
            <Details key={selected} number={selected} />
            {!showList && <DemoReset />}
          </div>
        ) : splitView && list.isSuccess && (
          <div className="mx-auto my-20 text-muted">
            {term ? 'Попробуйте другой номер заявки' : 'Здесь появятся ваши заявки'}
          </div>
        )}
      </main>
    </div>
  )
}
