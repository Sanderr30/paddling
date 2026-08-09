import { UnauthorizedError } from './errors.js'

const BASE_URL = '/api/sources'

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
    // Тело ошибки — {message, time} от GlobalExceptionHandler — например,
    // "Источник со slug '...' уже существует" при дубликате в createSource.
    const errorBody = await response.json().catch(() => null)
    throw new Error(errorBody?.message ?? `Бэкенд ответил ${response.status}`)
  }
  return response.json()
}

export function fetchAllSources(token) {
  return request(`${BASE_URL}/all`, { token })
}

export function createSource({ name, slug, baseUrl }, token) {
  return request(BASE_URL, { method: 'POST', token, body: { name, slug, baseUrl } })
}

export function updateSource(id, { name, baseUrl }, token) {
  return request(`${BASE_URL}/${id}`, { method: 'PUT', token, body: { name, baseUrl } })
}

export function activateSource(id, token) {
  return request(`${BASE_URL}/${id}/activate`, { method: 'POST', token })
}

export function deactivateSource(id, token) {
  return request(`${BASE_URL}/${id}/deactivate`, { method: 'POST', token })
}
