import { useCallback, useEffect, useState } from 'react'
import { fetchAllNews, publishNews, unpublishNews, UnauthorizedError } from '../api/adminApi.js'

// Аналог useNews, но: (1) ходит в защищённый /api/news/all (публикованное
// и скрытое сразу), (2) умеет менять статус (togglePublish) и после
// этого просто перезапрашивает список — данных мало, оптимистичное
// обновление тут не окупило бы сложность, (3) отдельно отслеживает
// unauthorized — по нему AdminPage решает, показывать ли заново форму
// ввода ключа.
export function useAdminNews(apiKey, category) {
  const [items, setItems] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)
  const [unauthorized, setUnauthorized] = useState(false)

  const load = useCallback(() => {
    if (!apiKey) {
      setLoading(false)
      return
    }

    setLoading(true)
    setError(null)
    setUnauthorized(false)

    fetchAllNews(apiKey, category)
      .then(setItems)
      .catch((err) => {
        if (err instanceof UnauthorizedError) {
          setUnauthorized(true)
        } else {
          setError(`Не удалось загрузить новости: ${err.message}`)
        }
      })
      .finally(() => setLoading(false))
  }, [apiKey, category])

  useEffect(() => {
    load()
  }, [load])

  const togglePublish = useCallback(
    async (news) => {
      try {
        if (news.published) {
          await unpublishNews(news.id, apiKey)
        } else {
          await publishNews(news.id, apiKey)
        }
        load()
      } catch (err) {
        if (err instanceof UnauthorizedError) {
          setUnauthorized(true)
        } else {
          setError(`Не удалось изменить статус: ${err.message}`)
        }
      }
    },
    [apiKey, load],
  )

  return { items, loading, error, unauthorized, togglePublish }
}
