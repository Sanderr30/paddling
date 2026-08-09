import { useCallback, useEffect, useState } from 'react'
import {
  fetchAllSources,
  createSource as createSourceRequest,
  updateSource as updateSourceRequest,
  activateSource,
  deactivateSource,
} from '../api/sourcesApi.js'
import { UnauthorizedError } from '../api/errors.js'

// Тот же паттерн, что и useAdminNews: перезапрашивает список после
// каждой мутации, не оптимистичное обновление — источников мало (пока
// два), не окупилось бы.
export function useAdminSources(token) {
  const [sources, setSources] = useState([])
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

    fetchAllSources(token)
      .then(setSources)
      .catch((err) => {
        if (err instanceof UnauthorizedError) {
          setUnauthorized(true)
        } else {
          setError(`Не удалось загрузить источники: ${err.message}`)
        }
      })
      .finally(() => setLoading(false))
  }, [token])

  useEffect(() => {
    load()
  }, [load])

  // Тем формам, что зовут create/update, самим нужно ловить ошибку
  // (например, "slug уже существует") и показать её у себя — поэтому эти
  // пробрасывают исключение дальше, не глотают его. unauthorized всё
  // равно выставляем перед пробросом — это условие глобальное ("нужно
  // перелогиниться"), не специфичное для конкретной формы.
  const create = useCallback(
    async (data) => {
      try {
        await createSourceRequest(data, token)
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

  const update = useCallback(
    async (id, data) => {
      try {
        await updateSourceRequest(id, data, token)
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

  const toggleActive = useCallback(
    async (source) => {
      try {
        if (source.active) {
          await deactivateSource(source.id, token)
        } else {
          await activateSource(source.id, token)
        }
        load()
      } catch (err) {
        if (err instanceof UnauthorizedError) {
          setUnauthorized(true)
        } else {
          setError(`Не удалось изменить статус источника: ${err.message}`)
        }
      }
    },
    [token, load],
  )

  return { sources, loading, error, unauthorized, create, update, toggleActive }
}
