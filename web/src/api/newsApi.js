// В разработке /api проксирует Vite, в сборке API и UI обслуживает Go-сервер.
const BASE_URL = '/api/news'

export async function fetchPublishedNews(category, { limit, offset } = {}) {
  const url = new URL(BASE_URL, window.location.origin)
  if (category) {
    // GET /api/news принимает категорию в верхнем регистре.
    url.searchParams.set('category', category.toUpperCase())
  }
  if (limit !== undefined) url.searchParams.set('limit', limit)
  if (offset !== undefined) url.searchParams.set('offset', offset)

  const response = await fetch(url)
  if (!response.ok) {
    throw new Error(`Бэкенд ответил ${response.status}`)
  }
  return response.json()
}
