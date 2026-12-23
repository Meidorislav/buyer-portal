import { useEffect, useState } from 'react'

export default function App() {
  const [status, setStatus] = useState('Проверяем подключение к API…')

  useEffect(() => {
    const controller = new AbortController()

    fetch('/healthz', { signal: controller.signal })
      .then((response) => {
        setStatus(response.status === 204 ? 'API доступен' : 'API недоступен')
      })
      .catch(() => {
        if (!controller.signal.aborted) setStatus('API недоступен')
      })

    return () => controller.abort()
  }, [])

  return (
    <main>
      <h1>Кабинет покупателя</h1>
      <p role="status">{status}</p>
    </main>
  )
}
