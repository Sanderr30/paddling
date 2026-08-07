import { useEffect, useState } from 'react'
import { fetchPublishedNews } from '../api/newsApi.js'

// category === null -> без фильтра. Перезапрашивает при каждой смене
// категории; отдельного client-side кэша нет — список короткий,
// GET /api/news дешёвый, усложнять незачем.
export function useNews(category) {
  const [items, setItems] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

  useEffect(() => {
    let cancelled = false

    setLoading(true)
    setError(null)

    fetchPublishedNews(category)
      .then((data) => {
        if (!cancelled) setItems(data)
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

  return { items, loading, error }
}
