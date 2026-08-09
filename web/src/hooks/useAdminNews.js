import { useCallback, useEffect, useState } from 'react'
import { fetchAllNews, publishNews, unpublishNews, updateNews as updateNewsRequest } from '../api/adminApi.js'
import { UnauthorizedError } from '../api/errors.js'

// Аналог useNews, но: (1) ходит в защищённый /api/news/all (публикованное
// и скрытое сразу), (2) умеет менять статус (togglePublish) и правку
// (updateNews), обе — просто перезапрашивают список после успеха, не
// оптимистичное обновление (данных мало, не окупилось бы), (3) отдельно
// отслеживает unauthorized — по нему AdminPage решает, показывать ли
// заново форму логина (например, токен истёк за время сессии).
export function useAdminNews(token, category) {
  const [items, setItems] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)
  const [unauthorized, setUnauthorized] = useState(false)

  const load = useCallback(() => {
    if (!token) {
      setLoading(false)
      return
    }

    setLoading(true)
    setError(null)
    setUnauthorized(false)

    fetchAllNews(token, category)
      .then(setItems)
      .catch((err) => {
        if (err instanceof UnauthorizedError) {
          setUnauthorized(true)
        } else {
          setError(`Не удалось загрузить новости: ${err.message}`)
        }
      })
      .finally(() => setLoading(false))
  }, [token, category])

  useEffect(() => {
    load()
  }, [load])

  const togglePublish = useCallback(
    async (news) => {
      try {
        if (news.published) {
          await unpublishNews(news.id, token)
        } else {
          await publishNews(news.id, token)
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
    [token, load],
  )

  // В отличие от togglePublish — не глотает ошибку в общий error, а
  // пробрасывает вызывающему (форме редактирования), ей есть куда её
  // показать рядом с конкретным полем/карточкой. unauthorized всё равно
  // выставляем и здесь — это условие глобальное ("нужно перелогиниться"),
  // не специфичное для формы.
  const updateNews = useCallback(
    async (id, data) => {
      try {
        await updateNewsRequest(id, data, token)
        load()
      } catch (err) {
        if (err instanceof UnauthorizedError) {
          setUnauthorized(true)
        }
        throw err
      }
    },
    [token, load],
  )

  return { items, loading, error, unauthorized, togglePublish, updateNews }
}
