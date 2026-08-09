// Относительный путь — в dev проксируется на localhost:8081 (см.
// vite.config.js), в проде это тот же ориджин, т.к. Spring Boot отдаёт
// собранный фронт сам из static/.
const BASE_URL = '/api/news'

export async function fetchPublishedNews(category, { limit, offset } = {}) {
  const url = new URL(BASE_URL, window.location.origin)
  if (category) {
    // Java-энам хранится в верхнем регистре (Enum.name()) — то же самое
    // ожидает и query-параметр category в GET /api/news.
    url.searchParams.set('category', category.toUpperCase())
  }
  // limit/offset — тот же контракт, что у GET /api/news на бэкенде
  // (дефолт там тоже limit=20/offset=0, см. NewsController) — передаём
  // явно, чтобы useNews мог листать страницами через offset.
  if (limit !== undefined) url.searchParams.set('limit', limit)
  if (offset !== undefined) url.searchParams.set('offset', offset)

  const response = await fetch(url)
  if (!response.ok) {
    throw new Error(`Бэкенд ответил ${response.status}`)
  }
  return response.json()
}
