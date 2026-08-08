const BASE_URL = '/api/news'

// Отдельный тип ошибки — чтобы вызывающий код (useAdminNews) мог отличить
// "неверный/просроченный ключ" (нужно попросить ввести заново) от прочих
// сетевых сбоев (нужно просто показать текст ошибки).
export class UnauthorizedError extends Error {}

async function request(url, { method = 'GET', apiKey, body } = {}) {
  const response = await fetch(url, {
    method,
    headers: {
      'X-Api-Key': apiKey,
      ...(body ? { 'Content-Type': 'application/json' } : {}),
    },
    body: body ? JSON.stringify(body) : undefined,
  })

  if (response.status === 401 || response.status === 403) {
    throw new UnauthorizedError('Неверный ключ')
  }
  if (!response.ok) {
    throw new Error(`Бэкенд ответил ${response.status}`)
  }
  return response.json()
}

export function fetchAllNews(apiKey, category) {
  const url = new URL(`${BASE_URL}/all`, window.location.origin)
  if (category) {
    url.searchParams.set('category', category.toUpperCase())
  }
  return request(url, { apiKey })
}

export function publishNews(id, apiKey) {
  return request(`${BASE_URL}/${id}/publish`, { method: 'POST', apiKey })
}

export function unpublishNews(id, apiKey) {
  return request(`${BASE_URL}/${id}/unpublish`, { method: 'POST', apiKey })
}
