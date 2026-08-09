import { useCallback, useEffect, useState } from 'react'
import { fetchPublishedNews } from '../api/newsApi.js'

// Размер страницы — тот же дефолт, что и на бэкенде (NewsController), но
// здесь передаём его явно, не полагаемся на дефолт: нужно контролировать
// offset для "Загрузить ещё" (offset обязан быть кратен limit —
// PageRequest.of(offset/limit, limit), см. NewsRepositoryAdapter).
const PAGE_SIZE = 20

// category === null -> без фильтра. Перезапрашивает первую страницу при
// каждой смене категории; отдельного client-side кэша нет — список
// короткий, GET /api/news дешёвый, усложнять незачем.
export function useNews(category) {
  const [items, setItems] = useState([])
  const [loading, setLoading] = useState(true)
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState(null)
  // Пришла ли последняя страница ПОЛНОЙ (== PAGE_SIZE) — простая
  // эвристика "есть ли ещё", без отдельного count-эндпоинта на бэке.
  const [hasMore, setHasMore] = useState(false)

  useEffect(() => {
    let cancelled = false

    setLoading(true)
    setError(null)

    fetchPublishedNews(category, { limit: PAGE_SIZE, offset: 0 })
      .then((data) => {
        if (cancelled) return
        setItems(data)
        setHasMore(data.length === PAGE_SIZE)
      })
      .catch((err) => {
        if (!cancelled) setError(`Не удалось загрузить новости: ${err.message}`)
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    // Если категория сменилась до того, как долетел предыдущий ответ —
    // игнорируем устаревший результат (защита от гонки запросов).
    return () => {
      cancelled = true
    }
  }, [category])

  // items.length всегда кратен PAGE_SIZE в момент вызова — hasMore
  // выставляется в true только когда предыдущая страница была полной,
  // так что offset здесь всегда валиден для PageRequest на бэке.
  const loadMore = useCallback(() => {
    setLoadingMore(true)
    setError(null)

    fetchPublishedNews(category, { limit: PAGE_SIZE, offset: items.length })
      .then((data) => {
        setItems((prev) => [...prev, ...data])
        setHasMore(data.length === PAGE_SIZE)
      })
      .catch((err) => {
        setError(`Не удалось загрузить новости: ${err.message}`)
      })
      .finally(() => {
        setLoadingMore(false)
      })
  }, [category, items.length])

  return { items, loading, loadingMore, error, hasMore, loadMore }
}
