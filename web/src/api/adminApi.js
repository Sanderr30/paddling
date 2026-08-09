import { UnauthorizedError } from './errors.js'

const BASE_URL = '/api/news'

async function request(url, { method = 'GET', token, body } = {}) {
  const response = await fetch(url, {
    method,
    headers: {
      Authorization: `Bearer ${token}`,
      ...(body ? { 'Content-Type': 'application/json' } : {}),
    },
    body: body ? JSON.stringify(body) : undefined,
  })

  if (response.status === 401 || response.status === 403) {
    throw new UnauthorizedError('Сессия истекла или недействительна')
  }
  if (!response.ok) {
    // Тело ошибки — {message, time} от GlobalExceptionHandler (см.
    // app/README.md) — показываем реальное сообщение (например, при
    // невалидной правке через updateNews), а не голый код статуса.
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? `Бэкенд ответил ${response.status}`)
  }
  return response.json()
}

export function fetchAllNews(token, category) {
  const url = new URL(`${BASE_URL}/all`, window.location.origin)
  if (category) {
    url.searchParams.set('category', category.toUpperCase())
  }
  return request(url, { token })
}

export function publishNews(id, token) {
  return request(`${BASE_URL}/${id}/publish`, { method: 'POST', token })
}

export function unpublishNews(id, token) {
  return request(`${BASE_URL}/${id}/unpublish`, { method: 'POST', token })
}

export function updateNews(id, { title, category, summary, imageUrl }, token) {
  return request(`${BASE_URL}/${id}`, { method: 'PUT', token, body: { title, category, summary, imageUrl } })
}
